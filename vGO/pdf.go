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
	"context"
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
)

var numRegex = regexp.MustCompile(`(?:-[ \x{00A0}\x{202F}]?)?\d+(?:[ \x{00A0}\x{202F}]\d{3})*[,\.]\d{2}-?`)
var tempsTravailRegex = regexp.MustCompile(`(?i)TEMPS\s+DE\s+TRAVAIL\s+(\d+(?:[.,]\d+)?)\s*H`)
var tempsPartielPctRegex = regexp.MustCompile(`(?i)TEMPS\s+PARTIEL[^\n\r]{0,25}?(\d{2}(?:[.,]\d+)?)\s*%`)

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
		Files:    make(map[string]PDFCacheEntry),
		InseeIPC: make(map[string]float64),
	}
	if data, err := os.ReadFile(cachePath); err == nil {
		_ = json.Unmarshal(data, cache)
	}
	return cache
}

func saveCache(cache *AppCache, cachePath string) {
	if cache == nil {
		return
	}
	data, err := json.MarshalIndent(cache, "", "  ")
	if err == nil {
		_ = os.WriteFile(cachePath, data, 0600)
	}
}

func getPDFText(filePath string, pdftotextPath string, cache *AppCache) (string, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return "", err
	}
	base := filepath.Base(filePath)
	if cache != nil && cache.Files != nil {
		if entry, ok := cache.Files[base]; ok {
			if entry.Size == info.Size() && entry.ModTime.Equal(info.ModTime()) && len(entry.Text) > 0 {
				return entry.Text, nil
			}
		}
	}

	if pdftotextPath == "" {
		return "", fmt.Errorf("pdftotext non disponible et fichier %s absent du cache", base)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, pdftotextPath, "-layout", "--", filePath, "-")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("erreur extraction pdftotext: %w", err)
	}
	text := string(out)

	if cache != nil {
		if cache.Files == nil {
			cache.Files = make(map[string]PDFCacheEntry)
		}
		cache.Files[base] = PDFCacheEntry{
			Size:    info.Size(),
			ModTime: info.ModTime(),
			Text:    text,
		}
	}
	return text, nil
}

func getValueForCode(text string, code string, nextCode string, window int) *float64 {
	pos := strings.Index(text, code)
	if pos == -1 {
		return nil
	}

	start := pos + len(code)
	end := start + window
	if end > len(text) {
		end = len(text)
	}
	sub := text[start:end]

	if nextCode != "" {
		nextPos := strings.Index(sub, nextCode)
		if nextPos != -1 {
			sub = sub[:nextPos]
		}
	}

	matches := numRegex.FindAllString(sub, -1)
	if len(matches) == 0 {
		return nil
	}

	val, err := parseFrenchAmount(matches[0])
	if err != nil {
		return nil
	}
	return &val
}

func getSumForCode(text string, code string, window int) *float64 {
	var total float64
	found := false
	offset := 0

	for {
		pos := strings.Index(text[offset:], code)
		if pos == -1 {
			break
		}
		absPos := offset + pos
		start := absPos + len(code)
		end := start + window
		if end > len(text) {
			end = len(text)
		}
		sub := text[start:end]

		matches := numRegex.FindAllString(sub, -1)
		if len(matches) > 0 {
			if val, err := parseFrenchAmount(matches[0]); err == nil {
				total += val
				found = true
			}
		}
		offset = absPos + len(code)
		if offset >= len(text) {
			break
		}
	}

	if !found {
		return nil
	}
	return &total
}

func parsePDF(filePath string, config AppConfig, cache *AppCache, pdftotextPath string) *DashboardData {
	text, err := getPDFText(filePath, pdftotextPath, cache)
	if err != nil {
		log.Printf("Erreur d'extraction sur %s: %v", filePath, err)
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

	monthName := strings.Split(parts[3], ".")[0]
	monthYear := fmt.Sprintf("%s %s", strings.ToUpper(monthName), year)

	traitementBrut := getSumForCode(text, "101000", 150)
	if traitementBrut == nil {
		traitementBrut = getSumForCode(text, "211000", 150)
	}
	if traitementBrut == nil {
		traitementBrut = getSumForCode(text, "211100", 150)
	}
	if traitementBrut == nil {
		traitementBrut = getSumForCode(text, "200000", 150)
	}
	var tBrut float64
	if traitementBrut != nil {
		tBrut = *traitementBrut
	}

	netAvant := getValueForCode(text, "011100", "011300", 300)
	netSocial := getValueForCode(text, "011300", "558000", 300)

	impot := getValueForCode(text, "558000", "", 300)
	impotVal := parseFloatSafe(impot)

	var netPaye *float64
	pos := strings.Index(strings.ToUpper(text), "NET À PAYER")
	if pos != -1 {
		runeIdx := len([]rune(text[:pos]))
		textRunes := []rune(text)
		endIdx := runeIdx + 150
		if endIdx > len(textRunes) {
			endIdx = len(textRunes)
		}
		subStr := string(textRunes[runeIdx:endIdx])
		match := numRegex.FindString(subStr)
		if match != "" {
			if val, err := parseFrenchAmount(match); err == nil {
				netPaye = &val
			}
		}
	}

	if netPaye == nil {
		if netAvant != nil {
			np := *netAvant - impotVal
			netPaye = &np
		} else {
			np := 0.0
			netPaye = &np
		}
	}

	sft := parseFloatSafe(getSumForCode(text, "104000", 150))
	acompte := parseFloatSafe(getSumForCode(text, "800011", 150))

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

	// Rubriques CSG / PSC 2026 / Mutuelle obligatoire ALAN : extraites séparément sans double comptage
	if val := getSumForCode(text, "202209", 150); val != nil {
		indCompCsg = *val
	}
	seenCodes["202209"] = true
	if val := getSumForCode(text, "202483", 150); val != nil {
		participationPscOptions = *val
	}
	seenCodes["202483"] = true
	for _, codeMut := range []string{"720376", "720377", "720378", "720379"} {
		if val := getSumForCode(text, codeMut, 220); val != nil {
			mutuelleSalariale += *val
		}
		seenCodes[codeMut] = true
	}
	mutuelleSalariale = round(mutuelleSalariale)
	if val := getSumForCode(text, "720380", 220); val != nil {
		mutuelleEmployeur = round(*val)
	}
	seenCodes["720380"] = true

	// 1. Remboursements de frais exonérés de cotisations sociales (brut = net)
	// Code 200042 : Forfait télétravail
	if val := getSumForCode(text, "200042", 150); val != nil {
		fraisExoneresBrut += *val
		seenCodes["200042"] = true
	}

	// 2. Primes statutaires identifiées explicitement
	if val := getSumForCode(text, "202468", 150); val != nil {
		isrFixe = *val
		totalPrimesSoumisesBrut += *val
		seenCodes["202468"] = true
	}
	if val := getSumForCode(text, "202470", 150); val != nil {
		isrResults = *val
		totalPrimesSoumisesBrut += *val
		seenCodes["202470"] = true
	}

	// 3. Éléments ponctuels soumis à cotisations sociales (hors rémunération statutaire récurrente)
	// Code 201670 : Vacation formation / recrutement ; Code 201872 : Indemnité d'astreinte
	for _, codePonctuel := range []string{"201670", "201872"} {
		if val := getSumForCode(text, codePonctuel, 150); val != nil {
			totalPrimesSoumisesBrut += *val
			totalPonctuelSoumisBrut += *val
			seenCodes[codePonctuel] = true
		}
	}

	// 4. Autres primes déclarées dans config.txt (sans double comptage)
	for _, prime := range config.Primes {
		if prime.Code == "800011" || seenCodes[prime.Code] {
			continue
		}
		if val := getSumForCode(text, prime.Code, 150); val != nil {
			valFloat := *val
			seenCodes[prime.Code] = true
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

	annee := extractYear(dateKey)
	bareme := GetBaremeSocial(annee)

	quotiteDetectee := detectQuotiteFromText(text)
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
		if tBrut > 0 && pointIndice > 0 && tauxRem > 0 {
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
			noteAlerte = fmt.Sprintf("Alerte: profil %s/%s (INM %d) non résolu", config.CorpsCible, config.GradeCible, inmQSE)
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

	if tBrut == 0 && noteAlerte == "" {
		if netPayeAjuste <= 0 && netAvantVal <= 0 {
			noteAlerte = "Bulletin atypique (traitement indiciaire brut absent, net perçu nul)"
		} else {
			noteAlerte = "Bulletin accessoire (indemnités ou rappels sans traitement indiciaire)"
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
	stdRegex := regexp.MustCompile(`^(\d{4})_(\d{2})_BP_([A-Za-z0-9àâäéèêëîïôöùûüç-]+)\.pdf$`)
	if stdRegex.MatchString(name) {
		return name
	}

	monthNames := map[string]string{
		"01": "janvier", "02": "fevrier", "03": "mars", "04": "avril",
		"05": "mai", "06": "juin", "07": "juillet", "08": "aout",
		"09": "septembre", "10": "octobre", "11": "novembre", "12": "decembre",
	}

	ensapRegex := regexp.MustCompile(`^BP[_-](\d{4})(\d{2})[_A-Za-z0-9-]*\.pdf$`)
	if matches := ensapRegex.FindStringSubmatch(name); len(matches) == 3 {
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
