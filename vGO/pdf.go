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
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	numRegex              = regexp.MustCompile(`(?:-[ \x{00A0}\x{202F}]?)?\d+(?:[ \x{00A0}\x{202F}]\d{3})*[,\.]\d{2}-?`)
	tempsTravailRegex     = regexp.MustCompile(`(?i)TEMPS\s+DE\s+TRAVAIL\s+(\d+(?:[.,]\d+)?)\s*H`)
	tempsPartielPctRegex  = regexp.MustCompile(`(?i)TEMPS\s+PARTIEL[^\n\r]{0,25}?(\d{2}(?:[.,]\d+)?)\s*%`)
	rubricEuroRegex       = regexp.MustCompile(`^\s*(\d{6})\s+(.+?)\s+€\s+(.*)$`)
	rubricFallbackRegex   = regexp.MustCompile(`^\s*(\d{6})\s+(.+?)\s+((?:-[ \x{00A0}\x{202F}]?)?\d+(?:[ \x{00A0}\x{202F}]\d{3})*[,\.]\d{2}-?)\s*$`)
	netAPayerLineRegex    = regexp.MustCompile(`(?i)NET\s+[ÀA]\s+PAYER`)
	dupParenSuffixRegex   = regexp.MustCompile(`\s*\(\d+\)\s*$`)
	dupDashSuffixRegex    = regexp.MustCompile(`-\d+\s*$`)
	pdfExtInsensitiveRe   = regexp.MustCompile(`(?i)\.pdf$`)
	inmEnteteTokenRegex   = regexp.MustCompile(`^\d{3,4}$`)
	stdFilenameRegex      = regexp.MustCompile(`(?i)^(\d{4})_(\d{2})_BP_([A-Za-z0-9àâäéèêëîïôöùûüç\s()-]+)\.pdf$`)
	ensapFilenameRegex    = regexp.MustCompile(`(?i)^BP[_-](\d{4})(\d{2})[_A-Za-z0-9\s()-]*\.pdf$`)
)

func snapQuotiteStatutaire(pct float64) float64 {
	if pct <= 0 {
		return 0
	}
	for _, palier := range []float64{50, 60, 70, 80, 90, 100} {
		if math.Abs(pct-palier) <= 0.5 {
			return palier
		}
	}
	if pct > 100.0 {
		return 100.0
	}
	return math.Round(pct*10.0) / 10.0
}

// detectQuotiteFromText extrait la quotité de travail depuis les mentions d'en-tête ENSAP
// (TEMPS DE TRAVAIL <heures> H rapporté à 151,67 H, ou mention TEMPS PARTIEL <pct> %).
func detectQuotiteFromText(text string) float64 {
	if m := tempsTravailRegex.FindStringSubmatch(text); len(m) >= 2 {
		if heures, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64); err == nil && heures > 0 {
			return snapQuotiteStatutaire((heures / 151.67) * 100.0)
		}
	}
	if m := tempsPartielPctRegex.FindStringSubmatch(text); len(m) >= 2 {
		if pct, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64); err == nil && pct > 0 {
			return snapQuotiteStatutaire(pct)
		}
	}
	return 0
}

// detectInmEnteteFromText extrait l'indice majoré imprimé en en-tête ENSAP sous la colonne
// INDICE OU NB. D' HEURES, en n'acceptant que les entiers purs entre 300 et 1500.
func detectInmEnteteFromText(text string) int {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	limit := len(lines)
	if limit > 35 {
		limit = 35
	}
	for i := 0; i < limit; i++ {
		upper := strings.ToUpper(lines[i])
		idx := strings.Index(upper, "INDICE")
		if idx < 0 {
			continue
		}
		colStart := utf8.RuneCountInString(upper[:idx])
		tauxStart := -1
		if idxTaux := strings.Index(upper[idx:], "TAUX"); idxTaux > 0 {
			tauxStart = utf8.RuneCountInString(upper[:idx+idxTaux])
		}
		scanEnd := i + 9
		if scanEnd > len(lines) {
			scanEnd = len(lines)
		}
		for j := i + 1; j < scanEnd; j++ {
			candUpper := strings.ToUpper(lines[j])
			if strings.Contains(candUpper, "À PAYER") || strings.Contains(candUpper, "A PAYER") ||
				strings.Contains(candUpper, "À DÉDUIRE") || strings.Contains(candUpper, "A DEDUIRE") {
				break
			}
			runes := []rune(lines[j])
			start := colStart - 4
			if start < 0 {
				start = 0
			}
			if start >= len(runes) {
				continue
			}
			end := colStart + 16
			if tauxStart > colStart && tauxStart < end {
				end = tauxStart
			}
			if end > len(runes) {
				end = len(runes)
			}
			if end <= start {
				continue
			}
			for _, tok := range strings.Fields(string(runes[start:end])) {
				if !inmEnteteTokenRegex.MatchString(tok) {
					continue
				}
				if val, err := strconv.Atoi(tok); err == nil && val >= 300 && val <= 1500 {
					return val
				}
			}
		}
		break
	}
	return 0
}

func appendNoteAlerte(existing, addition string) string {
	if addition == "" {
		return existing
	}
	if existing == "" {
		return addition
	}
	if strings.Contains(existing, addition) {
		return existing
	}
	return existing + " ; " + addition
}

func parseFrenchAmount(raw string) (float64, error) {
	s := strings.TrimSpace(raw)
	neg := strings.HasPrefix(s, "-") || strings.HasSuffix(s, "-")
	clean := strings.ReplaceAll(s, "-", "")
	clean = strings.ReplaceAll(clean, " ", "")
	clean = strings.ReplaceAll(clean, "\u00A0", "")
	clean = strings.ReplaceAll(clean, "\u202F", "")
	clean = strings.ReplaceAll(clean, ",", ".")
	val, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0, err
	}
	if neg {
		val = -val
	}
	return val, nil
}

func resolveCachePath() string {
	candidates := []string{"cache_extractions.json", "vGO/cache_extractions.json", "../cache_extractions.json"}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	if _, err := os.Stat("vGO"); err == nil && !strings.HasSuffix(filepath.Clean(mustGetWd()), "vGO") {
		return filepath.Join("vGO", "cache_extractions.json")
	}
	return "cache_extractions.json"
}

func loadCache(cachePath string) *AppCache {
	cache := &AppCache{
		CacheVersion: CacheVersionCurrent,
		Files:        make(map[string]PDFCacheEntry),
		InseeIPC:     make(map[string]float64),
	}
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return cache
	}

	var loaded AppCache
	if err := json.Unmarshal(data, &loaded); err != nil {
		return cache
	}
	if loaded.InseeIPC != nil {
		cache.InseeIPC = loaded.InseeIPC
	}

	hasLegacyText := bytes.Contains(data, []byte(`"text"`))
	if loaded.CacheVersion < CacheVersionCurrent || hasLegacyText {
		log.Printf("Cache v1 ou contenant du texte brut détecté (%s) : purge RGPD et migration vers le format v2 sans données personnelles.", filepath.Base(cachePath))
		saveCache(cache, cachePath)
		return cache
	}

	if loaded.Files != nil {
		cache.Files = loaded.Files
	}
	cache.CacheVersion = CacheVersionCurrent
	return cache
}

func saveCache(cache *AppCache, cachePath string) {
	if cache == nil {
		return
	}
	cache.CacheVersion = CacheVersionCurrent
	data, err := json.MarshalIndent(cache, "", "  ")
	if err == nil {
		_ = os.WriteFile(cachePath, data, 0600)
	}
}

func fileSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func getParsedBulletin(filePath string, pdftotextPath string, cache *AppCache) (*ParsedBulletin, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, err
	}
	hash, err := fileSHA256(filePath)
	if err != nil {
		return nil, err
	}
	base := filepath.Base(filePath)
	if cache != nil && cache.Files != nil {
		if entry, ok := cache.Files[base]; ok {
			if entry.SHA256 == hash && entry.Size == info.Size() && entry.ModTime.Equal(info.ModTime()) && entry.ParserVersion == ParserVersionCurrent && entry.Parsed != nil {
				return entry.Parsed, nil
			}
		}
	}

	if pdftotextPath == "" {
		return nil, fmt.Errorf("pdftotext non disponible et fichier %s absent du cache", base)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, pdftotextPath, "-layout", "--", filePath, "-")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("erreur extraction pdftotext: %w", err)
	}
	parsed := extractParsedBulletinFromText(string(out))

	if cache != nil {
		if cache.Files == nil {
			cache.Files = make(map[string]PDFCacheEntry)
		}
		cache.Files[base] = PDFCacheEntry{
			SHA256:        hash,
			Size:          info.Size(),
			ModTime:       info.ModTime(),
			ParserVersion: ParserVersionCurrent,
			Parsed:        parsed,
		}
	}
	return parsed, nil
}

type columnBounds struct {
	calibrated     bool
	payerEnd       int
	deduireEnd     int
	patronalEnd    int
}

func detectColumnBounds(lines []string) (columnBounds, float64, float64, float64) {
	var headerBounds columnBounds
	var totauxBounds columnBounds
	var totBrut, totRet, totPat float64

	for _, line := range lines {
		upper := strings.ToUpper(line)
		if !headerBounds.calibrated && strings.Contains(upper, "PAYER") && (strings.Contains(upper, "DÉDUIRE") || strings.Contains(upper, "DEDUIRE")) {
			idxPayer := strings.Index(upper, "PAYER")
			idxDeduire := strings.Index(upper, "DÉDUIRE")
			if idxDeduire < 0 {
				idxDeduire = strings.Index(upper, "DEDUIRE")
			}
			if idxPayer >= 0 && idxDeduire > idxPayer {
				headerBounds.payerEnd = utf8.RuneCountInString(upper[:idxPayer+len("PAYER")])
				dedLen := len("DÉDUIRE")
				if !strings.Contains(upper, "DÉDUIRE") {
					dedLen = len("DEDUIRE")
				}
				headerBounds.deduireEnd = utf8.RuneCountInString(upper[:idxDeduire+dedLen])
				if idxInfo := strings.Index(upper, "INFORMATION"); idxInfo > idxDeduire {
					headerBounds.patronalEnd = utf8.RuneCountInString(upper[:idxInfo+len("INFORMATION")])
				} else if idxPat := strings.Index(upper, "PATRONALE"); idxPat > idxDeduire {
					headerBounds.patronalEnd = utf8.RuneCountInString(upper[:idxPat+len("PATRONALE")])
				} else {
					headerBounds.patronalEnd = headerBounds.deduireEnd + 26
				}
				headerBounds.calibrated = true
			}
		}

		if idxTot := strings.Index(upper, "TOTAUX DU MOIS"); idxTot >= 0 {
			afterByte := idxTot + len("TOTAUX DU MOIS")
			sub := line[afterByte:]
			locs := numRegex.FindAllStringIndex(sub, -1)
			if len(locs) >= 1 {
				if v, err := parseFrenchAmount(sub[locs[0][0]:locs[0][1]]); err == nil {
					totBrut = v
				}
				totauxBounds.payerEnd = utf8.RuneCountInString(line[:afterByte+locs[0][1]])
			}
			if len(locs) >= 2 {
				if v, err := parseFrenchAmount(sub[locs[1][0]:locs[1][1]]); err == nil {
					totRet = v
				}
				totauxBounds.deduireEnd = utf8.RuneCountInString(line[:afterByte+locs[1][1]])
				totauxBounds.calibrated = true
			}
			if len(locs) >= 3 {
				if v, err := parseFrenchAmount(sub[locs[2][0]:locs[2][1]]); err == nil {
					totPat = v
				}
				totauxBounds.patronalEnd = utf8.RuneCountInString(line[:afterByte+locs[2][1]])
			} else if totauxBounds.calibrated {
				totauxBounds.patronalEnd = totauxBounds.deduireEnd + 26
			}
		}
	}

	if totauxBounds.calibrated {
		return totauxBounds, totBrut, totRet, totPat
	}
	return headerBounds, totBrut, totRet, totPat
}

func classifyColumn(code string, amountEndRune int, euroRune int, bounds columnBounds) string {
	if bounds.calibrated && amountEndRune > 0 {
		dPayer := math.Abs(float64(amountEndRune - bounds.payerEnd))
		dDeduire := math.Abs(float64(amountEndRune - bounds.deduireEnd))
		patTarget := bounds.patronalEnd
		if patTarget <= bounds.deduireEnd {
			patTarget = bounds.deduireEnd + 26
		}
		dPatronal := math.Abs(float64(amountEndRune - patTarget))
		if dPayer <= dDeduire && dPayer <= dPatronal {
			return "payer"
		}
		if dDeduire <= dPatronal {
			return "deduire"
		}
		return "patronale"
	}

	if euroRune >= 0 && amountEndRune > euroRune {
		rel := amountEndRune - euroRune
		if rel >= 55 {
			return "patronale"
		}
		if rel >= 30 {
			return "deduire"
		}
	}

	// Repli sur codes intrinsèquement retenues / patronaux si la ligne synthétique n'a pas d'alignement colonnes
	switch code {
	case "720376", "720377", "720378", "720379", "558000", "401110", "401210", "401310", "401510", "402110", "501010", "501020":
		return "deduire"
	case "720380":
		return "patronale"
	}
	return "payer"
}

func extractParsedBulletinFromText(text string) *ParsedBulletin {
	if len(strings.TrimSpace(text)) < 50 {
		return &ParsedBulletin{TexteIllisible: true}
	}

	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	bounds, totBrut, totRet, totPat := detectColumnBounds(lines)

	parsed := &ParsedBulletin{
		TotalBrutBulletin:     round(totBrut),
		TotalRetenuesBulletin: round(totRet),
		TotalPatronalBulletin: round(totPat),
		QuotiteDetectee:       detectQuotiteFromText(text),
		InmEntete:             detectInmEnteteFromText(text),
	}

	for _, line := range lines {
		upper := strings.ToUpper(line)

		if loc := netAPayerLineRegex.FindStringIndex(line); loc != nil && !strings.Contains(upper, "AVANT IMP") {
			sub := line[loc[1]:]
			if m := numRegex.FindString(sub); m != "" {
				if val, err := parseFrenchAmount(m); err == nil {
					v := round(val)
					parsed.NetPaye = &v
				}
			}
		}

		if m := rubricEuroRegex.FindStringSubmatch(line); len(m) == 4 {
			code := m[1]
			libelle := strings.TrimSpace(m[2])
			rest := m[3]
			if numLoc := numRegex.FindStringIndex(rest); numLoc != nil {
				if val, err := parseFrenchAmount(rest[numLoc[0]:numLoc[1]]); err == nil {
					euroByte := strings.Index(line, "€")
					euroRune := utf8.RuneCountInString(line[:euroByte])
					restOffset := len(line) - len(rest)
					amountEndRune := utf8.RuneCountInString(line[:restOffset+numLoc[1]])
					col := classifyColumn(code, amountEndRune, euroRune, bounds)
					valR := round(val)
					parsed.Rubriques = append(parsed.Rubriques, ParsedRubrique{
						Code:    code,
						Libelle: libelle,
						Colonne: col,
						Montant: valR,
					})
					switch code {
					case "011100":
						v := valR
						parsed.NetAvantImpot = &v
					case "011300":
						v := valR
						parsed.NetSocial = &v
					case "558000":
						v := valR
						parsed.ImpotSource = &v
					}
				}
			}
			continue
		}

		if idx := rubricFallbackRegex.FindStringSubmatchIndex(line); len(idx) == 8 {
			code := line[idx[2]:idx[3]]
			libelle := strings.TrimSpace(line[idx[4]:idx[5]])
			rawAmt := line[idx[6]:idx[7]]
			if val, err := parseFrenchAmount(rawAmt); err == nil {
				amountEndRune := utf8.RuneCountInString(line[:idx[7]])
				col := classifyColumn(code, amountEndRune, -1, bounds)
				valR := round(val)
				parsed.Rubriques = append(parsed.Rubriques, ParsedRubrique{
					Code:    code,
					Libelle: libelle,
					Colonne: col,
					Montant: valR,
				})
				switch code {
				case "011100":
					v := valR
					parsed.NetAvantImpot = &v
				case "011300":
					v := valR
					parsed.NetSocial = &v
				case "558000":
					v := valR
					parsed.ImpotSource = &v
				}
			}
			continue
		}

		// Ligne récapitulative ENSAP sans code à 6 chiffres : * RAPPELS : VOIR DÉCOMPTE  RAPPEL SUR REMUN. PRINC.  €  <montant>  €  €
		if idxRappel := strings.Index(upper, "RAPPEL SUR REMUN"); idxRappel >= 0 {
			sub := line[idxRappel:]
			if posEuro1 := strings.Index(sub, "€"); posEuro1 >= 0 {
				afterEuro1 := sub[posEuro1+len("€"):]
				if posEuro2 := strings.Index(afterEuro1, "€"); posEuro2 >= 0 {
					afterEuro1 = afterEuro1[:posEuro2]
				}
				if m := numRegex.FindString(afterEuro1); m != "" {
					if val, err := parseFrenchAmount(m); err == nil {
						parsed.Rubriques = append(parsed.Rubriques, ParsedRubrique{
							Code:    "RAPPEL_REMUN_PRINC",
							Libelle: "RAPPEL SUR REMUN. PRINC.",
							Colonne: "payer",
							Montant: round(val),
						})
					}
				}
			}
		}
	}

	return parsed
}

func cleanMonthName(raw string) string {
	s := pdfExtInsensitiveRe.ReplaceAllString(strings.TrimSpace(raw), "")
	for {
		next := dupParenSuffixRegex.ReplaceAllString(s, "")
		next = dupDashSuffixRegex.ReplaceAllString(next, "")
		next = strings.TrimSpace(next)
		if next == s {
			break
		}
		s = next
	}
	return strings.ToUpper(s)
}

func sumRubriquesByCode(rubriques []ParsedRubrique, code string) (float64, bool) {
	var total float64
	found := false
	for _, r := range rubriques {
		if r.Code == code {
			total += r.Montant
			found = true
		}
	}
	return total, found
}

func parsePDF(filePath string, config AppConfig, cache *AppCache, pdftotextPath string) *DashboardData {
	parsed, err := getParsedBulletin(filePath, pdftotextPath, cache)
	if err != nil {
		log.Printf("Erreur d'extraction sur %s: %v", filepath.Base(filePath), err)
		return nil
	}
	return buildDashboardDataFromParsed(parsed, filePath, config)
}

func parsePDFText(text string, filePath string, config AppConfig) *DashboardData {
	parsed := extractParsedBulletinFromText(text)
	return buildDashboardDataFromParsed(parsed, filePath, config)
}

func buildDashboardDataFromParsed(parsed *ParsedBulletin, filePath string, config AppConfig) *DashboardData {
	if parsed == nil {
		return nil
	}
	basename := filepath.Base(filePath)
	parts := strings.Split(basename, "_")
	if len(parts) < 4 {
		log.Printf("Format de fichier non reconnu: %s", basename)
		return nil
	}
	year := parts[0]
	monthNum := parts[1]
	dateKey := fmt.Sprintf("%s-%s", year, monthNum)

	monthName := cleanMonthName(parts[3])
	monthYear := fmt.Sprintf("%s %s", monthName, year)

	if parsed.TexteIllisible {
		log.Printf("Alerte: PDF scanné ou illisible (%s)", basename)
		return &DashboardData{
			Date:             dateKey,
			MonthYear:        monthYear,
			QuotiteAppliquee: ResolveQuotiteMois(0, config),
			NoteAlerte:       "PDF scanné ou illisible (aucun texte exploitable détecté)",
		}
	}

	codesCfg := GetCodesENSAP()
	cat := codesCfg.Categories

	var tBrut float64
	traitementCodes := cat["traitement_brut"]
	if len(traitementCodes) == 0 {
		traitementCodes = []string{"101000", "211000", "211100", "200000"}
	}
	for _, code := range traitementCodes {
		if sum, ok := sumRubriquesByCode(parsed.Rubriques, code); ok {
			tBrut = sum
			break
		}
	}

	netAvant := parsed.NetAvantImpot
	netSocial := parsed.NetSocial
	impot := parsed.ImpotSource
	impotVal := parseFloatSafe(impot)

	netPaye := parsed.NetPaye
	if netPaye == nil {
		if netAvant != nil {
			np := *netAvant - impotVal
			netPaye = &np
		} else {
			np := 0.0
			netPaye = &np
		}
	}

	sft, _ := sumRubriquesByCode(parsed.Rubriques, "104000")
	acompte, _ := sumRubriquesByCode(parsed.Rubriques, "800011")

	netPayeAjuste := *netPaye
	if config.AjusterAcompte {
		netPayeAjuste = *netPaye + acompte
	}

	netSocialVal := parseFloatSafe(netSocial)
	netAvantVal := parseFloatSafe(netAvant)

	var totalPrimesSoumisesBrut float64
	var totalPonctuelSoumisBrut float64
	var fraisExoneresBrut float64
	var isrFixe float64
	var isrSujetion float64
	var isrResults float64
	var primeRisque float64
	var indCompCsg float64
	var participationPscOptions float64
	var mutuelleSalariale float64
	var mutuelleEmployeur float64

	seenCodes := make(map[string]bool)
	for _, c := range traitementCodes {
		seenCodes[c] = true
	}
	for _, c := range []string{"104000", "800011", "011100", "011300", "558000"} {
		seenCodes[c] = true
	}
	for _, k := range []string{"sft", "acompte", "net_avant_impot", "net_social", "impot_source"} {
		for _, c := range cat[k] {
			seenCodes[c] = true
		}
	}

	// Rubriques CSG / PSC 2026 / Mutuelle obligatoire ALAN : extraites séparément sans double comptage
	indCsgCodes := cat["ind_comp_csg"]
	if len(indCsgCodes) == 0 {
		indCsgCodes = []string{"202209"}
	}
	for _, c := range indCsgCodes {
		if val, ok := sumRubriquesByCode(parsed.Rubriques, c); ok {
			indCompCsg += val
		}
		seenCodes[c] = true
	}

	pscOptCodes := cat["participation_psc_options"]
	if len(pscOptCodes) == 0 {
		pscOptCodes = []string{"202483"}
	}
	for _, c := range pscOptCodes {
		if val, ok := sumRubriquesByCode(parsed.Rubriques, c); ok {
			participationPscOptions += val
		}
		seenCodes[c] = true
	}

	mutSalCodes := cat["mutuelle_salariale"]
	if len(mutSalCodes) == 0 {
		mutSalCodes = []string{"720376", "720377", "720378", "720379"}
	}
	for _, codeMut := range mutSalCodes {
		if val, ok := sumRubriquesByCode(parsed.Rubriques, codeMut); ok {
			mutuelleSalariale += val
		}
		seenCodes[codeMut] = true
	}
	mutuelleSalariale = round(mutuelleSalariale)

	mutEmpCodes := cat["mutuelle_employeur"]
	if len(mutEmpCodes) == 0 {
		mutEmpCodes = []string{"720380"}
	}
	for _, c := range mutEmpCodes {
		if val, ok := sumRubriquesByCode(parsed.Rubriques, c); ok {
			mutuelleEmployeur += val
		}
		seenCodes[c] = true
	}
	mutuelleEmployeur = round(mutuelleEmployeur)

	// 1. Remboursements de frais exonérés de cotisations sociales (brut = net)
	fraisCodes := cat["frais_exoneres"]
	if len(fraisCodes) == 0 {
		fraisCodes = []string{"200042"}
	}
	for _, c := range fraisCodes {
		if val, ok := sumRubriquesByCode(parsed.Rubriques, c); ok {
			fraisExoneresBrut += val
		}
		seenCodes[c] = true
	}

	// 2. Primes statutaires identifiées explicitement
	isrFixeCodes := cat["isr_fixe"]
	if len(isrFixeCodes) == 0 {
		isrFixeCodes = []string{"202468"}
	}
	for _, c := range isrFixeCodes {
		if val, ok := sumRubriquesByCode(parsed.Rubriques, c); ok {
			isrFixe += val
			totalPrimesSoumisesBrut += val
		}
		seenCodes[c] = true
	}

	isrResCodes := cat["isr_resultats"]
	if len(isrResCodes) == 0 {
		isrResCodes = []string{"202470"}
	}
	for _, c := range isrResCodes {
		if val, ok := sumRubriquesByCode(parsed.Rubriques, c); ok {
			isrResults += val
			totalPrimesSoumisesBrut += val
		}
		seenCodes[c] = true
	}

	// 3. Éléments ponctuels soumis à cotisations sociales (hors rémunération statutaire récurrente)
	ponctuelCodes := cat["ponctuels_soumis"]
	if len(ponctuelCodes) == 0 {
		ponctuelCodes = []string{"201670", "201872"}
	}
	for _, codePonctuel := range ponctuelCodes {
		if val, ok := sumRubriquesByCode(parsed.Rubriques, codePonctuel); ok {
			totalPrimesSoumisesBrut += val
			totalPonctuelSoumisBrut += val
		}
		seenCodes[codePonctuel] = true
	}
	if val, ok := sumRubriquesByCode(parsed.Rubriques, "RAPPEL_REMUN_PRINC"); ok {
		totalPrimesSoumisesBrut += val
		totalPonctuelSoumisBrut += val
	}
	seenCodes["RAPPEL_REMUN_PRINC"] = true

	// 4. Autres primes déclarées dans config.txt (sans double comptage)
	for _, prime := range config.Primes {
		if prime.Code == "800011" || seenCodes[prime.Code] {
			continue
		}
		seenCodes[prime.Code] = true
		if valFloat, ok := sumRubriquesByCode(parsed.Rubriques, prime.Code); ok {
			if prime.NetRate >= 0.999 {
				fraisExoneresBrut += valFloat
			} else {
				totalPrimesSoumisesBrut += valFloat
				nameLower := strings.ToLower(prime.Name)
				if strings.Contains(nameLower, "sujetion") || strings.Contains(nameLower, "sujétion") {
					isrSujetion += valFloat
				} else if strings.Contains(nameLower, "risque") {
					primeRisque += valFloat
				}
				if prime.Exceptional {
					totalPonctuelSoumisBrut += valFloat
				}
			}
		}
	}

	// 5. Réconciliation : toute rubrique non répertoriée en colonne "À payer" est recensée
	// dans RubriquesInconnues et ajoutée aux primes afin que BrutTotal concorde avec TotalBrutBulletin.
	var rubriquesInconnues []RubriqueInconnue
	for _, r := range parsed.Rubriques {
		if seenCodes[r.Code] || r.Colonne != "payer" || r.Montant == 0 {
			continue
		}
		rubriquesInconnues = append(rubriquesInconnues, RubriqueInconnue{
			Code:    r.Code,
			Libelle: r.Libelle,
			Montant: round(r.Montant),
		})
		totalPrimesSoumisesBrut += r.Montant
	}

	annee := extractYear(dateKey)
	bareme := GetBaremeSocial(annee)

	quotiteDetectee := parsed.QuotiteDetectee
	quotiteMois := ResolveQuotiteMois(quotiteDetectee, config)

	brutTotal := round(tBrut + sft + totalPrimesSoumisesBrut + indCompCsg + participationPscOptions + fraisExoneresBrut)

	var impactNetPscAlan float64
	if mutuelleSalariale != 0 || mutuelleEmployeur != 0 || participationPscOptions != 0 {
		tauxCSGCRDS := bareme.TauxCSGDeductible + bareme.TauxCSGNonDeductible + bareme.TauxCRDS
		impactNetPscAlan = round(mutuelleSalariale + (mutuelleEmployeur+participationPscOptions)*tauxCSGCRDS - participationPscOptions)
	}

	var smic float64
	if dateKey < "2024-11" {
		smic = round(1766.92 * 0.78)
	} else if dateKey < "2026-01" {
		smic = 1426.30
	} else {
		smic = 1443.11
	}

	var ipc *float64
	if val, ok := ipcData[dateKey]; ok {
		v := val
		ipc = &v
	}

	sftNet := 0.0
	if config.ExclureSft {
		sftNet = sft * (1.0 - (bareme.TauxCSGDeductible+bareme.TauxCSGNonDeductible+bareme.TauxCRDS)*bareme.AbattementFraisPro)
	}

	origNetPaye := netPayeAjuste
	origNetSocial := netSocialVal
	origNetAvant := netAvantVal

	var noteCorrection string
	if corr, ok := config.Corrections[dateKey]; ok {
		if corr.NetPaye != nil {
			netPayeAjuste = *corr.NetPaye
		}
		if corr.NetSocial != nil {
			netSocialVal = *corr.NetSocial
		}
		if corr.NetAvantImpot != nil {
			netAvantVal = *corr.NetAvantImpot
		}
		noteCorrection = corr.Comment
	}

	pointIndice := getPointIndice(dateKey)
	assiettePrimesSoumises := totalPrimesSoumisesBrut + indCompCsg
	resQSE := CalculerNetQSEParAnneeEtQuotite(annee, tBrut, assiettePrimesSoumises, sft, quotiteMois)
	resQSEHorsPonctuels := CalculerNetQSEParAnneeEtQuotite(annee, tBrut, assiettePrimesSoumises-totalPonctuelSoumisBrut, sft, quotiteMois)
	resQSEFixe := CalculerNetQSEParAnneeEtQuotite(annee, tBrut, assiettePrimesSoumises-totalPonctuelSoumisBrut-isrResults, sft, quotiteMois)

	ponctuelSoumisNet := 0.0
	if totalPonctuelSoumisBrut > 0 {
		ponctuelSoumisNet = round(resQSE.NetAPayer - resQSEHorsPonctuels.NetAPayer)
	}
	isrResultatsNet := 0.0
	if isrResults > 0 {
		isrResultatsNet = round(resQSEHorsPonctuels.NetAPayer - resQSEFixe.NetAPayer)
	}

	var tibTE, primesTE, primesTEFixe, baseIfseTE, complTE, ciaTE float64
	var echelonTitulaire int
	var grilleNonVerifiee bool
	var noteAlerte string
	if tBrut > 0 || strings.EqualFold(config.ModeComparaison, "ECHELON") {
		tauxRem := TauxRemunerationQuotite(quotiteMois)
		inmQSE := 0
		if parsed.InmEntete >= 300 && parsed.InmEntete <= 1500 {
			inmQSE = parsed.InmEntete
		} else if tBrut > 0 && pointIndice > 0 && tauxRem > 0 {
			inmQSE = int(math.Round(tBrut / (pointIndice * tauxRem)))
		}
		cfgMois := config
		cfgMois.Quotite = quotiteMois
		profil, err := ResoudreProfilTitulaire(cfgMois, inmQSE, pointIndice)
		if err == nil {
			tibTE = profil.Tib
			baseIfseTE = profil.IfseBase
			complTE = profil.Complement
			ciaTE = profil.CiaMensuel
			echelonTitulaire = profil.Echelon
			grilleNonVerifiee = profil.GrilleNonVerifiee
		} else {
			tibTE = tBrut
			logAudit(fmt.Sprintf("Erreur résolution profil titulaire (%s/%s, INM %d): %v", config.CorpsCible, config.GradeCible, inmQSE, err))
			noteAlerte = appendNoteAlerte(noteAlerte, fmt.Sprintf("Alerte: profil %s/%s (INM %d) non résolu", config.CorpsCible, config.GradeCible, inmQSE))
		}
		primesTEFixe = baseIfseTE + complTE
		primesTE = primesTEFixe + ciaTE
	}

	sftTE := 0.0
	if !config.ExclureSft {
		sftTE = sft
	}

	resTE := CalculerNetTEParAnnee(annee, tibTE, primesTE, sftTE, 0.0)
	resTEFixe := CalculerNetTEParAnnee(annee, tibTE, primesTEFixe, sftTE, 0.0)

	// Net récurrent symétrique : exclut uniquement les remboursements de frais exonérés (1:1)
	// et les éléments ponctuels soumis à cotisations (net exact du millésime), tout en conservant
	// l'ISR part résultats face au CIA titulaire.
	mutuelleAdj := 0.0
	if config.NeutraliserMutuelle {
		mutuelleAdj = impactNetPscAlan
	}
	netRecurrentSym := round(netAvantVal + mutuelleAdj - sftNet - fraisExoneresBrut - ponctuelSoumisNet)
	if netRecurrentSym <= 0 && netPayeAjuste > 0 {
		netRecurrentSym = round(netPayeAjuste + mutuelleAdj - sftNet)
	}
	netFixeMensuel := round(netRecurrentSym - isrResultatsNet)
	if netFixeMensuel < 0 {
		netFixeMensuel = 0
	}

	if tBrut == 0 {
		if netPayeAjuste <= 0 && netAvantVal <= 0 {
			noteAlerte = appendNoteAlerte(noteAlerte, "Bulletin atypique (traitement indiciaire brut absent, net perçu nul)")
		} else {
			noteAlerte = appendNoteAlerte(noteAlerte, "Bulletin accessoire (indemnités ou rappels sans traitement indiciaire)")
		}
	}

	data := &DashboardData{
		Date:                    dateKey,
		MonthYear:               monthYear,
		TraitementBrut:          tBrut,
		IsrFixe:                 isrFixe,
		IsrSujetion:             isrSujetion,
		IsrResultats:            isrResults,
		IsrResultatsNet:         isrResultatsNet,
		PrimeRisque:             primeRisque,
		Sft:                     sft,
		Primes:                  round(totalPrimesSoumisesBrut - isrFixe - isrResults + fraisExoneresBrut),
		FraisExoneres:           round(fraisExoneresBrut),
		IndCompCsg:              round(indCompCsg),
		ParticipationPscOptions: round(participationPscOptions),
		MutuelleSalariale:       round(mutuelleSalariale),
		MutuelleEmployeur:       round(mutuelleEmployeur),
		ImpactNetPscAlan:        round(impactNetPscAlan),
		QuotiteDetectee:         quotiteDetectee,
		QuotiteAppliquee:        quotiteMois,
		InmEntete:               parsed.InmEntete,
		TotalBrutBulletin:       round(parsed.TotalBrutBulletin),
		TotalRetenuesBulletin:   round(parsed.TotalRetenuesBulletin),
		RubriquesInconnues:      rubriquesInconnues,
		PrimesPonctuelles:       round(totalPonctuelSoumisBrut),
		PrimesPonctuellesNet:    round(ponctuelSoumisNet),
		BrutTotal:               brutTotal,
		NetAvantImpot:           netAvantVal,
		NetSocial:               netSocialVal,
		ImpotSource:             impotVal,
		NetPaye:                 netPayeAjuste,
		Ipc:                     ipc,
		PointIndice:             pointIndice,
		SmicNet:                 smic,
		NetRecurrent:            netRecurrentSym,
		NetRecurrentSymetrique:  netRecurrentSym,
		NetFixeMensuel:          netFixeMensuel,
		NoteCorrection:          noteCorrection,
		NoteAlerte:              noteAlerte,
		GrilleNonVerifiee:       grilleNonVerifiee,
		CorpsCible:              config.CorpsCible,
		GradeCible:              config.GradeCible,
		EchelonTitulaire:        echelonTitulaire,
		SimulatedNetQSE:         round(resQSE.NetAPayer + fraisExoneresBrut),
		SimulatedNetTE:          round(resTE.NetAPayer),
		SimulatedNetTEFixe:      round(resTEFixe.NetAPayer),
		SimulatedBrutBaseTE:     round(tibTE),
		SimulatedIndemnitaireTE: round(primesTE),
		SimulatedIfseTE:         round(baseIfseTE),
		SimulatedComplTE:        round(complTE),
		SimulatedCiaTE:          round(ciaTE),
		OrigCaptured:            true,
		OrigNetPaye:             origNetPaye,
		OrigNetSocial:           origNetSocial,
		OrigNetAvantImpot:       origNetAvant,
		OrigPrimesSoumises:      totalPrimesSoumisesBrut,
	}

	return data
}

func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		_ = in.Close()
		return err
	}

	if _, err = io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = in.Close()
		_ = os.Remove(dst)
		return err
	}
	if err = out.Sync(); err != nil {
		_ = out.Close()
		_ = in.Close()
		_ = os.Remove(dst)
		return err
	}
	if err = out.Close(); err != nil {
		_ = in.Close()
		_ = os.Remove(dst)
		return err
	}
	_ = in.Close()
	return os.Remove(src)
}

func normalizePDFName(name string) string {
	if stdFilenameRegex.MatchString(name) {
		return pdfExtInsensitiveRe.ReplaceAllString(name, ".pdf")
	}

	monthNames := map[string]string{
		"01": "janvier", "02": "fevrier", "03": "mars", "04": "avril",
		"05": "mai", "06": "juin", "07": "juillet", "08": "aout",
		"09": "septembre", "10": "octobre", "11": "novembre", "12": "decembre",
	}

	if matches := ensapFilenameRegex.FindStringSubmatch(name); len(matches) == 3 {
		year := matches[1]
		month := matches[2]
		mName, ok := monthNames[month]
		if !ok {
			mName = "inconnu"
		}
		return fmt.Sprintf("%s_%s_BP_%s.pdf", year, month, mName)
	}
	return ""
}

func importPDFs(pdfDir string, config AppConfig) int {
	importedCount := 0

	// 1. Drag & drop / arguments de ligne de commande
	for _, arg := range os.Args[1:] {
		if strings.HasSuffix(strings.ToLower(arg), ".pdf") {
			basename := filepath.Base(arg)
			destName := normalizePDFName(basename)
			if destName == "" {
				destName = basename
			}
			destPath := filepath.Join(pdfDir, destName)
			if _, err := os.Stat(destPath); err == nil {
				continue
			}
			if err := moveFile(arg, destPath); err != nil {
				log.Printf("Erreur déplacement fichier drag&drop %s : %v", basename, err)
			} else {
				log.Printf("Fichier importé (drag&drop) : %s -> %s", basename, destName)
				importedCount++
			}
		}
	}

	// 2. Scan multiplateforme des dossiers de téléchargement
	candidateDirs := getCandidateDownloadDirs(config)
	for _, dir := range candidateDirs {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, f := range files {
			if !f.IsDir() {
				name := f.Name()
				destName := normalizePDFName(name)
				if destName != "" {
					destPath := filepath.Join(pdfDir, destName)
					if _, err := os.Stat(destPath); err == nil {
						continue
					}
					srcPath := filepath.Join(dir, name)
					if err := moveFile(srcPath, destPath); err != nil {
						log.Printf("Erreur déplacement fichier %s : %v", name, err)
					} else {
						log.Printf("Fichier importé depuis %s : %s -> %s", filepath.Base(dir), name, destName)
						importedCount++
					}
				}
			}
		}
	}
	return importedCount
}
