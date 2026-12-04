@echo off
chcp 65001 >nul
REM Copyright (C) 2026 Maurin Aguirre
REM Licensed under GNU General Public License v3 or later (GPL-3.0-or-later)
REM Section 7b Attribution: QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

echo Compilation du programme Go...
pushd "%~dp0vGO"
go build -ldflags "-s -w" -o QSE-qp.exe .
if %ERRORLEVEL% neq 0 (
    popd
    echo Erreur lors de la compilation.
    pause
    exit /b %ERRORLEVEL%
)
echo Compilation reussie !
echo Lancement de QSE-qp pour regenerer index.html...
QSE-qp.exe
popd
echo Regeneration terminee avec succes !
exit /b 0
