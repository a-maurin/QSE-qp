@echo off
chcp 65001 >nul
REM Copyright (C) 2026 Maurin Aguirre
REM Licensed under GNU General Public License v3 or later (GPL-3.0-or-later)
REM Section 7b Attribution: QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

cd /d "%~dp0"

echo Compilation de la version Windows...
pushd "%~dp0vGO"
set GOOS=windows
go build -ldflags "-s -w" -o QSE-qp.exe .
if %ERRORLEVEL% neq 0 (
    popd
    echo Erreur de compilation Windows. L'empaquetage a ete annule.
    pause
    exit /b %ERRORLEVEL%
)

echo Compilation de la version Linux...
set GOOS=linux
go build -ldflags "-s -w" -o QSE-qp .
if %ERRORLEVEL% neq 0 (
    popd
    echo Erreur de compilation Linux. L'empaquetage a ete annule.
    pause
    exit /b %ERRORLEVEL%
)
set GOOS=
popd

echo Creation du dossier QSE-qp_pack...
if exist QSE-qp_pack rmdir /s /q QSE-qp_pack
if exist QSE-qp_pack.zip del /f /q QSE-qp_pack.zip
mkdir QSE-qp_pack
mkdir QSE-qp_pack\vGO
mkdir QSE-qp_pack\fichiers_sources

echo Copie des fichiers...
copy Lancer_QSE-qp.bat QSE-qp_pack\ >nul
copy Lancer_QSE-qp.sh QSE-qp_pack\ >nul
copy README.md QSE-qp_pack\ >nul
copy LICENSE QSE-qp_pack\ >nul
copy THIRD_PARTY_NOTICES.txt QSE-qp_pack\ >nul
copy Lisez_moi_Lancement.txt QSE-qp_pack\ >nul
copy vGO\QSE-qp.exe QSE-qp_pack\vGO\ >nul
copy vGO\QSE-qp QSE-qp_pack\vGO\ >nul
copy vGO\config.txt.dist QSE-qp_pack\vGO\config.txt >nul
copy vGO\grille_te.csv QSE-qp_pack\vGO\ >nul
xcopy /E /I /Y vGO\data QSE-qp_pack\vGO\data >nul

echo Creation de l'archive QSE-qp_pack.zip...
powershell -Command "Compress-Archive -Path 'QSE-qp_pack' -DestinationPath 'QSE-qp_pack.zip' -Force"

echo Nettoyage...
rmdir /s /q QSE-qp_pack

echo Termine ! Le fichier QSE-qp_pack.zip (Windows + Linux) est pret.
exit /b 0
