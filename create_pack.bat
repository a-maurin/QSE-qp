@echo off
REM Copyright (C) 2026 Maurin Aguirre
REM Licensed under GNU General Public License v3 or later (GPL-3.0-or-later)
REM Section 7b Attribution: QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

echo Compilation de la version allegee...
go build -ldflags "-s -w" -o vGO\QSE-qp.exe .\vGO
if %ERRORLEVEL% neq 0 (
    echo Erreur de compilation. L'empaquetage a ete annule.
    pause
    exit /b %ERRORLEVEL%
)

echo Creation du dossier QSE-qp_pack...
mkdir QSE-qp_pack
mkdir QSE-qp_pack\vGO
mkdir QSE-qp_pack\fichiers_sources

echo Copie des fichiers...
copy Lancer_QSE-qp.bat QSE-qp_pack\ >nul
copy README.md QSE-qp_pack\ >nul
copy Lisez_moi_Lancement.txt QSE-qp_pack\ >nul
copy vGO\QSE-qp.exe QSE-qp_pack\vGO\ >nul
if exist vGO\config.txt (
    copy vGO\config.txt QSE-qp_pack\vGO\ >nul
) else (
    copy vGO\config.txt.dist QSE-qp_pack\vGO\config.txt >nul
)
copy vGO\template.html QSE-qp_pack\vGO\ >nul
copy doc\grille_te.csv QSE-qp_pack\vGO\ >nul

echo Creation de l'archive QSE-qp_pack.zip...
powershell -Command "Compress-Archive -Path 'QSE-qp_pack\*' -DestinationPath 'QSE-qp_pack.zip' -Force"

echo Nettoyage...
rmdir /s /q QSE-qp_pack

echo Termine ! Le fichier QSE-qp_pack.zip est pret.
exit
