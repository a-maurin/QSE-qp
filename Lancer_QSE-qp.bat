@echo off
chcp 65001 >nul
REM Copyright (C) 2026 Maurin Aguirre
REM Licensed under GNU General Public License v3 or later (GPL-3.0-or-later)
REM Section 7b Attribution: QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

cd /d "%~dp0vGO"
start "" "QSE-qp.exe" %*

