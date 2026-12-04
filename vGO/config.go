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
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var auditMu sync.Mutex

func sanitizeConfigValue(s string, stripSemicolon bool) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	if stripSemicolon {
		s = strings.ReplaceAll(s, ";", ",")
	}
	return strings.TrimSpace(s)
}

func sanitizeIdent(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(s)) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '+' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func sanitizeComplementIdent(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(s)) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '+' || r == ':' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isValidTeComplement(s string) bool {
	switch s {
	case "NONE", "IDF", "BMI", "GUYANE", "CORSE", "REFERENT_THEMATIQUE",
		"DIRECTEUR_NATIONAL_OU_REGIONAL", "DIRECTEUR_ADJOINT_OU_DELEGUE_PNM_FACADE",
		"AAE_1ER_GRADE_3E_POSTE_DN_G4", "IDF_TRANSITOIRE_AVANT_2021":
		return true
	}
	return strings.HasPrefix(s, "INFORMATIQUE:") || strings.HasPrefix(s, "COMITE_DOMAINE:")
}

func logAudit(msg string) {
	auditMu.Lock()
	defer auditMu.Unlock()
	logPath := "audit.log"
	if _, err := os.Stat("vGO"); err == nil && !strings.HasSuffix(filepath.Clean(mustGetWd()), "vGO") {
		logPath = filepath.Join("vGO", "audit.log")
	}
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err == nil {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		_, _ = f.WriteString(fmt.Sprintf("[%s] %s\n", timestamp, sanitizeConfigValue(msg, false)))
		_ = f.Close()
	}
}

func mustGetWd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

var configPathOverride string

func resolveConfigPath() string {
	if configPathOverride != "" {
		return configPathOverride
	}
	candidates := []string{"config.txt", "vGO/config.txt", "../config.txt"}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "config.txt"
}

func defaultAppConfig() AppConfig {
	return AppConfig{
		Etablissement:         "OFB",
		StatutAgent:           "QSE",
		CategorieQSE:          "B1",
		CorpsCible:            "TE",
		GradeCible:            "B1",
		GroupeCible:           "G3",
		TypeService:           "TERRITORIAL",
		ModeComparaison:       "INM",
		EchelonCible:          1,
		Quotite:               100.0,
		QuotiteAuto:           true,
		ReformeMillesime:      "2026-11",
		TeGradeCible:          "B1",
		TeGroupeCible:         3,
		TeComplement:          "NONE",
		TeCiaMode:             "BAREME",
		TeCiaNiveauPoste:      "D",
		TeCiaNiveauPerf:       3,
		TeTauxNet:             0.8144,
		TeCiaAnnuel:           200.0,
		ExclureSft:            true,
		AjusterAcompte:        true,
		NeutraliserMutuelle:   true,
		ReformeHausseSocle:    1445.0,
		ReformeHausseVariable: 275.0,
		ReformePrimeRisque:    false,
		ReformeModulation:     0.0,
		Corrections:           make(map[string]ManualCorrection),
	}
}

// NormalizeConfig assure la cohérence et la rétrocompatibilité entre champs v0.1.1 (TE_*) et v0.2.
func NormalizeConfig(cfg *AppConfig) {
	ensureReferentielsLoaded()
	switch strings.ToUpper(strings.TrimSpace(cfg.Etablissement)) {
	case "OFB", "PNX_CONSERVATOIRE", "PNX", "CONSERVATOIRE":
		cfg.Etablissement = strings.ToUpper(strings.TrimSpace(cfg.Etablissement))
	default:
		cfg.Etablissement = "OFB"
	}
	switch strings.ToUpper(strings.TrimSpace(cfg.StatutAgent)) {
	case "QSE", "DECRET_86_83", "CONTRAT_PROJET":
		cfg.StatutAgent = strings.ToUpper(strings.TrimSpace(cfg.StatutAgent))
	default:
		cfg.StatutAgent = "QSE"
	}
	cfg.CategorieQSE = sanitizeIdent(cfg.CategorieQSE)
	if _, ok := ReformeBaremes[cfg.CategorieQSE]; !ok {
		cfg.CategorieQSE = "B1"
	}

	cfg.CorpsCible = sanitizeIdent(cfg.CorpsCible)
	if cfg.CorpsCible == "" {
		cfg.CorpsCible = "TE"
	}
	refMu.RLock()
	gRef := grillesRef
	refMu.RUnlock()
	if gRef != nil {
		if _, ok := gRef.Corps[cfg.CorpsCible]; !ok {
			cfg.CorpsCible = "TE"
		}
	}

	// Résolution rétrocompatible du grade cible
	cfg.GradeCible = sanitizeIdent(cfg.GradeCible)
	cfg.TeGradeCible = sanitizeIdent(cfg.TeGradeCible)
	if cfg.GradeCible == "" {
		if cfg.TeGradeCible != "" {
			cfg.GradeCible = cfg.TeGradeCible
		} else if cfg.CorpsCible == "TE" {
			cfg.GradeCible = "B1"
		}
	}
	if cfg.CorpsCible == "TE" {
		switch cfg.GradeCible {
		case "TE", "":
			cfg.GradeCible = "B1"
		case "TSE":
			cfg.GradeCible = "B2"
		case "CTE":
			cfg.GradeCible = "B3"
		}
		cfg.TeGradeCible = cfg.GradeCible
	} else if cfg.TeGradeCible == "" {
		cfg.TeGradeCible = "B1"
	}

	// Résolution rétrocompatible du groupe cible
	if strings.TrimSpace(cfg.GroupeCible) != "" {
		cfg.GroupeCible = NormalizeGroupeCible(cfg.GroupeCible)
	} else if cfg.TeGroupeCible >= 1 && cfg.TeGroupeCible <= 4 {
		cfg.GroupeCible = fmt.Sprintf("G%d", cfg.TeGroupeCible)
	} else {
		cfg.GroupeCible = "G3"
	}
	if cfg.TeGroupeCible < 1 || cfg.TeGroupeCible > 3 {
		maj := groupeMajorInt(cfg.GroupeCible)
		if maj > 3 {
			maj = 3
		}
		cfg.TeGroupeCible = maj
	}

	switch strings.ToUpper(strings.TrimSpace(cfg.TypeService)) {
	case "NATIONAL":
		cfg.TypeService = "NATIONAL"
	default:
		cfg.TypeService = "TERRITORIAL"
	}

	switch strings.ToUpper(strings.TrimSpace(cfg.ModeComparaison)) {
	case "ECHELON":
		cfg.ModeComparaison = "ECHELON"
	default:
		cfg.ModeComparaison = "INM"
	}
	if cfg.EchelonCible <= 0 {
		cfg.EchelonCible = 1
	}
	if cfg.Quotite <= 0 || cfg.Quotite > 100.0 {
		cfg.Quotite = 100.0
	}
	switch strings.TrimSpace(cfg.ReformeMillesime) {
	case "2026-07", "2026_07":
		cfg.ReformeMillesime = "2026-07"
	default:
		cfg.ReformeMillesime = "2026-11"
	}

	cfg.TeComplement = sanitizeComplementIdent(cfg.TeComplement)
	if !isValidTeComplement(cfg.TeComplement) {
		cfg.TeComplement = "NONE"
	}
	if cfg.CorpsCible == "ATE" && cfg.TeComplement != "NONE" && cfg.TeComplement != "IDF" && cfg.TeComplement != "BMI" {
		cfg.TeComplement = "NONE"
	}
	switch strings.ToUpper(strings.TrimSpace(cfg.TeCiaMode)) {
	case "CUSTOM":
		cfg.TeCiaMode = "CUSTOM"
	default:
		cfg.TeCiaMode = "BAREME"
	}
	switch strings.ToUpper(strings.TrimSpace(cfg.TeCiaNiveauPoste)) {
	case "A", "B", "C", "D":
		cfg.TeCiaNiveauPoste = strings.ToUpper(strings.TrimSpace(cfg.TeCiaNiveauPoste))
	default:
		cfg.TeCiaNiveauPoste = "D"
	}
	if cfg.TeCiaNiveauPerf < 1 || cfg.TeCiaNiveauPerf > 5 {
		cfg.TeCiaNiveauPerf = 3
	}

	cfg.GrilleNonVerifiee = !isGradeVerifie100Pct(cfg.CorpsCible, cfg.GradeCible)
}

func saveConfig(config AppConfig) error {
	NormalizeConfig(&config)
	var sb strings.Builder
	sb.WriteString("# Configuration Salarié & Application QSE-qp\n\n")
	if dl := sanitizeConfigValue(config.DownloadsDir, false); dl != "" {
		sb.WriteString(fmt.Sprintf("DOWNLOADS_DIR=%s\n", dl))
	}
	sb.WriteString(fmt.Sprintf("ETABLISSEMENT=%s\n", config.Etablissement))
	sb.WriteString(fmt.Sprintf("STATUT_AGENT=%s\n", config.StatutAgent))
	sb.WriteString(fmt.Sprintf("CATEGORIE_QSE=%s\n", config.CategorieQSE))
	sb.WriteString(fmt.Sprintf("CORPS_CIBLE=%s\n", config.CorpsCible))
	sb.WriteString(fmt.Sprintf("GRADE_CIBLE=%s\n", config.GradeCible))
	sb.WriteString(fmt.Sprintf("GROUPE_CIBLE=%s\n", config.GroupeCible))
	sb.WriteString(fmt.Sprintf("TYPE_SERVICE=%s\n", config.TypeService))
	sb.WriteString(fmt.Sprintf("MODE_COMPARAISON=%s\n", config.ModeComparaison))
	sb.WriteString(fmt.Sprintf("ECHELON_CIBLE=%d\n", config.EchelonCible))
	sb.WriteString(fmt.Sprintf("QUOTITE=%.2f\n", config.Quotite))
	sb.WriteString(fmt.Sprintf("QUOTITE_AUTO=%t\n", config.QuotiteAuto))
	sb.WriteString(fmt.Sprintf("REFORME_MILLESIME=%s\n", config.ReformeMillesime))
	sb.WriteString(fmt.Sprintf("TE_GRADE_CIBLE=%s\n", config.TeGradeCible))
	sb.WriteString(fmt.Sprintf("TE_GROUPE_CIBLE=%d\n", config.TeGroupeCible))
	sb.WriteString(fmt.Sprintf("TE_COMPLEMENT=%s\n", config.TeComplement))
	sb.WriteString(fmt.Sprintf("TE_CIA_MODE=%s\n", config.TeCiaMode))
	sb.WriteString(fmt.Sprintf("TE_CIA_NIVEAU_POSTE=%s\n", config.TeCiaNiveauPoste))
	sb.WriteString(fmt.Sprintf("TE_CIA_NIVEAU_PERF=%d\n", config.TeCiaNiveauPerf))
	sb.WriteString(fmt.Sprintf("TE_CIA_ANNUEL=%.2f\n", config.TeCiaAnnuel))
	sb.WriteString(fmt.Sprintf("TE_TAUX_NET=%.4f\n", config.TeTauxNet))
	sb.WriteString(fmt.Sprintf("EXCLURE_SFT=%t\n", config.ExclureSft))
	sb.WriteString(fmt.Sprintf("AJUSTER_ACOMPTE=%t\n", config.AjusterAcompte))
	sb.WriteString(fmt.Sprintf("NEUTRALISER_MUTUELLE=%t\n", config.NeutraliserMutuelle))
	sb.WriteString(fmt.Sprintf("REFORME_HAUSSE_SOCLE=%.2f\n", config.ReformeHausseSocle))
	sb.WriteString(fmt.Sprintf("REFORME_HAUSSE_VARIABLE=%.2f\n", config.ReformeHausseVariable))
	sb.WriteString(fmt.Sprintf("REFORME_PRIME_RISQUE=%t\n", config.ReformePrimeRisque))
	sb.WriteString(fmt.Sprintf("REFORME_MODULATION=%.2f\n", config.ReformeModulation))
	if config.SimIndice != nil {
		sb.WriteString(fmt.Sprintf("SIM_INDICE=%.0f\n", *config.SimIndice))
	}
	if config.SimSft != nil {
		sb.WriteString(fmt.Sprintf("SIM_SFT=%.2f\n", *config.SimSft))
	}
	if config.SimIsr != nil {
		sb.WriteString(fmt.Sprintf("SIM_ISR=%.2f\n", *config.SimIsr))
	}
	if config.SimTauxPas != nil {
		sb.WriteString(fmt.Sprintf("SIM_TAUX_PAS=%.2f\n", *config.SimTauxPas))
	}
	for _, p := range config.Primes {
		code := sanitizeConfigValue(p.Code, true)
		name := sanitizeConfigValue(p.Name, true)
		sb.WriteString(fmt.Sprintf("PRIME=%s;%s;%.4f;%t\n", code, name, p.NetRate, p.Exceptional))
	}
	for dateKey, c := range config.Corrections {
		dk := sanitizeConfigValue(dateKey, true)
		comment := sanitizeConfigValue(c.Comment, true)
		np, ns, na := "", "", ""
		if c.NetPaye != nil {
			np = fmt.Sprintf("%.2f", *c.NetPaye)
		}
		if c.NetSocial != nil {
			ns = fmt.Sprintf("%.2f", *c.NetSocial)
		}
		if c.NetAvantImpot != nil {
			na = fmt.Sprintf("%.2f", *c.NetAvantImpot)
		}
		sb.WriteString(fmt.Sprintf("CORRECTION=%s;%s;%s;%s;%s\n", dk, np, ns, na, comment))
	}

	configPath := resolveConfigPath()
	return os.WriteFile(configPath, []byte(sb.String()), 0600)
}

func readConfig() AppConfig {
	config := defaultAppConfig()

	configPath := resolveConfigPath()
	content, err := os.ReadFile(configPath)
	if err != nil {
		NormalizeConfig(&config)
		_ = saveConfig(config)
		return config
	}

	migrated := false
	hasGradeCible := false
	hasGroupeCible := false
	hasTeGrade := false
	hasTeGroupe := false
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if !strings.Contains(line, "=") {
			if _, err := os.Stat(line); err == nil {
				config.DownloadsDir = line
			}
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch key {
		case "DOWNLOADS_DIR":
			config.DownloadsDir = val
		case "ETABLISSEMENT":
			valUpper := strings.ToUpper(val)
			if valUpper == "OFB" || valUpper == "PNX_CONSERVATOIRE" || valUpper == "PNX" || valUpper == "CONSERVATOIRE" {
				config.Etablissement = valUpper
			}
		case "STATUT_AGENT":
			valUpper := strings.ToUpper(val)
			if valUpper == "QSE" || valUpper == "DECRET_86_83" || valUpper == "CONTRAT_PROJET" {
				config.StatutAgent = valUpper
			}
		case "CATEGORIE_QSE":
			valUpper := strings.ToUpper(val)
			if _, ok := ReformeBaremes[valUpper]; ok {
				config.CategorieQSE = valUpper
			}
		case "CORPS_CIBLE":
			if val != "" {
				config.CorpsCible = strings.ToUpper(val)
			}
		case "GRADE_CIBLE":
			if val != "" {
				config.GradeCible = strings.ToUpper(val)
				hasGradeCible = true
			}
		case "GROUPE_CIBLE":
			if val != "" {
				config.GroupeCible = NormalizeGroupeCible(val)
				hasGroupeCible = true
			}
		case "TYPE_SERVICE":
			valUpper := strings.ToUpper(val)
			if valUpper == "NATIONAL" || valUpper == "TERRITORIAL" {
				config.TypeService = valUpper
			}
		case "MODE_COMPARAISON":
			valUpper := strings.ToUpper(val)
			if valUpper == "INM" || valUpper == "ECHELON" {
				config.ModeComparaison = valUpper
			}
		case "ECHELON_CIBLE":
			if e, err := strconv.Atoi(val); err == nil && e > 0 {
				config.EchelonCible = e
			}
		case "QUOTITE":
			if q, err := strconv.ParseFloat(val, 64); err == nil && q > 0 && q <= 100 {
				config.Quotite = q
			}
		case "QUOTITE_AUTO":
			if b, err := strconv.ParseBool(val); err == nil {
				config.QuotiteAuto = b
			}
		case "REFORME_MILLESIME":
			if val == "2026-07" || val == "2026-11" || val == "2026_11" {
				config.ReformeMillesime = strings.ReplaceAll(val, "_", "-")
			}
		case "REFORME_PRIME_RISQUE":
			if b, err := strconv.ParseBool(val); err == nil {
				config.ReformePrimeRisque = b
			}
		case "REFORME_MODULATION":
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				config.ReformeModulation = f
			}
		case "TE_GRADE_CIBLE":
			valUpper := strings.ToUpper(val)
			if valUpper == "TE" {
				config.TeGradeCible = "B1"
				migrated = true
				hasTeGrade = true
			} else if valUpper == "B1" || valUpper == "B2" || valUpper == "B3" || valUpper == "TSE" || valUpper == "CTE" {
				if valUpper == "TSE" {
					valUpper = "B2"
				}
				if valUpper == "CTE" {
					valUpper = "B3"
				}
				config.TeGradeCible = valUpper
				hasTeGrade = true
			}
		case "TE_GROUPE_CIBLE":
			if g, err := strconv.Atoi(val); err == nil && (g == 1 || g == 2 || g == 3) {
				config.TeGroupeCible = g
				hasTeGroupe = true
			}
		case "TE_COMPLEMENT":
			valUpper := sanitizeComplementIdent(val)
			if isValidTeComplement(valUpper) {
				config.TeComplement = valUpper
			}
		case "TE_CIA_MODE":
			valUpper := strings.ToUpper(val)
			if valUpper == "BAREME" || valUpper == "CUSTOM" {
				config.TeCiaMode = valUpper
			}
		case "TE_CIA_NIVEAU_POSTE":
			valUpper := strings.ToUpper(val)
			if valUpper == "A" || valUpper == "B" || valUpper == "C" || valUpper == "D" {
				config.TeCiaNiveauPoste = valUpper
			}
		case "TE_CIA_NIVEAU_PERF":
			if p, err := strconv.Atoi(val); err == nil && p >= 1 && p <= 5 {
				config.TeCiaNiveauPerf = p
			}
		case "TE_TAUX_NET":
			if t, err := strconv.ParseFloat(val, 64); err == nil {
				config.TeTauxNet = t
			}
		case "TE_CIA_ANNUEL":
			if c, err := strconv.ParseFloat(val, 64); err == nil {
				config.TeCiaAnnuel = c
			}
		case "EXCLURE_SFT":
			if b, err := strconv.ParseBool(val); err == nil {
				config.ExclureSft = b
			}
		case "AJUSTER_ACOMPTE":
			if b, err := strconv.ParseBool(val); err == nil {
				config.AjusterAcompte = b
			}
		case "NEUTRALISER_MUTUELLE":
			if b, err := strconv.ParseBool(val); err == nil {
				config.NeutraliserMutuelle = b
			}
		case "REFORME_HAUSSE_SOCLE":
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				config.ReformeHausseSocle = f
			}
		case "REFORME_HAUSSE_VARIABLE":
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				config.ReformeHausseVariable = f
			}
		case "SIM_INDICE":
			if f, err := strconv.ParseFloat(val, 64); err == nil && f > 0 {
				config.SimIndice = &f
			}
		case "SIM_SFT":
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				config.SimSft = &f
			}
		case "SIM_ISR":
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				config.SimIsr = &f
			}
		case "SIM_TAUX_PAS":
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				config.SimTauxPas = &f
			}
		case "PRIME":
			primeParts := strings.Split(val, ";")
			if len(primeParts) >= 3 {
				code := strings.TrimSpace(primeParts[0])
				name := strings.TrimSpace(primeParts[1])
				rate, err := strconv.ParseFloat(strings.TrimSpace(primeParts[2]), 64)
				if err == nil {
					exceptional := false
					if len(primeParts) >= 4 {
						exceptional, _ = strconv.ParseBool(strings.TrimSpace(primeParts[3]))
					}
					config.Primes = append(config.Primes, PrimeConfig{
						Code:        code,
						Name:        name,
						NetRate:     rate,
						Exceptional: exceptional,
					})
				}
			}
		case "CORRECTION":
			corrParts := strings.Split(val, ";")
			if len(corrParts) >= 4 {
				dateKey := strings.TrimSpace(corrParts[0])
				var np, ns, na *float64
				if val1 := strings.TrimSpace(corrParts[1]); val1 != "" {
					if f, err := strconv.ParseFloat(val1, 64); err == nil {
						np = &f
					}
				}
				if val2 := strings.TrimSpace(corrParts[2]); val2 != "" {
					if f, err := strconv.ParseFloat(val2, 64); err == nil {
						ns = &f
					}
				}
				if val3 := strings.TrimSpace(corrParts[3]); val3 != "" {
					if f, err := strconv.ParseFloat(val3, 64); err == nil {
						na = &f
					}
				}
				comment := ""
				if len(corrParts) > 4 {
					comment = strings.TrimSpace(corrParts[4])
				}
				config.Corrections[dateKey] = ManualCorrection{
					NetPaye:       np,
					NetSocial:     ns,
					NetAvantImpot: na,
					Comment:       comment,
				}
			}
		}
	}

	if !hasGradeCible && hasTeGrade && config.CorpsCible == "TE" {
		config.GradeCible = config.TeGradeCible
	}
	if !hasGroupeCible && hasTeGroupe {
		config.GroupeCible = fmt.Sprintf("G%d", config.TeGroupeCible)
	}
	NormalizeConfig(&config)

	if len(config.Primes) == 0 {
		config.Primes = []PrimeConfig{
			{Code: "202468", Name: "ISR Part Fixe", NetRate: 0.8144, Exceptional: false},
			{Code: "202470", Name: "ISR Part Variable", NetRate: 0.8144, Exceptional: true},
		}
	}

	if migrated {
		_ = saveConfig(config)
		logAudit("Migration de config.txt effectuée (TE -> B1)")
	}

	return config
}

func getCandidateDownloadDirs(config AppConfig) []string {
	var candidates []string

	if config.DownloadsDir != "" {
		candidates = append(candidates, config.DownloadsDir)
	}

	homeDir, err := os.UserHomeDir()
	if err == nil && homeDir != "" {
		if runtime.GOOS != "windows" {
			xdgFile := filepath.Join(homeDir, ".config", "user-dirs.dirs")
			if content, err := os.ReadFile(xdgFile); err == nil {
				for _, line := range strings.Split(string(content), "\n") {
					line = strings.TrimSpace(line)
					if strings.HasPrefix(line, "XDG_DOWNLOAD_DIR=") {
						val := strings.TrimPrefix(line, "XDG_DOWNLOAD_DIR=")
						val = strings.Trim(val, "\"")
						val = strings.ReplaceAll(val, "$HOME", homeDir)
						if val != "" {
							candidates = append(candidates, val)
						}
					}
				}
			}
		}
		candidates = append(candidates, filepath.Join(homeDir, "Téléchargements"))
		candidates = append(candidates, filepath.Join(homeDir, "Downloads"))
	}

	if runtime.GOOS == "windows" {
		for _, envKey := range []string{"OneDrive", "OneDriveCommercial", "OneDriveConsumer", "USERPROFILE"} {
			if base := strings.TrimSpace(os.Getenv(envKey)); base != "" {
				candidates = append(candidates,
					filepath.Join(base, "Téléchargements"),
					filepath.Join(base, "Downloads"),
				)
			}
		}
	}

	seen := make(map[string]bool)
	var validDirs []string
	for _, d := range candidates {
		cleaned := filepath.Clean(d)
		if !seen[cleaned] {
			seen[cleaned] = true
			if info, err := os.Stat(cleaned); err == nil && info.IsDir() {
				validDirs = append(validDirs, cleaned)
			}
		}
	}
	return validDirs
}
