/*
 * Copyright (C) 2026 Maurin Aguirre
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
	"time"
)

func logAudit(msg string) {
	logPath := "audit.log"
	if _, err := os.Stat("vGO"); err == nil && !strings.HasSuffix(filepath.Clean(mustGetWd()), "vGO") {
		logPath = filepath.Join("vGO", "audit.log")
	}
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		_, _ = f.WriteString(fmt.Sprintf("[%s] %s\n", timestamp, msg))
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

func saveConfig(config AppConfig) error {
	var sb strings.Builder
	sb.WriteString("# Configuration Salarié & Application QSE-qp\n\n")
	if config.DownloadsDir != "" {
		sb.WriteString(fmt.Sprintf("DOWNLOADS_DIR=%s\n", config.DownloadsDir))
	}
	sb.WriteString(fmt.Sprintf("ETABLISSEMENT=%s\n", config.Etablissement))
	sb.WriteString(fmt.Sprintf("CATEGORIE_QSE=%s\n", config.CategorieQSE))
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
		sb.WriteString(fmt.Sprintf("PRIME=%s;%s;%.4f;%t\n", p.Code, p.Name, p.NetRate, p.Exceptional))
	}
	for dateKey, c := range config.Corrections {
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
		sb.WriteString(fmt.Sprintf("CORRECTION=%s;%s;%s;%s;%s\n", dateKey, np, ns, na, c.Comment))
	}

	configPath := resolveConfigPath()
	return os.WriteFile(configPath, []byte(sb.String()), 0644)
}

func readConfig() AppConfig {
	config := AppConfig{
		Etablissement:         "OFB",
		CategorieQSE:          "B1",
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
		ReformeHausseSocle:    545.0,
		ReformeHausseVariable: 275.0,
		ReformePrimeRisque:    false,
		ReformeModulation:     0.0,
		Corrections:           make(map[string]ManualCorrection),
	}

	configPath := resolveConfigPath()
	content, err := os.ReadFile(configPath)
	if err != nil {
		_ = saveConfig(config)
		return config
	}

	migrated := false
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
		case "CATEGORIE_QSE":
			valUpper := strings.ToUpper(val)
			if _, ok := ReformeBaremes[valUpper]; ok {
				config.CategorieQSE = valUpper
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
			} else if valUpper == "B1" || valUpper == "B2" || valUpper == "B3" || valUpper == "TSE" || valUpper == "CTE" {
				if valUpper == "TSE" {
					valUpper = "B2"
				}
				if valUpper == "CTE" {
					valUpper = "B3"
				}
				config.TeGradeCible = valUpper
			}
		case "TE_GROUPE_CIBLE":
			if g, err := strconv.Atoi(val); err == nil && (g == 1 || g == 2 || g == 3) {
				config.TeGroupeCible = g
			}
		case "TE_COMPLEMENT":
			valUpper := strings.ToUpper(val)
			if valUpper == "NONE" || valUpper == "IDF" || valUpper == "BMI" {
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
