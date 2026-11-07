//go:build !windows

/*
 * Copyright (C) 2026 Maurin Aguirre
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
