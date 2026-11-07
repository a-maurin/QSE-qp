#!/bin/bash
# Copyright (C) 2026 Maurin Aguirre
# Licensed under GNU General Public License v3 or later (GPL-3.0-or-later)
# Section 7b Attribution: QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$DIR"

echo "Compilation de la version Linux..."
(cd vGO && GOOS=linux go build -ldflags "-s -w" -o QSE-qp .)

echo "Compilation de la version Windows..."
(cd vGO && GOOS=windows go build -ldflags "-s -w" -o QSE-qp.exe .)

echo "Création de l'arborescence du pack..."
rm -rf QSE-qp_pack QSE-qp_pack.zip
mkdir -p QSE-qp_pack/vGO QSE-qp_pack/fichiers_sources

echo "Copie des fichiers de distribution..."
cp Lancer_QSE-qp.bat QSE-qp_pack/
cp Lancer_QSE-qp.sh QSE-qp_pack/
chmod +x QSE-qp_pack/Lancer_QSE-qp.sh
cp README.md QSE-qp_pack/
cp Lisez_moi_Lancement.txt QSE-qp_pack/
cp vGO/QSE-qp.exe QSE-qp_pack/vGO/
cp vGO/QSE-qp QSE-qp_pack/vGO/
chmod +x QSE-qp_pack/vGO/QSE-qp
if [ -f vGO/config.txt ]; then
    cp vGO/config.txt QSE-qp_pack/vGO/
else
    cp vGO/config.txt.dist QSE-qp_pack/vGO/config.txt
fi
cp vGO/template.html QSE-qp_pack/vGO/
cp vGO/grille_te.csv QSE-qp_pack/vGO/

echo "Création de l'archive QSE-qp_pack.zip..."
zip -r QSE-qp_pack.zip QSE-qp_pack > /dev/null
rm -rf QSE-qp_pack

echo "Terminé ! L'archive universelle QSE-qp_pack.zip (Windows + Linux) est prête."
