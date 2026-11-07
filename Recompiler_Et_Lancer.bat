@echo off
REM Copyright (C) 2026 Maurin Aguirre
REM Licensed under GNU General Public License v3 or later (GPL-3.0-or-later)
REM Section 7b Attribution: QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

echo Compilation du programme Go...
go build -ldflags "-s -w" -o vGO\QSE-qp.exe .\vGO
if %ERRORLEVEL% neq 0 (
    echo Erreur lors de la compilation.
    pause
    exit /b %ERRORLEVEL%
)
echo Compilation reussie !
echo Lancement de QSE-qp pour regenerer index.html...
cd vGO
QSE-qp.exe
echo Regeneration terminee avec succes !
exit
