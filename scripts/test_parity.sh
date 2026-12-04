#!/usr/bin/env bash
# Copyright (C) 2026 Maurin Aguirre
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# Section 7b Additional Requirement:
# Preservation of Author Attribution and Legal Notices:
# QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PAYROLL_JS="$REPO_ROOT/vGO/assets/payroll.js"

if [[ ! -f "$PAYROLL_JS" ]]; then
  echo "[ERREUR] Fichier introuvable : $PAYROLL_JS" >&2
  exit 1
fi

TMP_DIR="$(mktemp -d -t qse_parity_XXXXXX)"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

GOLDEN_JSON="$TMP_DIR/parity_golden.json"

echo "[1/2] Génération du jeu golden 18 profils depuis Go..."
(
  cd "$REPO_ROOT/vGO"
  QSE_EXPORT_PARITY_JSON="$GOLDEN_JSON" go test -run '^TestGoJSParity$' . >/dev/null
)

if [[ ! -s "$GOLDEN_JSON" ]]; then
  echo "[ERREUR] Échec de génération du JSON golden Go." >&2
  exit 1
fi

if command -v node >/dev/null 2>&1; then
  echo "[2/2] Vérification parité Go <-> JS via Node.js ($PAYROLL_JS)..."
  node - "$PAYROLL_JS" "$GOLDEN_JSON" <<'NODE_EOF'
const fs = require('fs');
const payroll = require(process.argv[2]);
const bundle = JSON.parse(fs.readFileSync(process.argv[3], 'utf8'));
const fields = [
  'net_qse',
  'retenues_qse',
  'tib_titulaire',
  'ifse_titulaire',
  'net_titulaire',
  'retenues_titulaire',
  'sft',
  'reforme_socle_prorata',
  'reforme_var_prorata'
];

let maxDiff = 0;
let passed = 0;
const rows = [];

for (const c of bundle.cases) {
  const inp = c.input;
  const cfg = {
    STATUT_AGENT: inp.statut_agent,
    ETABLISSEMENT: inp.etablissement,
    CATEGORIE_QSE: inp.categorie_qse,
    CORPS_CIBLE: inp.corps_cible,
    GRADE_CIBLE: inp.grade_cible,
    GROUPE_CIBLE: inp.groupe_cible,
    TYPE_SERVICE: inp.type_service,
    MODE_COMPARAISON: inp.mode_comparaison,
    ECHELON_CIBLE: inp.echelon_cible,
    TE_COMPLEMENT: inp.te_complement,
    QUOTITE: inp.quotite,
    REFORME_MILLESIME: inp.reforme_millesime,
    REFORME_PRIME_RISQUE: inp.reforme_prime_risque
  };
  const resQSE = payroll.calculerNetQSE_JS(inp.tib_qse, inp.primes_qse, inp.sft, null, inp.quotite, inp.annee);
  const prof = payroll.resoudreProfilTitulaire_JS(cfg, inp.inm_agent, inp.point_indice, bundle.grilles_indiciaires, bundle.rifseep_ofb);
  if (!prof) {
    console.error('Profil titulaire null pour ' + inp.id);
    process.exit(1);
  }
  const ifseTot = prof.ifseBase + prof.complement;
  const resTE = payroll.calculerNetTE_JS(prof.tib, ifseTot, inp.sft, 0, null);
  const ref = payroll.proratiserHaussesReforme_JS(payroll.calculerReformeHausses_JS(cfg, bundle.qse_referentiel), inp.quotite);

  const actual = {
    net_qse: resQSE.netAPayer,
    retenues_qse: resQSE.totalRetenues,
    tib_titulaire: prof.tib,
    ifse_titulaire: ifseTot,
    net_titulaire: resTE.netAPayer,
    retenues_titulaire: resTE.totalRetenues,
    sft: inp.sft,
    reforme_socle_prorata: ref.socle,
    reforme_var_prorata: ref.variable
  };

  let caseMax = 0;
  for (const f of fields) {
    const diff = Math.abs(actual[f] - c.expected[f]);
    if (!Number.isFinite(diff)) {
      console.error('NaN détecté sur ' + inp.id + '.' + f);
      process.exit(1);
    }
    if (diff > caseMax) caseMax = diff;
    if (diff > maxDiff) maxDiff = diff;
  }
  if (caseMax <= 0.01) passed++;
  rows.push({
    id: inp.id,
    netQSE: actual.net_qse.toFixed(2),
    netTE: actual.net_titulaire.toFixed(2),
    tibTE: actual.tib_titulaire.toFixed(2),
    ifseTE: actual.ifse_titulaire.toFixed(2),
    sft: actual.sft.toFixed(2),
    maxDiff: caseMax.toFixed(4),
    ok: caseMax <= 0.01
  });
}

for (const r of rows) {
  console.log(`${r.id.padEnd(24)} | netQSE=${r.netQSE.padStart(8)} | netTE=${r.netTE.padStart(8)} | tibTE=${r.tibTE.padStart(8)} | ifseTE=${r.ifseTE.padStart(7)} | sft=${r.sft.padStart(6)} | diff=${r.maxDiff} | ${r.ok ? 'PASS' : 'FAIL'}`);
}
console.log(`BILAN: ${passed}/${bundle.cases.length} profils PASS, écart max=${maxDiff.toFixed(6)} EUR`);
if (bundle.cases.length !== 18 || passed !== 18 || maxDiff > 0.01) {
  process.exit(1);
}
NODE_EOF
  exit 0
fi

CHROME_BIN=""
for cand in google-chrome chromium chromium-browser; do
  if command -v "$cand" >/dev/null 2>&1; then
    CHROME_BIN="$(command -v "$cand")"
    break
  fi
done

if [[ -z "$CHROME_BIN" ]]; then
  echo "[ERREUR] Ni node ni google-chrome/chromium disponible pour exécuter le harnais JS." >&2
  exit 1
fi

echo "[2/2] Node absent — repli Chrome headless ($CHROME_BIN) sur $PAYROLL_JS..."

HTML_RUNNER="$TMP_DIR/parity_runner.html"
DOM_OUT="$TMP_DIR/parity_dom.html"

python3 - "$PAYROLL_JS" "$GOLDEN_JSON" "$HTML_RUNNER" <<'PY_BUILD'
import json, pathlib, sys

payroll_js = pathlib.Path(sys.argv[1]).resolve()
golden_json = pathlib.Path(sys.argv[2]).read_text(encoding="utf-8")
# Évite toute fermeture accidentelle de balise script dans le JSON embarqué
golden_safe = golden_json.replace("</", "<\\/")
out_html = pathlib.Path(sys.argv[3])

html = f"""<!DOCTYPE html>
<html lang="fr">
<head><meta charset="utf-8"><title>Parité Go-JS</title></head>
<body>
<pre id="parity-result">INIT</pre>
<script src="{payroll_js.as_uri()}"></script>
<script>
(function () {{
  const outEl = document.getElementById('parity-result');
  const jsErrors = [];
  window.addEventListener('error', function (ev) {{
    jsErrors.push(String(ev.message || ev.error || 'unknown error'));
  }});
  try {{
    const bundle = {golden_safe};
    const fields = [
      'net_qse', 'retenues_qse', 'tib_titulaire', 'ifse_titulaire',
      'net_titulaire', 'retenues_titulaire', 'sft',
      'reforme_socle_prorata', 'reforme_var_prorata'
    ];
    let maxDiff = 0;
    let passed = 0;
    const rows = [];
    for (const c of bundle.cases) {{
      const inp = c.input;
      const cfg = {{
        STATUT_AGENT: inp.statut_agent,
        ETABLISSEMENT: inp.etablissement,
        CATEGORIE_QSE: inp.categorie_qse,
        CORPS_CIBLE: inp.corps_cible,
        GRADE_CIBLE: inp.grade_cible,
        GROUPE_CIBLE: inp.groupe_cible,
        TYPE_SERVICE: inp.type_service,
        MODE_COMPARAISON: inp.mode_comparaison,
        ECHELON_CIBLE: inp.echelon_cible,
        TE_COMPLEMENT: inp.te_complement,
        QUOTITE: inp.quotite,
        REFORME_MILLESIME: inp.reforme_millesime,
        REFORME_PRIME_RISQUE: inp.reforme_prime_risque
      }};
      const resQSE = calculerNetQSE_JS(inp.tib_qse, inp.primes_qse, inp.sft, null, inp.quotite, inp.annee);
      const prof = resoudreProfilTitulaire_JS(cfg, inp.inm_agent, inp.point_indice, bundle.grilles_indiciaires, bundle.rifseep_ofb);
      if (!prof) throw new Error('resoudreProfilTitulaire_JS null for ' + inp.id);
      const ifseTot = prof.ifseBase + prof.complement;
      const resTE = calculerNetTE_JS(prof.tib, ifseTot, inp.sft, 0, null);
      const ref = proratiserHaussesReforme_JS(calculerReformeHausses_JS(cfg, bundle.qse_referentiel), inp.quotite);
      const actual = {{
        net_qse: resQSE.netAPayer,
        retenues_qse: resQSE.totalRetenues,
        tib_titulaire: prof.tib,
        ifse_titulaire: ifseTot,
        net_titulaire: resTE.netAPayer,
        retenues_titulaire: resTE.totalRetenues,
        sft: inp.sft,
        reforme_socle_prorata: ref.socle,
        reforme_var_prorata: ref.variable
      }};
      let caseMax = 0;
      for (const f of fields) {{
        const diff = Math.abs(actual[f] - c.expected[f]);
        if (!Number.isFinite(diff)) throw new Error('NaN on ' + inp.id + '.' + f);
        if (diff > caseMax) caseMax = diff;
        if (diff > maxDiff) maxDiff = diff;
      }}
      if (caseMax <= 0.01) passed++;
      rows.push({{
        id: inp.id,
        net_qse: Number(actual.net_qse.toFixed(2)),
        net_te: Number(actual.net_titulaire.toFixed(2)),
        tib_te: Number(actual.tib_titulaire.toFixed(2)),
        ifse_te: Number(actual.ifse_titulaire.toFixed(2)),
        sft: Number(actual.sft.toFixed(2)),
        ret_qse: Number(actual.retenues_qse.toFixed(2)),
        ret_te: Number(actual.retenues_titulaire.toFixed(2)),
        max_diff: Number(caseMax.toFixed(6)),
        ok: caseMax <= 0.01
      }});
    }}
    outEl.textContent = JSON.stringify({{
      evaluated: rows.length,
      passed: passed,
      max_diff: Number(maxDiff.toFixed(6)),
      errors: jsErrors,
      rows: rows
    }});
  }} catch (err) {{
    outEl.textContent = JSON.stringify({{
      evaluated: 0,
      passed: 0,
      max_diff: 999999,
      errors: jsErrors.concat([String(err && err.stack ? err.stack : err)]),
      rows: []
    }});
  }}
}})();
</script>
</body>
</html>
"""
out_html.write_text(html, encoding="utf-8")
PY_BUILD

"$CHROME_BIN" --headless=new --disable-gpu --no-sandbox --allow-file-access-from-files --dump-dom "file://$HTML_RUNNER" >"$DOM_OUT" 2>"$TMP_DIR/chrome.err" || true

python3 - "$DOM_OUT" <<'PY_CHECK'
import html, json, re, sys

dom = open(sys.argv[1], encoding="utf-8", errors="replace").read()
m = re.search(r'<pre id="parity-result">(.*?)</pre>', dom, re.DOTALL)
if not m:
    print("[ERREUR] Élément #parity-result introuvable dans la sortie Chrome headless.", file=sys.stderr)
    sys.exit(1)

payload = json.loads(html.unescape(m.group(1)))
if payload.get("errors"):
    print("[ERREUR] Erreurs JS détectées :", payload["errors"], file=sys.stderr)
    sys.exit(1)

rows = payload.get("rows", [])
for r in rows:
    status = "PASS" if r["ok"] else "FAIL"
    print(f"{r['id']:<24} | netQSE={r['net_qse']:>8.2f} | netTE={r['net_te']:>8.2f} | tibTE={r['tib_te']:>8.2f} | ifseTE={r['ifse_te']:>7.2f} | sft={r['sft']:>6.2f} | diff={r['max_diff']:.4f} | {status}")

evaluated = payload.get("evaluated", 0)
passed = payload.get("passed", 0)
max_diff = payload.get("max_diff", 999999)
print(f"BILAN: {passed}/{evaluated} profils PASS, écart max={max_diff:.6f} EUR")
if evaluated != 18 or passed != 18 or max_diff > 0.01:
    sys.exit(1)
PY_CHECK
