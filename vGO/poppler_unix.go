//go:build !windows

/*
 * Copyright (C) 2026 Maurin Aguirre
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * Section 7b Additional Requirement:
 * Preservation of Author Attribution and Legal Notices:
 * QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3
 */

package main

import (
	"fmt"
	"os/exec"
)

func getPdfToTextPath() (string, func(), error) {
	if p, err := exec.LookPath("pdftotext"); err == nil {
		return p, func() {}, nil
	}
	return "", func() {}, fmt.Errorf("pdftotext introuvable. Veuillez installer poppler-utils (ex: sudo apt install poppler-utils)")
}
