#!/usr/bin/env python3
# Copyright (C) 2026 Maurin Aguirre
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# Section 7b Additional Requirement:
# Preservation of Author Attribution and Legal Notices:
# QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

"""Recette automatisée de l'export PDF (modes 8 cartes QSE, 7 cartes Contrat de projet, et panneau Jour du dépassement)."""

from __future__ import annotations

import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path
from PIL import Image


REPO_ROOT = Path(__file__).resolve().parent.parent
INDEX_HTML = REPO_ROOT / "index.html"

BROWSER_CANDIDATES = (
    "brave-browser",
    "google-chrome",
    "chromium",
    "chromium-browser",
)

# Régions normalisées (x0, y0, x1, y1) sur une page A4 paysage
CHART_REGIONS = {
    "donut_contractuel": (0.03, 0.55, 0.24, 0.96),
    "donut_titulaire": (0.24, 0.55, 0.45, 0.96),
    "courbe_superieure": (0.46, 0.12, 0.97, 0.54),
    "courbe_inferieure": (0.46, 0.54, 0.97, 0.96),
}
MIN_COLORED_PIXELS_PER_CHART = 150


def find_browser() -> str:
    for name in BROWSER_CANDIDATES:
        path = shutil.which(name)
        if path:
            return path
    raise RuntimeError(f"Aucun navigateur headless trouvé parmi : {', '.join(BROWSER_CANDIDATES)}")


def require_tool(name: str) -> str:
    path = shutil.which(name)
    if not path:
        raise RuntimeError(f"Outil requis introuvable dans PATH : {name}")
    return path


def check_console_errors(browser: str, html_path: Path) -> list[str]:
    """Charge la page en file:// et capture d'éventuelles erreurs console JS."""
    cmd = [
        browser,
        "--headless=new",
        "--no-sandbox",
        "--disable-gpu",
        "--enable-logging=stderr",
        "--log-level=0",
        "--virtual-time-budget=3000",
        "--dump-dom",
        html_path.resolve().as_uri(),
    ]
    res = subprocess.run(cmd, capture_output=True, text=True, timeout=45)
    if res.returncode != 0:
        raise RuntimeError(f"Échec --dump-dom ({browser}, code {res.returncode}): {res.stderr[-400:]}")

    errors: list[str] = []
    for line in res.stderr.splitlines():
        if "CONSOLE" in line and any(lvl in line for lvl in ("ERROR", "Uncaught", "TypeError", "ReferenceError", "SyntaxError")):
            # Ignorer les éventuels messages Chromium non liés au JS de la page
            if "favicon.ico" in line:
                continue
            errors.append(line.strip())
    return errors


def print_to_pdf(browser: str, html_path: Path, pdf_path: Path) -> None:
    cmd = [
        browser,
        "--headless=new",
        "--no-sandbox",
        "--disable-gpu",
        "--no-pdf-header-footer",
        "--virtual-time-budget=5000",
        f"--print-to-pdf={pdf_path}",
        html_path.resolve().as_uri(),
    ]
    res = subprocess.run(cmd, capture_output=True, text=True, timeout=60)
    if res.returncode != 0 or not pdf_path.exists() or pdf_path.stat().st_size == 0:
        raise RuntimeError(f"Échec export PDF ({browser}, code {res.returncode}): {res.stderr[-400:]}")


def parse_pdfinfo(pdf_path: Path) -> tuple[int, float, float]:
    res = subprocess.run(["pdfinfo", str(pdf_path)], capture_output=True, text=True, check=True)
    pages = 0
    width = 0.0
    height = 0.0
    for line in res.stdout.splitlines():
        if line.startswith("Pages:"):
            pages = int(line.split(":", 1)[1].strip())
        elif line.startswith("Page size:"):
            m = re.search(r"([\d.]+)\s*x\s*([\d.]+)\s*pts", line)
            if m:
                width = float(m.group(1))
                height = float(m.group(2))
    return pages, width, height


def render_pdf_png(pdf_path: Path, out_prefix: Path) -> Path:
    subprocess.run(
        ["pdftoppm", "-png", "-r", "150", "-singlefile", str(pdf_path), str(out_prefix)],
        capture_output=True,
        text=True,
        check=True,
    )
    png_path = Path(f"{out_prefix}.png")
    if not png_path.exists():
        raise RuntimeError(f"Image PNG non générée : {png_path}")
    return png_path


def count_colored_pixels(img: Image.Image, box_norm: tuple[float, float, float, float]) -> int:
    w, h = img.size
    x0 = max(0, int(box_norm[0] * w))
    y0 = max(0, int(box_norm[1] * h))
    x1 = min(w, int(box_norm[2] * w))
    y1 = min(h, int(box_norm[3] * h))
    crop = img.crop((x0, y0, x1, y1)).convert("RGB")
    colored = 0
    for r, g, b in crop.getdata():
        if max(r, g, b) - min(r, g, b) >= 25:
            colored += 1
    return colored


def run_scenario(browser: str, html_path: Path, tmp_dir: Path, label: str) -> dict:
    console_errors = check_console_errors(browser, html_path)
    pdf_path = tmp_dir / f"{label}.pdf"
    print_to_pdf(browser, html_path, pdf_path)
    pages, width, height = parse_pdfinfo(pdf_path)
    png_path = render_pdf_png(pdf_path, tmp_dir / label)

    with Image.open(png_path) as img:
        region_counts = {
            name: count_colored_pixels(img, box)
            for name, box in CHART_REGIONS.items()
        }

    failures: list[str] = []
    if console_errors:
        failures.append(f"{len(console_errors)} erreur(s) console JS : {console_errors[0]}")
    if pages != 1:
        failures.append(f"Nombre de pages attendu = 1, obtenu = {pages}")
    if not (width > height and 830 <= width <= 855 and 585 <= height <= 605):
        failures.append(f"Format non A4 paysage : {width:.1f} x {height:.1f} pts")
    for region_name, px in region_counts.items():
        if px < MIN_COLORED_PIXELS_PER_CHART:
            failures.append(f"Zone graphique vide ({region_name}: {px} px colorés < {MIN_COLORED_PIXELS_PER_CHART})")

    return {
        "label": label,
        "pages": pages,
        "width": width,
        "height": height,
        "console_errors": len(console_errors),
        "regions": region_counts,
        "failures": failures,
    }


def make_contrat_projet_html(src_html: str) -> str:
    updated, n = re.subn(
        r'(STATUT_AGENT\s*:\s*")[^"]*(")',
        r'\g<1>CONTRAT_PROJET\g<2>',
        src_html,
        count=1,
    )
    if n != 1:
        raise RuntimeError("Impossible de basculer STATUT_AGENT vers CONTRAT_PROJET dans la copie temporaire")
    return updated


def make_depassement_open_html(src_html: str) -> str:
    updated, n = re.subn(
        r'(<section\s+id="jour-depassement-panel"[^>]*style=")display:\s*none;',
        r'\g<1>display: block;',
        src_html,
        count=1,
    )
    if n != 1:
        raise RuntimeError("Impossible d'ouvrir #jour-depassement-panel dans la copie temporaire")
    return updated


def main() -> int:
    if not INDEX_HTML.exists():
        print(f"[ERREUR] Fichier introuvable : {INDEX_HTML}", file=sys.stderr)
        return 1

    try:
        browser = find_browser()
        require_tool("pdfinfo")
        require_tool("pdftoppm")
    except RuntimeError as exc:
        print(f"[ERREUR] {exc}", file=sys.stderr)
        return 1

    raw_html = INDEX_HTML.read_text(encoding="utf-8")
    all_ok = True

    with tempfile.TemporaryDirectory(prefix="qse_print_qa_") as tmp_str:
        tmp_dir = Path(tmp_str)

        html_7_cards = tmp_dir / "index_7_cartes_contrat_projet.html"
        html_7_cards.write_text(make_contrat_projet_html(raw_html), encoding="utf-8")

        html_dep_open = tmp_dir / "index_depassement_ouvert.html"
        html_dep_open.write_text(make_depassement_open_html(raw_html), encoding="utf-8")

        scenarios = [
            ("mode_8_cartes_qse", INDEX_HTML, "Mode 8 cartes (QSE)"),
            ("mode_7_cartes_contrat_projet", html_7_cards, "Mode 7 cartes (CONTRAT_PROJET)"),
            ("depassement_deplie_print", html_dep_open, "Panneau Jour du dépassement déplié (@media print)"),
        ]

        print(f"Navigateur headless : {browser}")
        for key, path, title in scenarios:
            res = run_scenario(browser, path, tmp_dir, key)
            ok = len(res["failures"]) == 0
            if not ok:
                all_ok = False
            status = "PASS" if ok else "FAIL"
            regions_str = ", ".join(f"{k}={v}px" for k, v in res["regions"].items())
            print(
                f"[{status}] {title} — {res['pages']} page(s) "
                f"({res['width']:.1f}x{res['height']:.1f} pts), "
                f"console_err={res['console_errors']}, {regions_str}"
            )
            for fail in res["failures"]:
                print(f"       -> {fail}", file=sys.stderr)

    return 0 if all_ok else 1


if __name__ == "__main__":
    sys.exit(main())
