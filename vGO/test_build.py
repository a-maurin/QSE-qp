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

import subprocess

try:
    result = subprocess.run(["go", "build", "-o", "QSE-qp.exe"], capture_output=True, text=True, cwd="c:/Users/aguirre.maurin/Documents/repertoire_personnel/salaire_qse/vGO")
    with open("c:/Users/aguirre.maurin/Documents/repertoire_personnel/salaire_qse/vGO/build_output.txt", "w") as f:
        f.write(f"Returncode: {result.returncode}\n")
        f.write(f"STDOUT:\n{result.stdout}\n")
        f.write(f"STDERR:\n{result.stderr}\n")
except Exception as e:
    with open("c:/Users/aguirre.maurin/Documents/repertoire_personnel/salaire_qse/vGO/build_output.txt", "w") as f:
        f.write(f"Exception: {e}")
