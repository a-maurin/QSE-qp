//go:build windows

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
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed utils/*
var popplerFS embed.FS

func getPdfToTextPath() (string, func(), error) {
	if p, err := exec.LookPath("pdftotext.exe"); err == nil {
		return p, func() {}, nil
	}
	if p, err := exec.LookPath("pdftotext"); err == nil {
		return p, func() {}, nil
	}

	tempDir, err := os.MkdirTemp("", "poppler_embedded_*")
	if err != nil {
		return "", func() {}, fmt.Errorf("impossible de créer le dossier temporaire: %w", err)
	}

	err = fs.WalkDir(popplerFS, "utils", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(tempDir, path), 0755)
		}
		data, err := popplerFS.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(tempDir, path), data, 0755)
	})
	if err != nil {
		os.RemoveAll(tempDir)
		return "", func() {}, fmt.Errorf("impossible d'extraire poppler: %w", err)
	}

	var exePath string
	_ = filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if strings.HasSuffix(strings.ToLower(path), "pdftotext.exe") {
			exePath = path
		}
		return nil
	})

	if exePath == "" {
		os.RemoveAll(tempDir)
		return "", func() {}, fmt.Errorf("pdftotext.exe introuvable dans le dossier utils embarqué")
	}

	cleanup := func() {
		_ = os.RemoveAll(tempDir)
	}
	return exePath, cleanup, nil
}
