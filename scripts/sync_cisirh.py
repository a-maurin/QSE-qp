#!/usr/bin/env python3
# Copyright (C) 2026 Maurin Aguirre
#
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# Section 7b Additional Requirement:
# Preservation of Author Attribution and Legal Notices:
# QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3
"""Synchronisation du référentiel indiciaire QSE-qp depuis le Noyau RH FPE (CISIRH).

Télécharge (ou lit localement) l'archive XML `nomenclatures-noyau-xml.zip` publiée
par le CISIRH sur data.gouv.fr, extrait les 9 corps / 30 grades du périmètre OFB
(y compris chevrons hors échelle et grilles linéaires IPEF), exécute les contrôles
d'intégrité (monotonie, doublons, cohérence RIFSEEP et grille_te.csv) et régénère
de manière atomique `vGO/data/grilles_indiciaires.json`.
"""

from __future__ import annotations

import argparse
import csv
import datetime as dt
import difflib
import json
import os
import pathlib
import re
import sys
import tempfile
import urllib.error
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET
import zipfile
from collections import defaultdict
from typing import Any

REPO_ROOT = pathlib.Path(__file__).resolve().parent.parent
DEFAULT_OUTPUT = REPO_ROOT / "vGO" / "data" / "grilles_indiciaires.json"
DEFAULT_RIFSEEP = REPO_ROOT / "vGO" / "data" / "rifseep_ofb.json"
DEFAULT_GRILLE_TE = REPO_ROOT / "vGO" / "grille_te.csv"

DATAGOUV_API_BASE = "https://www.data.gouv.fr/api/1/datasets/"
DATAGOUV_QUERY = "Offre de référentiels pour la gestion de la chaîne ressources humaines"
USER_AGENT = "QSE-qp-sync-cisirh/1.0 (+https://www.data.gouv.fr)"

# Définition ordonnée des 9 corps et 30 grades couverts par QSE-qp.
# Chaque grade référence son identifiant CISIRH dans GRADE (kind="grade")
# ou GPE_EMPL_FCTL (kind="gpe_empl_fctl").
CORPS_SPEC: list[dict[str, Any]] = [
    {
        "code": "TE",
        "libelle": "Techniciens de l'environnement",
        "grades": [
            {
                "code": "B1",
                "libelle": "Technicien de l'environnement",
                "kind": "grade",
                "cisirh_id": "03993",
                "date_effet": "2024-01-01",
            },
            {
                "code": "B2",
                "libelle": "Technicien supérieur de l'environnement",
                "kind": "grade",
                "cisirh_id": "03992",
                "date_effet": "2024-01-01",
            },
            {
                "code": "B3",
                "libelle": "Chef technicien de l'environnement",
                "kind": "grade",
                "cisirh_id": "03991",
                "date_effet": "2024-01-01",
            },
        ],
    },
    {
        "code": "ATE",
        "libelle": "Agents techniques de l'environnement (corps en voie d'extinction)",
        "grades": [
            {
                "code": "AT",
                "libelle": "Agent technique de l'environnement (12 échelons)",
                "kind": "grade",
                "cisirh_id": "03837",
                "date_effet": "2024-01-01",
            },
            {
                "code": "ATP",
                "libelle": "Agent technique principal de l'environnement (10 échelons)",
                "kind": "grade",
                "cisirh_id": "03838",
                "date_effet": "2024-01-01",
            },
        ],
    },
    {
        "code": "TSDD",
        "libelle": "Techniciens supérieurs du développement durable",
        "grades": [
            {
                "code": "TSDD",
                "libelle": "Technicien supérieur du développement durable (B1)",
                "kind": "grade",
                "cisirh_id": "04130",
                "date_effet": "2024-01-01",
            },
            {
                "code": "TSPDD",
                "libelle": "Technicien supérieur principal du développement durable (B2)",
                "kind": "grade",
                "cisirh_id": "04131",
                "date_effet": "2024-01-01",
            },
            {
                "code": "TSCDD",
                "libelle": "Technicien supérieur en chef du développement durable (B3)",
                "kind": "grade",
                "cisirh_id": "04132",
                "date_effet": "2024-01-01",
            },
        ],
    },
    {
        "code": "SACDD",
        "libelle": "Secrétaires d'administration et de contrôle du développement durable",
        "grades": [
            {
                "code": "SACDD_CN",
                "libelle": "SACDD classe normale (B1)",
                "kind": "grade",
                "cisirh_id": "04133",
                "date_effet": "2024-01-01",
            },
            {
                "code": "SACDD_CS",
                "libelle": "SACDD classe supérieure (B2)",
                "kind": "grade",
                "cisirh_id": "04134",
                "date_effet": "2024-01-01",
            },
            {
                "code": "SACDD_CE",
                "libelle": "SACDD classe exceptionnelle (B3)",
                "kind": "grade",
                "cisirh_id": "04135",
                "date_effet": "2024-01-01",
            },
        ],
    },
    {
        "code": "IAE",
        "libelle": "Ingénieurs de l'agriculture et de l'environnement",
        "grades": [
            {
                "code": "IAE",
                "libelle": "Ingénieur de l'agriculture et de l'environnement",
                "kind": "grade",
                "cisirh_id": "00714",
                "date_effet": "2024-01-01",
            },
            {
                "code": "IDAE",
                "libelle": "Ingénieur divisionnaire de l'agriculture et de l'environnement",
                "kind": "grade",
                "cisirh_id": "00713",
                "date_effet": "2024-01-01",
            },
            {
                "code": "IAE_HC",
                "libelle": "Ingénieur hors classe de l'agriculture et de l'environnement",
                "kind": "grade",
                "cisirh_id": "03967",
                "date_effet": "2024-01-01",
            },
            {
                "code": "CMAE",
                "libelle": "Chef de mission de l'agriculture et de l'environnement",
                "kind": "gpe_empl_fctl",
                "cisirh_id": "00292",
                "date_effet": "2024-01-01",
            },
        ],
    },
    {
        "code": "ITPE",
        "libelle": "Ingénieurs des travaux publics de l'État",
        "grades": [
            {
                "code": "ITPE",
                "libelle": "Ingénieur des travaux publics de l'État",
                "kind": "grade",
                "cisirh_id": "01503",
                "date_effet": "2024-01-01",
            },
            {
                "code": "IDTPE",
                "libelle": "Ingénieur divisionnaire des travaux publics de l'État",
                "kind": "grade",
                "cisirh_id": "00985",
                "date_effet": "2024-01-01",
            },
            {
                "code": "ICTPE_G2",
                "libelle": "Ingénieur en chef des TPE (2e groupe)",
                "kind": "gpe_empl_fctl",
                "cisirh_id": "00376",
                "date_effet": "2024-01-01",
            },
            {
                "code": "ICTPE_G1",
                "libelle": "Ingénieur en chef des TPE (1er groupe)",
                "kind": "gpe_empl_fctl",
                "cisirh_id": "00375",
                "date_effet": "2024-01-01",
            },
            {
                "code": "ITPE_HC",
                "libelle": "Ingénieur hors classe des TPE",
                "kind": "grade",
                "cisirh_id": "03966",
                "date_effet": "2024-01-01",
            },
        ],
    },
    {
        "code": "AAE",
        "libelle": "Attachés d'administration de l'État",
        "grades": [
            {
                "code": "AAE",
                "libelle": "Attaché d'administration de l'État",
                "kind": "grade",
                "cisirh_id": "04029",
                "date_effet": "2024-01-01",
            },
            {
                "code": "APAE",
                "libelle": "Attaché principal d'administration",
                "kind": "grade",
                "cisirh_id": "04030",
                "date_effet": "2024-01-01",
            },
            {
                "code": "AAE_HC",
                "libelle": "Attaché d'administration hors classe",
                "kind": "grade",
                "cisirh_id": "04031",
                "date_effet": "2024-01-01",
            },
            {
                "code": "CAEDAD",
                "libelle": "Conseiller d'administration de l'écologie et du développement durable",
                "kind": "gpe_empl_fctl",
                "cisirh_id": "00431",
                "date_effet": "2024-01-01",
            },
        ],
    },
    {
        "code": "IPEF",
        "libelle": "Ingénieurs des ponts, des eaux et des forêts",
        "grades": [
            {
                "code": "IPEF",
                "libelle": "Ingénieur des ponts, des eaux et des forêts",
                "kind": "grade",
                "cisirh_id": "05327",
                "date_effet": "2025-12-01",
                "skip_stagiaire": True,
                "note_prefix": "Réforme IPEF du 01/12/2025 (décrets n° 2025-822 et n° 2025-823) : ",
            },
            {
                "code": "ICPEF",
                "libelle": "Ingénieur en chef des ponts, des eaux et des forêts",
                "kind": "grade",
                "cisirh_id": "05328",
                "date_effet": "2025-12-01",
                "note_prefix": "Réforme IPEF du 01/12/2025 (décrets n° 2025-822 et n° 2025-823) : ",
            },
            {
                "code": "IGPEF",
                "libelle": "Ingénieur général des ponts, des eaux et des forêts",
                "kind": "grade",
                "cisirh_id": "05330",
                "date_effet": "2025-12-01",
                "note_prefix": "Réforme IPEF du 01/12/2025 (décrets n° 2025-822 et n° 2025-823) : ",
            },
        ],
    },
    {
        "code": "AAAE_ATAE",
        "libelle": "Adjoints administratifs et adjoints techniques des administrations de l'État",
        "grades": [
            {
                "code": "C1",
                "libelle": "Échelle C1 (Adjoint administratif / technique)",
                "kind": "grade",
                "cisirh_id": "03841",
                "date_effet": "2024-01-01",
            },
            {
                "code": "C2",
                "libelle": "Échelle C2 (Adjoint principal 2e classe)",
                "kind": "grade",
                "cisirh_id": "03842",
                "date_effet": "2024-01-01",
            },
            {
                "code": "C3",
                "libelle": "Échelle C3 (Adjoint principal 1re classe)",
                "kind": "grade",
                "cisirh_id": "03843",
                "date_effet": "2024-01-01",
            },
        ],
    },
]


def http_get_json(url: str, timeout: int = 30) -> dict[str, Any]:
    req = urllib.request.Request(url, headers={"User-Agent": USER_AGENT, "Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.loads(resp.read().decode("utf-8"))


def find_xml_zip_resource(dataset: dict[str, Any]) -> dict[str, Any] | None:
    for res in dataset.get("resources", []):
        title = (res.get("title") or "").lower()
        url = (res.get("url") or "").lower()
        fmt = (res.get("format") or "").lower()
        haystack = f"{title} {url}"
        if "nomenclatures" in haystack and "noyau" in haystack and "xml" in haystack:
            if fmt == "zip" or "zip" in haystack:
                return res
    return None


def discover_cisirh_dataset(dataset_slug: str | None = None) -> dict[str, str]:
    """Découvre le jeu de données CISIRH et l'URL de `nomenclatures-noyau-xml.zip`."""
    if dataset_slug:
        ds = http_get_json(f"{DATAGOUV_API_BASE}{urllib.parse.quote(dataset_slug)}/")
        res = find_xml_zip_resource(ds)
        if not res or not res.get("url"):
            raise RuntimeError(
                f"Ressource 'nomenclatures-noyau-xml.zip' introuvable dans le dataset '{dataset_slug}'."
            )
        return {
            "slug": ds.get("slug") or dataset_slug,
            "title": ds.get("title") or dataset_slug,
            "published_at": ds.get("last_modified") or ds.get("created_at") or "",
            "resource_title": res.get("title") or "",
            "resource_url": res["url"],
        }

    query_url = f"{DATAGOUV_API_BASE}?{urllib.parse.urlencode({'q': DATAGOUV_QUERY, 'page_size': 20})}"
    payload = http_get_json(query_url)
    candidates: list[tuple[str, dict[str, Any], dict[str, Any]]] = []
    for ds in payload.get("data", []):
        title = (ds.get("title") or "").lower()
        slug = (ds.get("slug") or "").lower()
        if "offre de référentiels" not in title and "offre-de-referentiels" not in slug:
            continue
        res = find_xml_zip_resource(ds)
        if res and res.get("url"):
            sort_key = ds.get("last_modified") or ds.get("created_at") or ""
            candidates.append((sort_key, ds, res))

    if not candidates:
        raise RuntimeError(
            "Aucun jeu de données CISIRH contenant 'nomenclatures-noyau-xml.zip' n'a été trouvé sur data.gouv.fr."
        )

    candidates.sort(key=lambda item: item[0], reverse=True)
    _, best_ds, best_res = candidates[0]
    return {
        "slug": best_ds.get("slug") or "",
        "title": best_ds.get("title") or "",
        "published_at": best_ds.get("last_modified") or best_ds.get("created_at") or "",
        "resource_title": best_res.get("title") or "",
        "resource_url": best_res["url"],
    }


def download_file(url: str, dest: pathlib.Path, timeout: int = 120) -> None:
    req = urllib.request.Request(url, headers={"User-Agent": USER_AGENT})
    with urllib.request.urlopen(req, timeout=timeout) as resp, dest.open("wb") as fh:
        while True:
            chunk = resp.read(65536)
            if not chunk:
                break
            fh.write(chunk)


def find_xml_member(names: list[str], table_name: str) -> str:
    pattern = re.compile(rf"_P\d+_{re.escape(table_name)}_\d+\.xml$", re.IGNORECASE)
    matches = [n for n in names if pattern.search(n)]
    if len(matches) != 1:
        raise RuntimeError(
            f"Table XML CISIRH '{table_name}' introuvable ou ambiguë dans l'archive ({len(matches)} correspondance(s))."
        )
    return matches[0]


def load_xml_table(xml_path: pathlib.Path, active_only: bool = True) -> list[dict[str, str]]:
    root = ET.parse(xml_path).getroot()
    if len(root) < 2:
        raise RuntimeError(f"Structure XML inattendue dans {xml_path.name}.")
    records: list[dict[str, str]] = []
    for item in root[1]:
        rec = {child.tag: (child.text or "").strip() for child in item if len(child) == 0}
        if active_only and rec.get("R_FOR_DATFIN"):
            continue
        records.append(rec)
    return records


def load_hel_table(xml_path: pathlib.Path) -> dict[str, tuple[str, list[tuple[str, float, int]]]]:
    """Charge la table HEL active : lettre -> (libellé HE, [(num_chevron, brut_annuel, im)])."""
    root = ET.parse(xml_path).getroot()
    if len(root) < 2:
        raise RuntimeError(f"Structure XML inattendue dans {xml_path.name}.")
    hel_map: dict[str, tuple[str, list[tuple[str, float, int]]]] = {}
    for item in root[1]:
        rec = {child.tag: (child.text or "").strip() for child in item if len(child) == 0}
        if rec.get("R_FOR_DATFIN"):
            continue
        code = rec.get("R_FOR_IDEN03", "")
        lib = rec.get("R_FOR_LIBLON", f"HE{code}").replace(" ", "")
        chevrons: list[tuple[str, float, int]] = []
        for child in item:
            if child.tag != "R_HEL_CHEVRON":
                continue
            vals = [(sub.text or "").strip() for sub in child]
            # Ordre des sous-balises CISIRH : [datdeb, datfin, chevron, brut_annuel, im]
            if len(vals) >= 5 and vals[2] and not vals[1]:
                brut = round(float(vals[3].replace(",", ".")), 2)
                im = int(vals[4])
                chevrons.append((vals[2], brut, im))
        chevrons.sort(key=lambda c: (int(c[0]) if c[0].isdigit() else 999, c[0]))
        if code and chevrons:
            hel_map[code] = (lib, chevrons)
    return hel_map


def parse_cisirh_archive(zip_path: pathlib.Path, tmp_dir: pathlib.Path) -> dict[str, Any]:
    """Décompresse les tables CISIRH utiles dans tmp_dir et retourne les index en mémoire."""
    required_tables = ["INDICE", "HEL", "ECHELON", "GRADE", "GPE_EMPL_FCTL", "VAL_POINT_FPE"]
    extracted: dict[str, pathlib.Path] = {}
    with zipfile.ZipFile(zip_path, "r") as zf:
        names = zf.namelist()
        for table in required_tables:
            member = find_xml_member(names, table)
            target = tmp_dir / pathlib.Path(member).name
            with zf.open(member) as src, target.open("wb") as dst:
                dst.write(src.read())
            extracted[table] = target

    # 1. Table IB -> IM en vigueur
    ib_to_im: dict[str, int] = {}
    for rec in load_xml_table(extracted["INDICE"], active_only=True):
        ib = rec.get("R_FOR_IDEN04", "").zfill(4)
        im_str = rec.get("R_ADM_INDMAJ", "")
        if ib and im_str:
            ib_to_im[ib] = int(im_str)
    if not ib_to_im:
        raise RuntimeError("Table INDICE vide : aucune correspondance IB -> IM active trouvée.")

    # 2. Table hors échelle (HEL)
    hel_map = load_hel_table(extracted["HEL"])
    if "A" not in hel_map:
        raise RuntimeError("Table HEL incomplète : lettre 'A' (HEA) absente.")

    # 3. Valeur mensuelle du point d'indice (VAL_POINT_FPE)
    val_point_mensuel = 4.92278
    val_point_rows = load_xml_table(extracted["VAL_POINT_FPE"], active_only=True)
    if val_point_rows:
        val_point_rows.sort(key=lambda r: r.get("R_FOR_DATEFF", ""))
        latest = val_point_rows[-1]
        ann100 = latest.get("R_FOR_ANN100", "").replace(",", ".")
        if ann100:
            val_point_mensuel = round(float(ann100) / 1200.0, 5)

    # 4. Échelons groupés par identifiant de grille indiciaire
    ech_by_grid: dict[str, list[dict[str, str]]] = defaultdict(list)
    for rec in load_xml_table(extracted["ECHELON"], active_only=True):
        gid = rec.get("R_REL_GRIIND", "")
        if gid:
            ech_by_grid[gid].append(rec)

    # 5. Index GRADE et GPE_EMPL_FCTL
    grades_by_id = {
        rec["R_FOR_IDEN05"]: rec
        for rec in load_xml_table(extracted["GRADE"], active_only=True)
        if rec.get("R_FOR_IDEN05")
    }
    gpe_empl_by_id = {
        rec["R_FOR_IDEN05"]: rec
        for rec in load_xml_table(extracted["GPE_EMPL_FCTL"], active_only=True)
        if rec.get("R_FOR_IDEN05")
    }

    return {
        "ib_to_im": ib_to_im,
        "hel_map": hel_map,
        "val_point_mensuel": val_point_mensuel,
        "ech_by_grid": ech_by_grid,
        "grades_by_id": grades_by_id,
        "gpe_empl_by_id": gpe_empl_by_id,
    }


def extract_grade_echelons(
    grid_id: str,
    parsed: dict[str, Any],
    skip_stagiaire: bool = False,
) -> tuple[list[dict[str, Any]], list[str]]:
    """Construit la liste des échelons (ordinaires + chevrons HE) pour une grille CISIRH."""
    rows = parsed["ech_by_grid"].get(grid_id, [])
    if not rows:
        raise RuntimeError(f"Aucun échelon actif trouvé pour la grille CISIRH '{grid_id}'.")

    def sort_key(rec: dict[str, str]) -> tuple[int, str]:
        rank = rec.get("R_REL_RANECH", "")
        return (int(rank) if rank.isdigit() else 999, rank)

    rows_sorted = sorted(rows, key=sort_key)
    ib_to_im: dict[str, int] = parsed["ib_to_im"]
    hel_map: dict[str, tuple[str, list[tuple[str, float, int]]]] = parsed["hel_map"]

    echelons: list[dict[str, Any]] = []
    he_letters_used: list[str] = []
    seq = 0

    for rec in rows_sorted:
        lib_cou = rec.get("R_FOR_LIBCOU", "").upper()
        if skip_stagiaire and "STAGIAIRE" in lib_cou:
            continue

        he_code = rec.get("R_REL_HOECHL", "")
        he_chev = rec.get("R_REL_CHEVRO", "")
        if he_code:
            if he_code not in hel_map:
                raise RuntimeError(f"Lettre hors échelle '{he_code}' absente de la table HEL (grille {grid_id}).")
            he_lib, chevrons = hel_map[he_code]
            if he_code not in he_letters_used:
                he_letters_used.append(he_code)
            selected = [c for c in chevrons if not he_chev or c[0] == he_chev]
            if not selected:
                raise RuntimeError(
                    f"Chevron hors échelle '{he_code}{he_chev}' introuvable dans HEL (grille {grid_id})."
                )
            for chev_num, brut, im in selected:
                seq += 1
                echelons.append(
                    {
                        "echelon": seq,
                        "inm": im,
                        "chevron": f"{he_lib}{chev_num}",
                        "traitement_annuel_brut": brut,
                    }
                )
            continue

        ib_raw = rec.get("R_ADM_ECHIND", "")
        if not ib_raw:
            raise RuntimeError(f"Échelon sans IB ni hors échelle dans la grille {grid_id} ({rec}).")
        ib = ib_raw.zfill(4)
        if ib not in ib_to_im:
            raise RuntimeError(f"Indice brut '{ib}' absent de la table INDICE (grille {grid_id}).")
        seq += 1
        echelons.append({"echelon": seq, "inm": ib_to_im[ib]})

    return echelons, he_letters_used


def build_grilles_json(
    parsed: dict[str, Any],
    source_meta: dict[str, str],
    sync_date: str,
) -> dict[str, Any]:
    """Assemble le dictionnaire complet conforme au schéma `vGO/data/grilles_indiciaires.json`."""
    dataset_title = source_meta.get("title") or "CISIRH — Noyau RH FPE (archive locale)"
    corps_out: dict[str, Any] = {}

    for corps in CORPS_SPEC:
        grades_out: dict[str, Any] = {}
        for gspec in corps["grades"]:
            kind = gspec["kind"]
            cid = gspec["cisirh_id"]
            if kind == "grade":
                record = parsed["grades_by_id"].get(cid)
                kind_label = "grade"
            elif kind == "gpe_empl_fctl":
                record = parsed["gpe_empl_by_id"].get(cid)
                kind_label = "emploi"
            else:
                raise RuntimeError(f"Type CISIRH inconnu : {kind}")

            if not record:
                raise RuntimeError(
                    f"Entrée CISIRH introuvable pour {corps['code']}/{gspec['code']} ({kind_label} {cid})."
                )
            grid_id = record.get("R_REL_GRIIND", "")
            if not grid_id:
                raise RuntimeError(
                    f"Aucune grille indiciaire associée pour {corps['code']}/{gspec['code']} ({kind_label} {cid})."
                )

            echelons, he_letters = extract_grade_echelons(
                grid_id,
                parsed,
                skip_stagiaire=bool(gspec.get("skip_stagiaire", False)),
            )
            he_suffix = f" + table HEL {'/'.join(he_letters)}" if he_letters else ""
            nb_ord = sum(1 for e in echelons if "chevron" not in e)
            chevrons = [e["chevron"] for e in echelons if "chevron" in e]
            if chevrons:
                ord_inms = [e["inm"] for e in echelons if "chevron" not in e]
                notes = (
                    f"{gspec.get('note_prefix', '')}{nb_ord} échelons IM {ord_inms[0]} à {ord_inms[-1]} "
                    f"+ chevrons {chevrons[0]}..{chevrons[-1]}"
                )
            else:
                notes = (
                    f"{gspec.get('note_prefix', '')}{len(echelons)} échelons IM "
                    f"{echelons[0]['inm']} à {echelons[-1]['inm']}"
                )

            grades_out[gspec["code"]] = {
                "code": gspec["code"],
                "libelle": gspec["libelle"],
                "meta": {
                    "source": f"{dataset_title} ({kind_label} {cid}, grille {grid_id}{he_suffix})",
                    "date_effet": gspec["date_effet"],
                    "verifie_100pct": True,
                    "notes": notes,
                },
                "echelons": echelons,
            }

        corps_out[corps["code"]] = {
            "code": corps["code"],
            "libelle": corps["libelle"],
            "grades": grades_out,
        }

    meta_out = {
        "date_effet": "2024-01-01",
        "majoration_im": "+5 points d'IM au 1er janvier 2024 (décret n° 2023-519 du 28 juin 2023)",
        "valeur_point_indice_mensuel": parsed["val_point_mensuel"],
        "regle_reclassement_defaut": (
            "Plus petit échelon du grade cible dont l'INM est >= INM de l'agent "
            "(ou échelon cible explicite en mode ECHELON)"
        ),
        "cisirh_dataset_slug": source_meta.get("slug", ""),
        "cisirh_dataset_title": dataset_title,
        "cisirh_date_publication": source_meta.get("published_at", ""),
        "cisirh_resource_url": source_meta.get("resource_url", ""),
        "cisirh_date_synchronisation": sync_date,
    }
    return {"meta": meta_out, "corps": corps_out}


def validate_grilles(
    data: dict[str, Any],
    rifseep_path: pathlib.Path,
    grille_te_path: pathlib.Path,
) -> list[str]:
    """Exécute tous les contrôles d'intégrité avant écriture. Retourne la liste d'erreurs."""
    errors: list[str] = []
    corps_map = data.get("corps", {})

    # 1. Monotonie croissante des échelons et des INM, absence de doublons
    for corps_code, corps_obj in corps_map.items():
        grades = corps_obj.get("grades", {})
        if not grades:
            errors.append(f"Corps '{corps_code}' sans aucun grade.")
            continue
        for grade_code, grade_obj in grades.items():
            echelons = grade_obj.get("echelons", [])
            if not echelons:
                errors.append(f"Grade '{corps_code}/{grade_code}' sans aucun échelon.")
                continue
            if not grade_obj.get("meta", {}).get("verifie_100pct"):
                errors.append(f"Grade '{corps_code}/{grade_code}' non marqué verifie_100pct=true.")

            seen_ech: set[int] = set()
            seen_chev: set[str] = set()
            prev_ech = 0
            prev_inm = 0
            for item in echelons:
                ech = item.get("echelon")
                inm = item.get("inm")
                if not isinstance(ech, int) or not isinstance(inm, int):
                    errors.append(f"{corps_code}/{grade_code} : échelon ou INM non entier ({item}).")
                    continue
                if ech in seen_ech:
                    errors.append(f"{corps_code}/{grade_code} : échelon dupliqué ({ech}).")
                seen_ech.add(ech)
                if ech != prev_ech + 1:
                    errors.append(
                        f"{corps_code}/{grade_code} : numérotation d'échelon discontinue ({prev_ech} -> {ech})."
                    )
                if inm <= prev_inm:
                    errors.append(
                        f"{corps_code}/{grade_code} éch. {ech} : INM non strictement croissant ({prev_inm} -> {inm})."
                    )
                chev = item.get("chevron")
                if chev is not None:
                    if chev in seen_chev:
                        errors.append(f"{corps_code}/{grade_code} : chevron dupliqué ({chev}).")
                    seen_chev.add(chev)
                    brut = item.get("traitement_annuel_brut")
                    if not isinstance(brut, (int, float)) or brut <= 0:
                        errors.append(
                            f"{corps_code}/{grade_code} chevron {chev} : traitement_annuel_brut invalide ({brut})."
                        )
                prev_ech = ech
                prev_inm = inm

    # 2. Intégrité référentielle complète avec vGO/data/rifseep_ofb.json
    if not rifseep_path.is_file():
        errors.append(f"Fichier RIFSEEP introuvable pour contrôle : {rifseep_path}")
    else:
        rif = json.loads(rifseep_path.read_text(encoding="utf-8"))
        rif_pairs = {
            (ck, gk)
            for ck, cv in rif.get("corps", {}).items()
            for gk in cv.get("grades", {}).keys()
        }
        grd_pairs = {
            (ck, gk)
            for ck, cv in corps_map.items()
            for gk in cv.get("grades", {}).keys()
        }
        missing = sorted(rif_pairs - grd_pairs)
        extra = sorted(grd_pairs - rif_pairs)
        if missing:
            errors.append(f"Couples (corps, grade) présents dans rifseep_ofb.json mais absents des grilles : {missing}")
        if extra:
            errors.append(f"Couples (corps, grade) présents dans les grilles mais absents de rifseep_ofb.json : {extra}")

    # 3. Alignement exact du corps TE avec vGO/grille_te.csv
    if not grille_te_path.is_file():
        errors.append(f"Fichier de référence TE introuvable : {grille_te_path}")
    else:
        csv_te: dict[str, dict[int, int]] = defaultdict(dict)
        with grille_te_path.open("r", encoding="utf-8") as fh:
            reader = csv.DictReader(fh, delimiter=";")
            for row in reader:
                grade = (row.get("GRADE") or "").strip()
                ech = int((row.get("ECHELON") or "0").strip())
                inm_te = int((row.get("INM_TE") or "0").strip())
                if grade and ech > 0:
                    if ech in csv_te[grade] and csv_te[grade][ech] != inm_te:
                        errors.append(f"Incohérence interne dans grille_te.csv pour {grade} éch. {ech}.")
                    csv_te[grade][ech] = inm_te

        te_grades = corps_map.get("TE", {}).get("grades", {})
        for grade_code, ref_map in sorted(csv_te.items()):
            if grade_code not in te_grades:
                errors.append(f"Grade TE/{grade_code} présent dans grille_te.csv mais absent des grilles.")
                continue
            gen_map = {e["echelon"]: e["inm"] for e in te_grades[grade_code].get("echelons", [])}
            if gen_map != ref_map:
                errors.append(
                    f"Divergence TE/{grade_code} par rapport à grille_te.csv : attendu={ref_map}, obtenu={gen_map}"
                )

    return errors


def compare_grilles_values(existing: dict[str, Any], generated: dict[str, Any]) -> list[str]:
    """Compare corps, grades, échelons, INM, chevrons et traitements bruts (hors métadonnées)."""
    diffs: list[str] = []
    old_corps = existing.get("corps", {})
    new_corps = generated.get("corps", {})

    for ck in sorted(set(old_corps.keys()) | set(new_corps.keys())):
        if ck not in old_corps:
            diffs.append(f"+ Corps ajouté : {ck}")
            continue
        if ck not in new_corps:
            diffs.append(f"- Corps supprimé : {ck}")
            continue
        old_grades = old_corps[ck].get("grades", {})
        new_grades = new_corps[ck].get("grades", {})
        for gk in sorted(set(old_grades.keys()) | set(new_grades.keys())):
            if gk not in old_grades:
                diffs.append(f"+ Grade ajouté : {ck}/{gk}")
                continue
            if gk not in new_grades:
                diffs.append(f"- Grade supprimé : {ck}/{gk}")
                continue
            old_ech = old_grades[gk].get("echelons", [])
            new_ech = new_grades[gk].get("echelons", [])
            if old_ech != new_ech:
                old_lines = json.dumps(old_ech, ensure_ascii=False, indent=2).splitlines()
                new_lines = json.dumps(new_ech, ensure_ascii=False, indent=2).splitlines()
                delta = list(
                    difflib.unified_diff(
                        old_lines,
                        new_lines,
                        fromfile=f"existant:{ck}/{gk}",
                        tofile=f"cisirh:{ck}/{gk}",
                        lineterm="",
                        n=1,
                    )
                )
                diffs.append(f"~ Grade modifié : {ck}/{gk} ({len(old_ech)} -> {len(new_ech)} échelons)")
                diffs.extend(f"    {line}" for line in delta[:40])
                if len(delta) > 40:
                    diffs.append(f"    ... ({len(delta) - 40} lignes supplémentaires)")
    return diffs


def write_json_atomic(path: pathlib.Path, payload: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    serialized = json.dumps(payload, ensure_ascii=False, indent=2) + "\n"
    fd, tmp_name = tempfile.mkstemp(prefix=f".{path.name}.", suffix=".tmp", dir=str(path.parent))
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as fh:
            fh.write(serialized)
            fh.flush()
            os.fsync(fh.fileno())
        os.replace(tmp_name, path)
    except Exception:
        try:
            os.unlink(tmp_name)
        except OSError:
            pass
        raise


def build_arg_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="sync_cisirh.py",
        description=(
            "Synchronise vGO/data/grilles_indiciaires.json depuis le référentiel officiel "
            "CISIRH (Noyau RH FPE) publié sur data.gouv.fr."
        ),
    )
    parser.add_argument(
        "--dry-run",
        "--check",
        dest="dry_run",
        action="store_true",
        help=(
            "Compare le JSON régénéré au fichier existant sans rien écrire sur disque. "
            "Retourne un code de sortie non nul si des écarts de valeurs sont détectés."
        ),
    )
    source_group = parser.add_mutually_exclusive_group()
    source_group.add_argument(
        "--dataset-slug",
        metavar="SLUG",
        help="Cible un millésime CISIRH précis sur data.gouv.fr (slug du jeu de données).",
    )
    source_group.add_argument(
        "--zip-url",
        metavar="URL",
        help="Télécharge directement l'archive nomenclatures-noyau-xml.zip depuis une URL donnée.",
    )
    source_group.add_argument(
        "--local-zip",
        metavar="CHEMIN",
        type=pathlib.Path,
        help="Exécute la génération hors ligne depuis un fichier nomenclatures-noyau-xml.zip local.",
    )
    parser.add_argument(
        "--output",
        metavar="CHEMIN",
        type=pathlib.Path,
        default=DEFAULT_OUTPUT,
        help=f"Chemin du fichier JSON de sortie (défaut : {DEFAULT_OUTPUT.relative_to(REPO_ROOT)}).",
    )
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_arg_parser()
    args = parser.parse_args(argv)
    output_path: pathlib.Path = args.output
    sync_date = dt.datetime.now(dt.timezone.utc).strftime("%Y-%m-%d")

    with tempfile.TemporaryDirectory(prefix="qse_qp_cisirh_") as tmp_str:
        tmp_dir = pathlib.Path(tmp_str)
        source_meta: dict[str, str]

        if args.local_zip:
            zip_path = args.local_zip.resolve()
            if not zip_path.is_file():
                print(f"Erreur : archive locale introuvable : {zip_path}", file=sys.stderr)
                return 2
            source_meta = {
                "slug": "",
                "title": f"CISIRH — Noyau RH FPE ({zip_path.name})",
                "published_at": "",
                "resource_url": str(zip_path),
            }
            print(f"[CISIRH] Lecture locale : {zip_path}")
        else:
            try:
                if args.zip_url:
                    source_meta = {
                        "slug": "",
                        "title": "CISIRH — Noyau RH FPE (URL directe)",
                        "published_at": "",
                        "resource_url": args.zip_url,
                    }
                    print(f"[CISIRH] Téléchargement direct : {args.zip_url}")
                else:
                    source_meta = discover_cisirh_dataset(args.dataset_slug)
                    print(f"[CISIRH] Dataset détecté : {source_meta['title']}")
                    print(f"[CISIRH] Slug            : {source_meta['slug']}")
                    print(f"[CISIRH] Publication     : {source_meta['published_at']}")
                    print(f"[CISIRH] Ressource XML   : {source_meta['resource_url']}")
                zip_path = tmp_dir / "nomenclatures-noyau-xml.zip"
                download_file(source_meta["resource_url"], zip_path)
            except (urllib.error.URLError, TimeoutError, RuntimeError) as exc:
                print(f"Erreur lors de la récupération CISIRH : {exc}", file=sys.stderr)
                return 2

        try:
            parsed = parse_cisirh_archive(zip_path, tmp_dir)
            generated = build_grilles_json(parsed, source_meta, sync_date)
        except (zipfile.BadZipFile, ET.ParseError, RuntimeError, ValueError) as exc:
            print(f"Erreur d'extraction XML CISIRH : {exc}", file=sys.stderr)
            return 2

    errors = validate_grilles(generated, DEFAULT_RIFSEEP, DEFAULT_GRILLE_TE)
    if errors:
        print("Échec des contrôles d'intégrité — écriture annulée :", file=sys.stderr)
        for err in errors:
            print(f"  - {err}", file=sys.stderr)
        return 3

    nb_corps = len(generated["corps"])
    nb_grades = sum(len(c["grades"]) for c in generated["corps"].values())
    print(f"[OK] Contrôles d'intégrité validés ({nb_corps} corps, {nb_grades} grades, alignement RIFSEEP et TE).")

    if args.dry_run:
        if not output_path.is_file():
            print(f"[DIFF] Fichier cible inexistant : {output_path}", file=sys.stderr)
            return 1
        existing = json.loads(output_path.read_text(encoding="utf-8"))
        diffs = compare_grilles_values(existing, generated)
        if not diffs:
            print(f"[OK] Aucun écart de valeur détecté par rapport à {output_path}.")
            return 0
        print(f"[DIFF] {len(diffs)} ligne(s) d'écart détectée(s) par rapport à {output_path} :")
        for line in diffs:
            print(line)
        return 1

    write_json_atomic(output_path, generated)
    print(f"[OK] Fichier généré de manière atomique : {output_path}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
