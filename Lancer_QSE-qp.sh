#!/bin/bash
# Copyright (C) 2026 Maurin Aguirre
# Licensed under GNU General Public License v3 or later (GPL-3.0-or-later)
# Section 7b Attribution: QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$DIR/vGO" || exit 1

if [ -f "./QSE-qp" ]; then
    ./QSE-qp "$@"
else
    go run . "$@"
fi
