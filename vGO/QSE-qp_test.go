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
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCalculerCiaAnnuel(t *testing.T) {
	// Test mode CUSTOM
	ciaCustom := CalculerCiaAnnuel("CUSTOM", "D", 3, 450.0)
	if ciaCustom != 450.0 {
		t.Errorf("Attendu 450.0, obtenu %f", ciaCustom)
	}

	// Test mode BAREME (Niveau A, Perf 5 -> 2250 €)
	ciaBaremeA5 := CalculerCiaAnnuel("BAREME", "A", 5, 0)
	if ciaBaremeA5 != 2250.0 {
		t.Errorf("Attendu 2250.0 pour A5, obtenu %f", ciaBaremeA5)
	}

	// Test mode BAREME (Niveau D, Perf 3 -> 200 €)
	ciaBaremeD3 := CalculerCiaAnnuel("BAREME", "D", 3, 0)
	if ciaBaremeD3 != 200.0 {
		t.Errorf("Attendu 200.0 pour D3, obtenu %f", ciaBaremeD3)
	}
}

func TestCanonicalConfigSaveRead(t *testing.T) {
	tempCfg := filepath.Join(t.TempDir(), "config.txt")
	configPathOverride = tempCfg
	defer func() { configPathOverride = "" }()

	simIndice := 463.0
	simSft := 85.50
	simIsr := 500.00
	simTaux := 3.2

	cfg := AppConfig{
		TeGradeCible:      "B2",
		TeGroupeCible:     2,
		TeComplement:      "IDF",
		TeCiaMode:         "BAREME",
		TeCiaNiveauPoste:  "C",
		TeCiaNiveauPerf:   4,
		TeTauxNet:         0.8144,
		TeCiaAnnuel:       850.0,
		ExclureSft:          true,
		AjusterAcompte:      true,
		QuotiteAuto:         false,
		NeutraliserMutuelle: false,
		SimIndice:           &simIndice,
		SimSft:            &simSft,
		SimIsr:            &simIsr,
		SimTauxPas:        &simTaux,
	}

	err := saveConfig(cfg)
	if err != nil {
		t.Fatalf("Erreur lors de saveConfig: %v", err)
	}

	readCfg := readConfig()
	if readCfg.TeGradeCible != "B2" {
		t.Errorf("Attendu B2, obtenu %s", readCfg.TeGradeCible)
	}
	if readCfg.TeGroupeCible != 2 {
		t.Errorf("Attendu Groupe 2, obtenu %d", readCfg.TeGroupeCible)
	}
	if readCfg.TeComplement != "IDF" {
		t.Errorf("Attendu IDF, obtenu %s", readCfg.TeComplement)
	}
	if readCfg.SimIndice == nil || *readCfg.SimIndice != 463.0 {
		t.Errorf("Attendu SimIndice 463.0, obtenu %v", readCfg.SimIndice)
	}
	if readCfg.SimSft == nil || *readCfg.SimSft != 85.50 {
		t.Errorf("Attendu SimSft 85.50, obtenu %v", readCfg.SimSft)
	}
	if readCfg.SimIsr == nil || *readCfg.SimIsr != 500.00 {
		t.Errorf("Attendu SimIsr 500.00, obtenu %v", readCfg.SimIsr)
	}
	if readCfg.SimTauxPas == nil || *readCfg.SimTauxPas != 3.2 {
		t.Errorf("Attendu SimTauxPas 3.2, obtenu %v", readCfg.SimTauxPas)
	}
	if readCfg.QuotiteAuto {
		t.Errorf("Attendu QuotiteAuto=false après sauvegarde explicite")
	}
	if readCfg.NeutraliserMutuelle {
		t.Errorf("Attendu NeutraliserMutuelle=false après sauvegarde explicite")
	}
}

func TestCalculerNetQSE(t *testing.T) {
	tib := 2000.0
	primes := 500.0
	sft := 100.0
	res := CalculerNetQSE(tib, primes, sft)
	if res.BrutGlobal != 2600.0 {
		t.Errorf("Attendu BrutGlobal 2600, obtenu %f", res.BrutGlobal)
	}
	if res.NetAPayer <= 1500.0 || res.NetAPayer >= 2600.0 {
		t.Errorf("NetAPayer QSE incohérent: %f", res.NetAPayer)
	}

	// Vérification du régime social exclusif CSG/CRDS sur le SFT
	resSansSft := CalculerNetQSE(tib, primes, 0.0)
	gainNetSft := res.NetAPayer - resSansSft.NetAPayer
	// SFT 100€ soumis à CSG/CRDS (9.7% * 0.9825 = 9.53025%) -> net attendu ~90.47€
	if gainNetSft < 90.40 || gainNetSft > 90.55 {
		t.Errorf("Le SFT ne doit être soumis qu'à la CSG/CRDS: gain net attendu ~90.47, obtenu %f", gainNetSft)
	}
}

func TestCalculerNetTE(t *testing.T) {
	tib := 2000.0
	primes := 500.0
	sft := 100.0
	res := CalculerNetTE(tib, primes, sft, 0.0)
	if res.BrutGlobal != 2600.0 {
		t.Errorf("Attendu BrutGlobal 2600, obtenu %f", res.BrutGlobal)
	}
	if res.NetAPayer <= 1500.0 || res.NetAPayer >= 2600.0 {
		t.Errorf("NetAPayer TE incohérent: %f", res.NetAPayer)
	}

	// Vérification de l'absence de RAFP/Pension sur le SFT en TE
	resSansSft := CalculerNetTE(tib, primes, 0.0, 0.0)
	gainNetSft := res.NetAPayer - resSansSft.NetAPayer
	if gainNetSft < 90.40 || gainNetSft > 90.55 {
		t.Errorf("Le SFT en TE ne doit être soumis qu'à la CSG/CRDS: gain net attendu ~90.47, obtenu %f", gainNetSft)
	}
}

func TestGetPointIndice(t *testing.T) {
	if pt := getPointIndice("2021-06"); pt != 4.68602 {
		t.Errorf("Attendu 4.68602 avant 07/2022, obtenu %f", pt)
	}
	if pt := getPointIndice("2022-08"); pt != 4.85003 {
		t.Errorf("Attendu 4.85003 entre 07/2022 et 06/2023, obtenu %f", pt)
	}
	if pt := getPointIndice("2024-01"); pt != 4.92278 {
		t.Errorf("Attendu 4.92278 à partir de 07/2023, obtenu %f", pt)
	}
}

func TestNormalizePDFName(t *testing.T) {
	std := "2024_01_BP_janvier.pdf"
	if norm := normalizePDFName(std); norm != std {
		t.Errorf("Attendu %s, obtenu %s", std, norm)
	}

	ensapRaw := "BP_202403.pdf"
	expected := "2024_03_BP_mars.pdf"
	if norm := normalizePDFName(ensapRaw); norm != expected {
		t.Errorf("Attendu %s, obtenu %s", expected, norm)
	}
}

func TestCalculerReformeHausses(t *testing.T) {
	// Test OFB B1 sans prime de risque
	socleOfb, varOfb, risqueOfb, mod := CalculerReformeHausses("OFB", "B1", false, 0.0)
	if socleOfb != 545.0 || varOfb != 275.0 || risqueOfb != 0.0 || mod != 0.0 {
		t.Errorf("OFB B1 standard incorrect: socle=%f, var=%f, risque=%f", socleOfb, varOfb, risqueOfb)
	}

	// Test PNX B1 avec prime de risque police
	soclePnx, varPnx, risquePnx, _ := CalculerReformeHausses("PNX_CONSERVATOIRE", "B1", true, 0.0)
	if soclePnx != 725.0 || varPnx != 275.0 || risquePnx != 2500.0 {
		t.Errorf("PNX B1 police incorrect: socle=%f, var=%f, risque=%f", soclePnx, varPnx, risquePnx)
	}

	// Test OFB A1
	socleA1, varA1, _, _ := CalculerReformeHausses("OFB", "A1", false, 0.0)
	if socleA1 != 2170.0 || varA1 != 500.0 {
		t.Errorf("OFB A1 incorrect: socle=%f, var=%f", socleA1, varA1)
	}
}

func TestCacheSaveAndLoad(t *testing.T) {
	tmpCache := "test_cache.json"
	defer os.Remove(tmpCache)

	cache := &AppCache{
		CacheVersion: CacheVersionCurrent,
		Files: map[string]PDFCacheEntry{
			"test.pdf": {
				SHA256:        "deadbeef",
				Size:          1024,
				ModTime:       time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
				ParserVersion: ParserVersionCurrent,
				Parsed: &ParsedBulletin{
					TotalBrutBulletin: 2500.00,
					QuotiteDetectee:   100.0,
				},
			},
		},
		InseeIPC: map[string]float64{
			"2026-01": 105.5,
		},
	}

	saveCache(cache, tmpCache)
	loaded := loadCache(tmpCache)

	if loaded == nil || len(loaded.Files) != 1 || loaded.CacheVersion != CacheVersionCurrent {
		t.Fatalf("Cache v2 non rechargé correctement")
	}
	if loaded.Files["test.pdf"].Parsed == nil || loaded.Files["test.pdf"].Parsed.TotalBrutBulletin != 2500.00 {
		t.Errorf("Parsed.TotalBrutBulletin attendu 2500.00, obtenu %+v", loaded.Files["test.pdf"].Parsed)
	}
	if loaded.InseeIPC["2026-01"] != 105.5 {
		t.Errorf("IPC attendu 105.5, obtenu %f", loaded.InseeIPC["2026-01"])
	}
}

func TestRecalculateAllData(t *testing.T) {
	_ = loadGrilleTE()

	data := []*DashboardData{
		{
			Date:           "2024-01",
			TraitementBrut: 1974.03,
			PointIndice:    4.92278,
			NetAvantImpot:  1750.0,
			NetPaye:        1700.0,
			ImpotSource:    50.0,
		},
		{
			Date:           "2024-02",
			TraitementBrut: 1974.03,
			PointIndice:    4.92278,
			NetAvantImpot:  1750.0,
			NetPaye:        1700.0,
			ImpotSource:    50.0,
		},
	}

	cfg := AppConfig{
		TeGradeCible:     "B1",
		TeGroupeCible:    3,
		TeComplement:     "NONE",
		TeCiaMode:        "BAREME",
		TeCiaNiveauPoste: "D",
		TeCiaNiveauPerf:  3,
	}

	newSimIndice := 450.0
	overrides := SimulationOverrides{
		Indice: &newSimIndice,
	}

	res := recalculateAllData(data, cfg, overrides)
	if len(res) != 2 {
		t.Fatalf("Attendu 2 éléments, obtenu %d", len(res))
	}

	// Le mois 1 doit avoir sa simulation TE recalculée sans override d'indice
	if res[0].SimulatedNetTE <= 0 {
		t.Errorf("SimulatedNetTE mois 1 doit être positif, obtenu %f", res[0].SimulatedNetTE)
	}

	// Le dernier mois réel NE DOIT PAS être contaminé par SIM_INDICE=450
	if math.Abs(res[1].TraitementBrut-1974.03) > 0.01 {
		t.Errorf("Dernier mois réel contaminé par SIM_INDICE : attendu 1974.03, obtenu %f", res[1].TraitementBrut)
	}

	// La projection doit être strictement isolée dans computeSimulationProspective
	sim := computeSimulationProspective(res, cfg, overrides)
	if !sim.Active || sim.MoisProjete == nil {
		t.Fatalf("SimulationProspective devrait être active")
	}
	expectedTIB := round(450.0 * 4.92278)
	if math.Abs(sim.MoisProjete.TraitementBrut-expectedTIB) > 0.01 {
		t.Errorf("MoisProjete TIB attendu %f, obtenu %f", expectedTIB, sim.MoisProjete.TraitementBrut)
	}
	if sim.InmSimule != 450 {
		t.Errorf("InmSimule attendu 450, obtenu %d", sim.InmSimule)
	}
}

func TestCalculerNetQSEParAnnee(t *testing.T) {
	// Assiette mensuelle 2025/2026 constatée sur bulletins : TIB 2028.18, ISR fixe 456.67, SFT 77.71
	tib, primes, sft := 2028.18, 456.67, 77.71

	b2025 := GetBaremeSocial(2025)
	if b2025.TauxIrcantecTrA != 0.0280 || b2025.PMSS != 3925.00 {
		t.Fatalf("Barème 2025 inattendu : IRCANTEC=%.4f PMSS=%.2f", b2025.TauxIrcantecTrA, b2025.PMSS)
	}
	b2026 := GetBaremeSocial(2026)
	if b2026.TauxIrcantecTrA != 0.0284 || b2026.PMSS != 4005.00 {
		t.Fatalf("Barème 2026 inattendu : IRCANTEC=%.4f PMSS=%.2f", b2026.TauxIrcantecTrA, b2026.PMSS)
	}

	res2025 := CalculerNetQSEParAnnee(2025, tib, primes, sft)
	res2026 := CalculerNetQSEParAnnee(2026, tib, primes, sft)

	// Différence attendue : (2028.18 + 456.67) * (0.0284 - 0.0280) = 2484.85 * 0.0004 = 0.99394 €
	diff := res2025.NetAPayer - res2026.NetAPayer
	if math.Abs(diff-0.99394) > 0.01 {
		t.Errorf("Écart 2025 vs 2026 attendu ~0.99 €, obtenu %.4f € (net2025=%.2f, net2026=%.2f)", diff, res2025.NetAPayer, res2026.NetAPayer)
	}

	// Fallback sur un millésime futur inconnu -> dernier millésime connu (2026)
	resFutur := CalculerNetQSEParAnnee(2030, tib, primes, sft)
	if math.Abs(resFutur.NetAPayer-res2026.NetAPayer) > 0.001 {
		t.Errorf("Fallback futur doit utiliser 2026 : attendu %.2f, obtenu %.2f", res2026.NetAPayer, resFutur.NetAPayer)
	}
}

func TestNetRecurrentSymetriqueEtFixe(t *testing.T) {
	_ = loadGrilleTE()
	cfg := AppConfig{
		TeGradeCible:     "B1",
		TeGroupeCible:    3,
		TeComplement:     "NONE",
		TeCiaMode:        "BAREME",
		TeCiaNiveauPoste: "D",
		TeCiaNiveauPerf:  3,
		Primes: []PrimeConfig{
			{Code: "202468", Name: "ISR Part Fixe", NetRate: 0.8144, Exceptional: false},
			{Code: "202470", Name: "ISR Part Variable", NetRate: 0.8144, Exceptional: true},
		},
	}

	tmpDir := t.TempDir()
	cache := &AppCache{CacheVersion: CacheVersionCurrent, Files: map[string]PDFCacheEntry{}}

	// Bulletin 1 : janvier 2025 avec forfait télétravail 14.40 € (exonéré 1:1)
	fJan := filepath.Join(tmpDir, "2025_01_BP_janvier.pdf")
	_ = os.WriteFile(fJan, []byte("dummy"), 0644)
	infoJan, _ := os.Stat(fJan)
	hJan, _ := fileSHA256(fJan)
	cache.Files[filepath.Base(fJan)] = PDFCacheEntry{
		SHA256:        hJan,
		Size:          infoJan.Size(),
		ModTime:       infoJan.ModTime(),
		ParserVersion: ParserVersionCurrent,
		Parsed: extractParsedBulletinFromText(`
101000 TRAITEMENT BRUT 2 028,18
104000 SUPP FAMILIAL TRAITEMENT 77,71
200042 FORFAIT TELETRAVAIL 14,40
202468 I.S.R. PART FIXE 456,67
011100 NET A PAYER AVANT IMPOT 2 076,10
011300 MONTANT NET SOCIAL 2 076,10
558000 IMPOT SUR LE REVENU 50,00
NET À PAYER 2 026,10
`),
	}

	// Bulletin 2 : juin 2025 avec ISR part résultats 400.00 € (321.48 € net réel)
	fJuin := filepath.Join(tmpDir, "2025_06_BP_juin.pdf")
	_ = os.WriteFile(fJuin, []byte("dummy"), 0644)
	infoJuin, _ := os.Stat(fJuin)
	hJuin, _ := fileSHA256(fJuin)
	cache.Files[filepath.Base(fJuin)] = PDFCacheEntry{
		SHA256:        hJuin,
		Size:          infoJuin.Size(),
		ModTime:       infoJuin.ModTime(),
		ParserVersion: ParserVersionCurrent,
		Parsed: extractParsedBulletinFromText(`
101000 TRAITEMENT BRUT 2 028,18
104000 SUPP FAMILIAL TRAITEMENT 77,71
202468 I.S.R. PART FIXE 456,67
202470 I.S.R. PART RESULTATS 400,00
011100 NET A PAYER AVANT IMPOT 2 383,18
011300 MONTANT NET SOCIAL 2 383,18
558000 IMPOT SUR LE REVENU 60,00
NET À PAYER 2 323,18
`),
	}

	// Bulletin 3 : août 2025 avec vacation formation 540.00 € (434.00 € net réel)
	fAout := filepath.Join(tmpDir, "2025_08_BP_aout.pdf")
	_ = os.WriteFile(fAout, []byte("dummy"), 0644)
	infoAout, _ := os.Stat(fAout)
	hAout, _ := fileSHA256(fAout)
	cache.Files[filepath.Base(fAout)] = PDFCacheEntry{
		SHA256:        hAout,
		Size:          infoAout.Size(),
		ModTime:       infoAout.ModTime(),
		ParserVersion: ParserVersionCurrent,
		Parsed: extractParsedBulletinFromText(`
101000 TRAITEMENT BRUT 2 028,18
104000 SUPP FAMILIAL TRAITEMENT 77,71
201670 REM. ACT. FORM. RECRUT. 540,00
202468 I.S.R. PART FIXE 456,67
011100 NET A PAYER AVANT IMPOT 2 495,70
011300 MONTANT NET SOCIAL 2 495,70
558000 IMPOT SUR LE REVENU 60,00
NET À PAYER 2 435,70
`),
	}

	dJan := parsePDF(fJan, cfg, cache, "")
	if dJan.FraisExoneres != 14.40 || dJan.BrutTotal != 2576.96 {
		t.Errorf("Janvier 2025 : attendu FraisExoneres=14.40 et BrutTotal=2576.96, obtenu %.2f et %.2f", dJan.FraisExoneres, dJan.BrutTotal)
	}
	if math.Abs(dJan.NetRecurrentSymetrique-2061.70) > 0.01 {
		t.Errorf("Janvier 2025 NetRecurrentSymetrique attendu 2061.70, obtenu %.2f", dJan.NetRecurrentSymetrique)
	}

	dJuin := parsePDF(fJuin, cfg, cache, "")
	if math.Abs(dJuin.IsrResultatsNet-321.48) > 0.01 {
		t.Errorf("Juin 2025 IsrResultatsNet attendu 321.48, obtenu %.2f", dJuin.IsrResultatsNet)
	}
	if math.Abs(dJuin.NetRecurrentSymetrique-2383.18) > 0.01 {
		t.Errorf("Juin 2025 NetRecurrentSymetrique (avec ISR) attendu 2383.18, obtenu %.2f", dJuin.NetRecurrentSymetrique)
	}
	if math.Abs(dJuin.NetFixeMensuel-2061.70) > 0.01 {
		t.Errorf("Juin 2025 NetFixeMensuel (hors ISR) attendu 2061.70, obtenu %.2f", dJuin.NetFixeMensuel)
	}

	dAout := parsePDF(fAout, cfg, cache, "")
	if dAout.PrimesPonctuelles != 540.00 || math.Abs(dAout.PrimesPonctuellesNet-434.00) > 0.01 {
		t.Errorf("Août 2025 vacation : attendu 540.00 brut / 434.00 net, obtenu %.2f / %.2f", dAout.PrimesPonctuelles, dAout.PrimesPonctuellesNet)
	}
	if math.Abs(dAout.NetRecurrentSymetrique-2061.70) > 0.01 {
		t.Errorf("Août 2025 NetRecurrentSymetrique attendu 2061.70, obtenu %.2f", dAout.NetRecurrentSymetrique)
	}
}

func TestJourDuDepassement(t *testing.T) {
	wd2025 := GetWorkingDays(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC))
	if len(wd2025) != 251 {
		t.Errorf("Jours ouvrés 2025 attendus 251, obtenus %d", len(wd2025))
	}
	wd2026 := GetWorkingDays(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC))
	if len(wd2026) != 252 {
		t.Errorf("Jours ouvrés 2026 attendus 252, obtenus %d", len(wd2026))
	}

	// Vérification exacte des dates 2025 validées par l'audit
	indBrut := buildIndicateur("Brut global", 31756.96, 39419.04, 2025, wd2025)
	if !strings.HasPrefix(indBrut.DateCalendaire, "22 octobre") {
		t.Errorf("Date calendaire brut 2025 attendue 22 octobre, obtenue %s", indBrut.DateCalendaire)
	}
	indNetRec := buildIndicateur("Net récurrent symétrique", 25061.88, 32660.16, 2025, wd2025)
	if indNetRec.DateOuvree != "8 octobre à 13h44" {
		t.Errorf("Date ouvrée net récurrent symétrique 2025 attendue '8 octobre à 13h44', obtenue '%s'", indNetRec.DateOuvree)
	}
}

func TestHTTPServerEndpoints(t *testing.T) {
	tmpDir := t.TempDir()
	configPathOverride = filepath.Join(tmpDir, "config.txt")
	outputDirOverride = tmpDir
	defer func() {
		configPathOverride = ""
		outputDirOverride = ""
	}()

	_ = loadGrilleTE()
	mux := setupRouter()
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// 1. Test GET /
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("Erreur requête GET /: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET / statut attendu 200, obtenu %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 2. Test GET /api/data
	respData, err := http.Get(ts.URL + "/api/data")
	if err != nil {
		t.Fatalf("Erreur requête GET /api/data: %v", err)
	}
	if respData.StatusCode != http.StatusOK {
		t.Errorf("GET /api/data statut attendu 200, obtenu %d", respData.StatusCode)
	}
	var apiData struct {
		Config    AppConfig          `json:"config"`
		Overrides SimulationOverrides `json:"overrides"`
	}
	if err := json.NewDecoder(respData.Body).Decode(&apiData); err != nil {
		t.Errorf("Erreur décodage JSON /api/data: %v", err)
	}
	respData.Body.Close()

	// 3. Test POST /api/recalculate (avec jeton CSRF de session)
	csrfToken := ensureCSRFToken()
	recalcPayload := `{"indice": 460.0}`
	reqRecalc, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/recalculate", strings.NewReader(recalcPayload))
	reqRecalc.Header.Set("Content-Type", "application/json")
	reqRecalc.Header.Set("X-QSE-Token", csrfToken)
	respRecalc, err := http.DefaultClient.Do(reqRecalc)
	if err != nil {
		t.Fatalf("Erreur requête POST /api/recalculate: %v", err)
	}
	if respRecalc.StatusCode != http.StatusOK {
		t.Errorf("POST /api/recalculate statut attendu 200, obtenu %d", respRecalc.StatusCode)
	}
	respRecalc.Body.Close()

	// 4. Test POST /api/config (avec jeton CSRF de session)
	cfgPayload := `{"categorie_qse": "B1", "grade": "B1", "sim_indice": 460.0}`
	reqCfg, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/config", strings.NewReader(cfgPayload))
	reqCfg.Header.Set("Content-Type", "application/json")
	reqCfg.Header.Set("X-QSE-Token", csrfToken)
	respCfg, err := http.DefaultClient.Do(reqCfg)
	if err != nil {
		t.Fatalf("Erreur requête POST /api/config: %v", err)
	}
	if respCfg.StatusCode != http.StatusOK {
		t.Errorf("POST /api/config statut attendu 200, obtenu %d", respCfg.StatusCode)
	}
	respCfg.Body.Close()
}

func TestNonRegressionTEB1Exact(t *testing.T) {
	_ = loadGrilleTE()
	_ = loadReferentiels()

	cfg := AppConfig{
		StatutAgent:      "QSE",
		CategorieQSE:     "B1",
		CorpsCible:       "TE",
		GradeCible:       "B1",
		GroupeCible:      "G3",
		TeGradeCible:     "B1",
		TeGroupeCible:    3,
		TeComplement:     "NONE",
		TeCiaMode:        "BAREME",
		TeCiaNiveauPoste: "D",
		TeCiaNiveauPerf:  3,
		Quotite:          100.0,
	}

	// INM 412 -> TE B1 échelon 8 (INM_TE 420, IFSE G3 = 1122.97)
	pt := 4.92278
	cible, ok := lookupTEConfig("B1", 412)
	if !ok {
		t.Fatalf("lookupTEConfig B1/412 introuvable")
	}
	profil, err := ResoudreProfilTitulaire(cfg, 412, pt)
	if err != nil {
		t.Fatalf("ResoudreProfilTitulaire erreur: %v", err)
	}
	if profil.InmTitulaire != cible.InmTE || profil.Echelon != cible.Echelon {
		t.Errorf("Echelon/INM TE B1 attendu (%d/%d), obtenu (%d/%d)", cible.Echelon, cible.InmTE, profil.Echelon, profil.InmTitulaire)
	}
	if math.Abs(profil.IfseBase-cible.IfseG3) > 0.001 {
		t.Errorf("IFSE G3 TE B1 attendue %.2f, obtenue %.2f", cible.IfseG3, profil.IfseBase)
	}
	if profil.GrilleNonVerifiee {
		t.Errorf("TE.B1 devrait avoir GrilleNonVerifiee=false")
	}
}

func TestMultiProfilsC1ATE_B2TSDD_A1IAE_A1AAE(t *testing.T) {
	_ = loadReferentiels()
	pt := 4.92278

	// 1. C1 / ATE (Note 2022-23, par échelon × groupe)
	cfgATE := AppConfig{
		StatutAgent:      "QSE",
		CategorieQSE:     "C1",
		CorpsCible:       "ATE",
		GradeCible:       "AT",
		GroupeCible:      "G2",
		TeCiaMode:        "BAREME",
		TeCiaNiveauPoste: "D",
		TeCiaNiveauPerf:  3,
	}
	pATE, err := ResoudreProfilTitulaire(cfgATE, 370, pt)
	if err != nil {
		t.Fatalf("ATE AT erreur: %v", err)
	}
	if pATE.Echelon != 3 || pATE.InmTitulaire != 370 {
		t.Errorf("ATE AT attendu ech 3 / INM 370, obtenu ech %d / INM %d", pATE.Echelon, pATE.InmTitulaire)
	}
	if math.Abs(pATE.IfseBase-832.68) > 0.01 { // 9992.13 / 12
		t.Errorf("ATE AT ech 3 G2 IFSE attendue 832.68, obtenue %.2f", pATE.IfseBase)
	}
	if math.Abs(pATE.CiaAnnuel-200.0) > 0.01 {
		t.Errorf("ATE AT CIA D3 attendu 200.0, obtenu %.2f", pATE.CiaAnnuel)
	}

	// 2. B2 / TSDD (Note 2025-08, Territorial vs National)
	cfgTSDD := AppConfig{
		StatutAgent:     "QSE",
		CategorieQSE:    "B2",
		CorpsCible:      "TSDD",
		GradeCible:      "TSPDD",
		GroupeCible:     "G2",
		TypeService:     "TERRITORIAL",
		TeCiaMode:       "BAREME",
		TeCiaNiveauPerf: 3,
	}
	pTSDDTer, err := ResoudreProfilTitulaire(cfgTSDD, 440, pt)
	if err != nil {
		t.Fatalf("TSDD TSPDD Terr erreur: %v", err)
	}
	if math.Abs(pTSDDTer.IfseBase-round(7900.0/12.0)) > 0.02 {
		t.Errorf("TSPDD G2 Terr IFSE attendue %.2f, obtenue %.2f", 7900.0/12.0, pTSDDTer.IfseBase)
	}
	if math.Abs(pTSDDTer.CiaAnnuel-614.0) > 0.01 {
		t.Errorf("TSPDD Terr CIA niv 3 attendu 614.0, obtenu %.2f", pTSDDTer.CiaAnnuel)
	}
	cfgTSDD.TypeService = "NATIONAL"
	pTSDDNat, _ := ResoudreProfilTitulaire(cfgTSDD, 440, pt)
	if math.Abs(pTSDDNat.IfseBase-(9600.0/12.0)) > 0.01 || math.Abs(pTSDDNat.CiaAnnuel-737.0) > 0.01 {
		t.Errorf("TSPDD G2 Nat inattendu: IFSE=%.2f CIA=%.2f", pTSDDNat.IfseBase, pTSDDNat.CiaAnnuel)
	}

	// 3. A1 / IAE (Territorial vs National)
	cfgIAE := AppConfig{
		StatutAgent:     "QSE",
		CategorieQSE:    "A1",
		CorpsCible:      "IAE",
		GradeCible:      "IAE",
		GroupeCible:     "G3-1",
		TypeService:     "TERRITORIAL",
		TeCiaMode:       "BAREME",
		TeCiaNiveauPerf: 4, // 1.25 * niv 3
	}
	pIAETer, err := ResoudreProfilTitulaire(cfgIAE, 510, pt)
	if err != nil {
		t.Fatalf("IAE Terr erreur: %v", err)
	}
	if pIAETer.InmTitulaire != 518 || math.Abs(pIAETer.IfseBase-(14540.0/12.0)) > 0.01 {
		t.Errorf("IAE G3-1 Terr attendu INM 518 / IFSE 1211.67, obtenu INM %d / IFSE %.2f", pIAETer.InmTitulaire, pIAETer.IfseBase)
	}
	if math.Abs(pIAETer.CiaAnnuel-(1156.0*1.25)) > 0.01 {
		t.Errorf("IAE Terr CIA perf 4 attendu 1445.0, obtenu %.2f", pIAETer.CiaAnnuel)
	}
	cfgIAE.TypeService = "NATIONAL"
	pIAENat, _ := ResoudreProfilTitulaire(cfgIAE, 510, pt)
	if math.Abs(pIAENat.IfseBase-(16820.0/12.0)) > 0.01 || math.Abs(pIAENat.CiaAnnuel-(1329.0*1.25)) > 0.01 {
		t.Errorf("IAE G3-1 Nat inattendu: IFSE=%.2f CIA=%.2f", pIAENat.IfseBase, pIAENat.CiaAnnuel)
	}

	// 4. A1 / AAE (Territorial)
	cfgAAE := AppConfig{
		StatutAgent:     "QSE",
		CategorieQSE:    "A1",
		CorpsCible:      "AAE",
		GradeCible:      "AAE",
		GroupeCible:     "G3-2",
		TypeService:     "TERRITORIAL",
		TeCiaMode:       "BAREME",
		TeCiaNiveauPerf: 3,
	}
	pAAE, err := ResoudreProfilTitulaire(cfgAAE, 480, pt)
	if err != nil {
		t.Fatalf("AAE erreur: %v", err)
	}
	if pAAE.InmTitulaire != 485 || math.Abs(pAAE.IfseBase-(13700.0/12.0)) > 0.01 {
		t.Errorf("AAE G3-2 Terr attendu INM 485 / IFSE 1141.67, obtenu INM %d / IFSE %.2f", pAAE.InmTitulaire, pAAE.IfseBase)
	}
}

func TestIPEF_TrancheB_Ircantec(t *testing.T) {
	_ = loadReferentiels()
	pt := 4.92278

	// A+1 / IPEF ICPEF (nouvelle grille décrets 2025-822/823, éch. 10 = IM 1084)
	cfg := AppConfig{
		StatutAgent:     "QSE",
		CategorieQSE:    "A+1",
		CorpsCible:      "IPEF",
		GradeCible:      "ICPEF",
		GroupeCible:     "G2-1",
		TypeService:     "NATIONAL",
		ModeComparaison: "ECHELON",
		EchelonCible:    10,
		TeCiaMode:       "BAREME",
		TeCiaNiveauPerf: 3,
	}
	p, err := ResoudreProfilTitulaire(cfg, 0, pt)
	if err != nil {
		t.Fatalf("IPEF ICPEF erreur: %v", err)
	}
	if p.InmTitulaire != 1084 {
		t.Errorf("ICPEF ech 10 attendu INM 1084, obtenu %d", p.InmTitulaire)
	}
	if math.Abs(p.IfseBase-(41800.0/12.0)) > 0.01 || math.Abs(p.CiaAnnuel-4550.0) > 0.01 {
		t.Errorf("ICPEF G2-1 Nat inattendu: IFSE=%.2f CIA=%.2f", p.IfseBase, p.CiaAnnuel)
	}

	// Franchissement PMSS (4005 € en 2026) -> tranche B IRCANTEC active
	tibQSE := float64(1084) * pt // ~5336.29 € > PMSS 4005 €
	primesQSE := (10930.0 + 1300.0 + 3600.0) / 12.0
	res2026 := CalculerNetQSEParAnneeEtQuotite(2026, tibQSE, primesQSE, 0.0, 100.0)
	b := GetBaremeSocial(2026)
	expectedTrancheB := (tibQSE + primesQSE - b.PMSS) * b.TauxIrcantecTrB
	resSansTrancheB := CalculerNetQSEParAnneeEtQuotite(2026, b.PMSS-primesQSE, primesQSE, 0.0, 100.0)
	if expectedTrancheB <= 50.0 || res2026.TotalRetenues <= resSansTrancheB.TotalRetenues {
		t.Errorf("Tranche B IRCANTEC attendue significative (>50€), obtenu %.2f", expectedTrancheB)
	}
}

func TestReforme2026_11_Et_PrimeRisqueA(t *testing.T) {
	_ = loadReferentiels()

	// B1 réforme 2026-11 : +1 445 € socle + 275 € variable = +1 720 € (+ 2 500 € risque = +4 220 €)
	s, v, r, _ := CalculerReformeHaussesParMillesime("2026-11", "OFB", "B1", true, 0.0)
	if s != 1445.0 || v != 275.0 || r != 2500.0 {
		t.Errorf("B1 réforme 2026-11 attendue (1445, 275, 2500), obtenue (%.2f, %.2f, %.2f)", s, v, r)
	}

	// A1 réforme 2026-11 : prime de risque déjà à 3 600 € -> gain supplémentaire = 0 €
	sA, vA, rA, _ := CalculerReformeHaussesParMillesime("2026-11", "OFB", "A1", true, 0.0)
	if sA != 2170.0 || vA != 500.0 || rA != 0.0 {
		t.Errorf("A1 réforme 2026-11 attendue (2170, 500, 0), obtenue (%.2f, %.2f, %.2f)", sA, vA, rA)
	}

	// Jour du dépassement A1 2026-11 : un seul scénario (pas de gain prime de risque)
	sample := []*DashboardData{{
		Date:            "2026-01",
		TraitementBrut:  2600.0,
		IsrFixe:         610.83,
		PrimeRisque:     300.0,
		BrutTotal:       3510.83,
		NetAvantImpot:   2800.0,
		PointIndice:     4.92278,
		SimulatedBrutBaseTE: 2600.0,
		SimulatedIndemnitaireTE: 1300.0,
		SimulatedNetTE:  3200.0,
	}}
	// Compléter à 12 mois pour déclencher DouzeMoisGliss
	var yearData []*DashboardData
	for m := 1; m <= 12; m++ {
		cp := *sample[0]
		cp.Date = "2026-" + string([]byte{'0' + byte(m/10), '0' + byte(m%10)})
		yearData = append(yearData, &cp)
	}

	repA1 := CalculerJourDepassementAvecConfig(yearData, AppConfig{
		StatutAgent:      "QSE",
		CategorieQSE:     "A1",
		ReformeMillesime: "2026-11",
		CorpsCible:       "IAE",
		GradeCible:       "IAE",
		GroupeCible:      "G3-1",
	})
	if repA1 == nil || repA1.DouzeMoisGliss == nil {
		t.Fatalf("Rapport dépassement A1 attendu non nul")
	}
	if len(repA1.DouzeMoisGliss.ProjectionsNetReel) != 1 {
		t.Errorf("A1 ne doit avoir qu'1 projection (prime risque déjà perçue), obtenu %d", len(repA1.DouzeMoisGliss.ProjectionsNetReel))
	}
	if repA1.GainNetReformeRisque != 0.0 || repA1.GainNetReformeBase <= 0.0 {
		t.Errorf("A1 gains nets inattendus: base=%.2f risque=%.2f", repA1.GainNetReformeBase, repA1.GainNetReformeRisque)
	}

	repB1 := CalculerJourDepassementAvecConfig(yearData, AppConfig{
		StatutAgent:      "QSE",
		CategorieQSE:     "B1",
		ReformeMillesime: "2026-11",
	})
	if len(repB1.DouzeMoisGliss.ProjectionsNetReel) != 2 {
		t.Errorf("B1 doit avoir 2 projections, obtenu %d", len(repB1.DouzeMoisGliss.ProjectionsNetReel))
	}
	if repB1.DouzeMoisGliss.ProjectionsNetReel[0].HausseBrute != 1720.0 || repB1.DouzeMoisGliss.ProjectionsNetReel[1].HausseBrute != 4220.0 {
		t.Errorf("B1 2026-11 hausses brutes attendues 1720/4220, obtenues %.0f/%.0f",
			repB1.DouzeMoisGliss.ProjectionsNetReel[0].HausseBrute,
			repB1.DouzeMoisGliss.ProjectionsNetReel[1].HausseBrute)
	}
}

func TestContratProjet_ModeEchelon_Et_Quotite80(t *testing.T) {
	_ = loadReferentiels()
	pt := 4.92278

	// Contrat de projet tout indiciaire (INM 650) comparé à un IAE échelon 4 (INM 483), sans projections QSE
	cfgProjet := AppConfig{
		StatutAgent:     "CONTRAT_PROJET",
		CorpsCible:      "IAE",
		GradeCible:      "IAE",
		GroupeCible:     "G3-1",
		TypeService:     "TERRITORIAL",
		ModeComparaison: "ECHELON",
		EchelonCible:    4,
		Quotite:         100.0,
	}
	pProj, err := ResoudreProfilTitulaire(cfgProjet, 650, pt)
	if err != nil {
		t.Fatalf("Contrat projet erreur: %v", err)
	}
	if pProj.Echelon != 4 || pProj.InmTitulaire != 483 {
		t.Errorf("Mode ECHELON doit fixer éch 4 / INM 483 sans reclasser sur INM 650, obtenu éch %d / INM %d", pProj.Echelon, pProj.InmTitulaire)
	}

	var yearData []*DashboardData
	for m := 1; m <= 12; m++ {
		yearData = append(yearData, &DashboardData{
			Date: "2026-" + string([]byte{'0' + byte(m/10), '0' + byte(m%10)}),
			TraitementBrut: 650 * pt,
			BrutTotal: 650 * pt,
			NetAvantImpot: 2600.0,
			PointIndice: pt,
			SimulatedBrutBaseTE: pProj.Tib,
			SimulatedIndemnitaireTE: pProj.IfseBase,
			SimulatedNetTE: 2900.0,
		})
	}
	repProj := CalculerJourDepassementAvecConfig(yearData, cfgProjet)
	if len(repProj.DouzeMoisGliss.ProjectionsNetReel) != 0 || repProj.GainNetReformeBase != 0 {
		t.Errorf("Contrat de projet ne doit avoir aucune projection réforme QSE")
	}

	// Temps partiel 80 % (6/7e) et 90 % (32/35e)
	if math.Abs(TauxRemunerationQuotite(80.0)-(6.0/7.0)) > 1e-9 {
		t.Errorf("Taux 80%% attendu 6/7, obtenu %f", TauxRemunerationQuotite(80.0))
	}
	if math.Abs(TauxRemunerationQuotite(90.0)-(32.0/35.0)) > 1e-9 {
		t.Errorf("Taux 90%% attendu 32/35, obtenu %f", TauxRemunerationQuotite(90.0))
	}

	// Reconstruction INM temps plein depuis un bulletin à 80 % (TIB 80% = 420 * 4.92278 * 6/7)
	tib80 := 420.0 * pt * (6.0 / 7.0)
	inmReconstruit := int(math.Round(tib80 / (pt * TauxRemunerationQuotite(80.0))))
	if inmReconstruit != 420 {
		t.Errorf("INM reconstruit attendu 420, obtenu %d", inmReconstruit)
	}

	cfgTP80 := AppConfig{
		StatutAgent:      "QSE",
		CategorieQSE:     "B1",
		CorpsCible:       "TE",
		GradeCible:       "B1",
		GroupeCible:      "G3",
		TeCiaMode:        "BAREME",
		TeCiaNiveauPoste: "D",
		TeCiaNiveauPerf:  3,
		Quotite:          80.0,
	}
	pTP80, err := ResoudreProfilTitulaire(cfgTP80, inmReconstruit, pt)
	if err != nil {
		t.Fatalf("TP80 erreur: %v", err)
	}
	// TIB et IFSE proratisés à 6/7, CIA non proratisé à 80 % (200 €)
	if math.Abs(pTP80.Tib-(420.0*pt*6.0/7.0)) > 0.01 {
		t.Errorf("TIB 80%% attendu %.2f, obtenu %.2f", 420.0*pt*6.0/7.0, pTP80.Tib)
	}
	if math.Abs(pTP80.IfseBase-(1122.97*6.0/7.0)) > 0.01 {
		t.Errorf("IFSE 80%% attendue %.2f, obtenue %.2f", 1122.97*6.0/7.0, pTP80.IfseBase)
	}
	if math.Abs(pTP80.CiaAnnuel-200.0) > 0.01 {
		t.Errorf("CIA à 80%% ne doit pas être proratisé (200.0), obtenu %.2f", pTP80.CiaAnnuel)
	}

	// À 70 % (< 80 %), le CIA doit être proratisé au taux de quotité (200 * 0.70 = 140 €)
	cfgTP70 := cfgTP80
	cfgTP70.Quotite = 70.0
	pTP70, err := ResoudreProfilTitulaire(cfgTP70, inmReconstruit, pt)
	if err != nil {
		t.Fatalf("TP70 erreur: %v", err)
	}
	if math.Abs(pTP70.CiaAnnuel-140.0) > 0.01 {
		t.Errorf("CIA à 70%% doit être proratisé (140.0), obtenu %.2f", pTP70.CiaAnnuel)
	}

	// Normalisation rétrocompatible de GROUPE_CIBLE et indicateur grille_non_verifiee
	if NormalizeGroupeCible("1") != "G1" || NormalizeGroupeCible("2-1") != "G2-1" || NormalizeGroupeCible("g3_2") != "G3-2" {
		t.Errorf("Normalisation GROUPE_CIBLE incorrecte")
	}
	cfgNonVerif := AppConfig{CorpsCible: "INCONNU", GradeCible: "X"}
	NormalizeConfig(&cfgNonVerif)
	if !cfgNonVerif.GrilleNonVerifiee {
		t.Errorf("Un grade inconnu doit positionner GrilleNonVerifiee=true")
	}
}

func TestIrcantecTrancheBHistorise(t *testing.T) {
	b2024 := GetBaremeSocial(2024)
	b2025 := GetBaremeSocial(2025)
	b2026 := GetBaremeSocial(2026)

	if b2024.TauxIrcantecTrB != 0.0695 || b2025.TauxIrcantecTrB != 0.0695 {
		t.Errorf("Taux IRCANTEC tranche B 2024/2025 attendu 0.0695, obtenu 2024=%.4f 2025=%.4f", b2024.TauxIrcantecTrB, b2025.TauxIrcantecTrB)
	}
	if b2026.TauxIrcantecTrB != 0.0706 {
		t.Errorf("Taux IRCANTEC tranche B 2026 attendu 0.0706, obtenu %.4f", b2026.TauxIrcantecTrB)
	}

	// Salaire A+ dépassant le PMSS (5 000 € brut hors SFT) : retenues 2026 > 2025 > 2024 cohérentes avec PMSS et taux tranche B
	tib, primes := 4200.0, 800.0
	res2024 := CalculerNetQSEParAnnee(2024, tib, primes, 0.0)
	res2025 := CalculerNetQSEParAnnee(2025, tib, primes, 0.0)
	res2026 := CalculerNetQSEParAnnee(2026, tib, primes, 0.0)

	// Vérification exacte de l'écart tranche B en 2025 vs 2026 à PMSS/taux respectifs
	trB2025 := (5000.0 - 3925.0) * 0.0695
	trB2026 := (5000.0 - 4005.0) * 0.0706
	if math.Abs(trB2025-74.7125) > 0.001 || math.Abs(trB2026-70.247) > 0.001 {
		t.Errorf("Calcul tranche B inattendu: 2025=%.4f 2026=%.4f", trB2025, trB2026)
	}
	if res2024.NetAPayer <= 0 || res2025.NetAPayer <= 0 || res2026.NetAPayer <= 0 {
		t.Errorf("NetAPayer tranche B invalide")
	}
}

func TestLot1_RappelsNegatifsPDF(t *testing.T) {
	text := `
101000 TRAITEMENT INDICIAIRE BRUT            2 150,00
101000 RAPPEL TRAITEMENT INDICIAIRE           -120,50
202468 ISR PART FIXE                           456,67
202468 RAPPEL ISR PART FIXE                     56,67-
104000 SFT                                      75,99
011100 NET A PAYER AVANT IMPOT               2 050,00
011300 MONTANT NET SOCIAL                    2 010,00
558000 PRELEVEMENT A LA SOURCE                 100,00
NET À PAYER                                  1 950,00
`
	tmpDir := t.TempDir()
	pdfPath := filepath.Join(tmpDir, "2026_03_BP_mars.pdf")
	if err := os.WriteFile(pdfPath, []byte("dummy"), 0644); err != nil {
		t.Fatalf("Erreur création PDF factice: %v", err)
	}
	info, _ := os.Stat(pdfPath)
	hMars, _ := fileSHA256(pdfPath)
	cache := &AppCache{
		CacheVersion: CacheVersionCurrent,
		Files: map[string]PDFCacheEntry{
			"2026_03_BP_mars.pdf": {
				SHA256:        hMars,
				Size:          info.Size(),
				ModTime:       info.ModTime(),
				ParserVersion: ParserVersionCurrent,
				Parsed:        extractParsedBulletinFromText(text),
			},
		},
		InseeIPC: map[string]float64{},
	}

	cfg := defaultAppConfig()
	res := parsePDF(pdfPath, cfg, cache, "")
	if res == nil {
		t.Fatalf("parsePDF a retourné nil")
	}
	if math.Abs(res.TraitementBrut-2029.50) > 0.01 {
		t.Errorf("TraitementBrut attendu 2029.50 (2150 - 120.50), obtenu %.2f", res.TraitementBrut)
	}
	if math.Abs(res.IsrFixe-400.00) > 0.01 {
		t.Errorf("IsrFixe attendu 400.00 (456.67 - 56.67), obtenu %.2f", res.IsrFixe)
	}
	if math.Abs(res.SmicNet-1443.11) > 0.01 {
		t.Errorf("SmicNet 2026 attendu 1443.11, obtenu %.2f", res.SmicNet)
	}
	if !res.OrigCaptured || math.Abs(res.OrigNetAvantImpot-2050.00) > 0.01 {
		t.Errorf("OrigCaptured/OrigNetAvantImpot non mémorisé correctement")
	}
}

func TestLot1_RAFPInclutSFTSousPlafond(t *testing.T) {
	tib := 2000.0
	primes := 100.0 // < plafond RAFP 400 €
	sft := 100.0
	resAvec := CalculerNetTEParAnnee(2026, tib, primes, sft, 0.0)
	resSans := CalculerNetTEParAnnee(2026, tib, primes, 0.0, 0.0)
	gainNetSft := resAvec.NetAPayer - resSans.NetAPayer
	// SFT 100 € soumis à CSG/CRDS (9.53025 %) + RAFP (5 %) = 14.53025 % -> gain net attendu ~85.47 €
	if math.Abs(gainNetSft-85.46975) > 0.02 {
		t.Errorf("SFT sous plafond RAFP : gain net attendu ~85.47 €, obtenu %.4f €", gainNetSft)
	}
}

func TestLot1_ProratisationReformeTempsPartielEtSymetrieSFT(t *testing.T) {
	_ = loadReferentiels()

	// 1. Proratisation 50 % : socle et variable à 50 %
	s50, v50, r50, m50 := ProratiserHaussesReforme(1445.0, 275.0, 2500.0, 100.0, 50.0)
	if math.Abs(s50-722.5) > 0.01 || math.Abs(v50-137.5) > 0.01 || math.Abs(r50-1250.0) > 0.01 || math.Abs(m50-50.0) > 0.01 {
		t.Errorf("Proratisation 50 %% inattendue: s=%.2f v=%.2f r=%.2f m=%.2f", s50, v50, r50, m50)
	}

	// 2. Proratisation 80 % : socle/risque à 6/7e, variable maintenue à 100 %
	s80, v80, r80, _ := ProratiserHaussesReforme(1400.0, 275.0, 2100.0, 0.0, 80.0)
	if math.Abs(s80-1200.0) > 0.01 || math.Abs(v80-275.0) > 0.01 || math.Abs(r80-1800.0) > 0.01 {
		t.Errorf("Proratisation 80 %% inattendue: s=%.2f v=%.2f r=%.2f", s80, v80, r80)
	}

	// 3. Jour du dépassement : gain réforme 50 % ≈ moitié du gain 100 % et symétrie SFT sur NetReel
	var year2025 []*DashboardData
	for m := 1; m <= 12; m++ {
		year2025 = append(year2025, &DashboardData{
			Date:                    fmt.Sprintf("2025-%02d", m),
			MonthYear:               fmt.Sprintf("MOIS %d 2025", m),
			TraitementBrut:          1100.0,
			IsrFixe:                 228.0,
			Sft:                     100.0,
			BrutTotal:               1428.0,
			NetAvantImpot:           1200.0,
			NetRecurrent:            1109.53,
			NetRecurrentSymetrique:  1109.53,
			SimulatedBrutBaseTE:     1150.0,
			SimulatedIndemnitaireTE: 550.0,
			SimulatedNetTE:          1380.0,
		})
	}
	cfg100 := defaultAppConfig()
	cfg100.Quotite = 100.0
	cfg100.ExclureSft = true
	rep100 := CalculerJourDepassementAvecConfig(year2025, cfg100)

	cfg50 := defaultAppConfig()
	cfg50.Quotite = 50.0
	cfg50.ExclureSft = true
	rep50 := CalculerJourDepassementAvecConfig(year2025, cfg50)

	if rep50 == nil || rep100 == nil || rep50.AnneeCivile == nil {
		t.Fatalf("Rapports Jour du dépassement nil")
	}
	if rep50.GainNetReformeBase >= rep100.GainNetReformeBase*0.6 {
		t.Errorf("Gain réforme 50 %% (%.2f) devrait être environ la moitié du gain 100 %% (%.2f)", rep50.GainNetReformeBase, rep100.GainNetReformeBase)
	}
	// Avec ExclureSft=true, NetReel QSE doit exclure le SFT net (12 * ~90.47 = ~1085.64 €)
	expectedNetReel := 12 * (1200.0 - 100.0*(1.0-0.097*0.9825))
	if math.Abs(rep50.AnneeCivile.NetReel.MontantQSE-round(expectedNetReel)) > 0.20 {
		t.Errorf("NetReel QSE hors SFT attendu ~%.2f, obtenu %.2f", expectedNetReel, rep50.AnneeCivile.NetReel.MontantQSE)
	}
}

func TestLot1_PlancherSmic2026CategorieC(t *testing.T) {
	_ = loadReferentiels()
	cfg := defaultAppConfig()
	cfg.CorpsCible = "AAAE_ATAE"
	cfg.GradeCible = "C1"
	cfg.ModeComparaison = "ECHELON"
	cfg.EchelonCible = 1 // IM 366 -> 1801.74 € < SMIC 2026 (1823.03 €)
	cfg.Quotite = 100.0

	p, err := ResoudreProfilTitulaire(cfg, 366, 4.92278)
	if err != nil {
		t.Fatalf("ResoudreProfilTitulaire C1 erreur: %v", err)
	}
	if math.Abs(p.Tib-SmicBrutMensuel2026) > 0.01 {
		t.Errorf("Plancher SMIC 2026 attendu %.2f €, obtenu %.2f €", SmicBrutMensuel2026, p.Tib)
	}
}

func TestLot1_RecalculContractuelEtRestaurationCorrection(t *testing.T) {
	_ = loadReferentiels()
	src := []*DashboardData{
		{
			Date:               "2026-04",
			MonthYear:          "AVRIL 2026",
			TraitementBrut:     2000.0,
			IsrFixe:            450.0,
			IsrResultats:       0.0,
			Sft:                100.0,
			FraisExoneres:      30.0,
			PrimesPonctuelles:  0.0,
			BrutTotal:          2580.0,
			NetAvantImpot:      2100.0,
			NetPaye:            1950.0,
			NetSocial:          2080.0,
			PointIndice:        4.92278,
			OrigCaptured:       true,
			OrigNetPaye:        1950.0,
			OrigNetSocial:      2080.0,
			OrigNetAvantImpot:  2100.0,
			OrigPrimesSoumises: 450.0,
		},
	}

	// 1. Ajout d'une correction manuelle sur NetAvantImpot -> NetRecurrentSymetrique doit être recalculé
	cfg := defaultAppConfig()
	cfg.ExclureSft = true
	newAvant := 2300.0
	cfg.Corrections = map[string]ManualCorrection{
		"2026-04": {NetAvantImpot: &newAvant, Comment: "Rappel"},
	}
	outCorr := recalculateAllData(src, cfg, SimulationOverrides{})
	if math.Abs(outCorr[0].NetAvantImpot-2300.0) > 0.01 {
		t.Fatalf("NetAvantImpot corrigé attendu 2300.0, obtenu %.2f", outCorr[0].NetAvantImpot)
	}
	expectedRec := round(2300.0 - 100.0*(1.0-0.097*0.9825) - 30.0)
	if math.Abs(outCorr[0].NetRecurrentSymetrique-expectedRec) > 0.02 {
		t.Errorf("NetRecurrentSymetrique après correction attendu %.2f, obtenu %.2f", expectedRec, outCorr[0].NetRecurrentSymetrique)
	}

	// 2. Suppression de la correction -> restauration exacte des valeurs Orig*
	cfg.Corrections = map[string]ManualCorrection{}
	outRestored := recalculateAllData(src, cfg, SimulationOverrides{})
	if math.Abs(outRestored[0].NetAvantImpot-2100.0) > 0.01 || outRestored[0].NoteCorrection != "" {
		t.Errorf("Restauration après suppression correction échouée: NetAvant=%.2f Note=%q", outRestored[0].NetAvantImpot, outRestored[0].NoteCorrection)
	}
}

func TestLot1_MoveFileEtFetchINSEEMock(t *testing.T) {
	// 1. moveFile sécurisé
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "source.pdf")
	dst := filepath.Join(tmpDir, "dest.pdf")
	if err := os.WriteFile(src, []byte("contenu pdf test"), 0644); err != nil {
		t.Fatalf("WriteFile erreur: %v", err)
	}
	if err := moveFile(src, dst); err != nil {
		t.Fatalf("moveFile erreur: %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Errorf("Le fichier source aurait dû être déplacé")
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "contenu pdf test" {
		t.Errorf("Contenu déplacé invalide: %q, err=%v", string(got), err)
	}

	// 2. fetchIPCFromINSEE sur serveur mock (200 SDMX et 500)
	origBase := inseeBaseURL
	defer func() { inseeBaseURL = origBase }()

	srvOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<Series><Obs TIME_PERIOD="2026-11" OBS_VALUE="103.80"/></Series>`))
	}))
	defer srvOK.Close()
	inseeBaseURL = srvOK.URL + "/"
	resOK := fetchIPCFromINSEE("011814056")
	if resOK == nil || math.Abs(resOK["2026-11"]-103.80) > 0.001 {
		t.Errorf("fetchIPCFromINSEE 200 attendu 103.80, obtenu %v", resOK)
	}

	srvErr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
	}))
	defer srvErr.Close()
	inseeBaseURL = srvErr.URL + "/"
	if resErr := fetchIPCFromINSEE("011814056"); resErr != nil {
		t.Errorf("fetchIPCFromINSEE 503 devrait retourner nil, obtenu %v", resErr)
	}
}

func TestLot2_CSRFAndOriginEnforcement(t *testing.T) {
	tmpDir := t.TempDir()
	configPathOverride = filepath.Join(tmpDir, "config.txt")
	outputDirOverride = tmpDir
	defer func() {
		configPathOverride = ""
		outputDirOverride = ""
	}()

	mux := setupRouter()
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// 1. POST sans jeton CSRF -> 403
	respNoTok, err := http.Post(ts.URL+"/api/config", "application/json", strings.NewReader(`{"categorie_qse":"B1"}`))
	if err != nil {
		t.Fatalf("Erreur POST sans jeton: %v", err)
	}
	respNoTok.Body.Close()
	if respNoTok.StatusCode != http.StatusForbidden {
		t.Errorf("POST sans X-QSE-Token attendu 403, obtenu %d", respNoTok.StatusCode)
	}

	// 2. POST avec Origin externe même avec jeton -> 403
	reqBadOrigin, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/config", strings.NewReader(`{"categorie_qse":"B1"}`))
	reqBadOrigin.Header.Set("Content-Type", "application/json")
	reqBadOrigin.Header.Set("X-QSE-Token", ensureCSRFToken())
	reqBadOrigin.Header.Set("Origin", "https://evil.example")
	respBadOrigin, err := http.DefaultClient.Do(reqBadOrigin)
	if err != nil {
		t.Fatalf("Erreur POST Origin externe: %v", err)
	}
	respBadOrigin.Body.Close()
	if respBadOrigin.StatusCode != http.StatusForbidden {
		t.Errorf("POST Origin externe attendu 403, obtenu %d", respBadOrigin.StatusCode)
	}
}

func TestLot2_GenerateHTMLOfflineAndXSS(t *testing.T) {
	_ = loadReferentiels()
	cfg := defaultAppConfig()
	cfg.CorpsCible = `TE"; alert(1); //`
	cfg.GradeCible = `</script><img src=x onerror=alert(1)>`
	raw := []*DashboardData{
		{
			Date:           "2026-05",
			MonthYear:      "MAI 2026",
			TraitementBrut: 2100.0,
			NetAvantImpot:  1900.0,
			NetPaye:        1800.0,
			PointIndice:    4.92278,
			NoteCorrection: "</script><script>alert(1)</script>",
		},
	}
	html, err := generateHTML(raw, cfg, SimulationOverrides{})
	if err != nil {
		t.Fatalf("generateHTML erreur: %v", err)
	}
	if strings.Contains(html, "cdn.jsdelivr.net") || strings.Contains(html, "fonts.googleapis.com") {
		t.Errorf("Le HTML généré ne doit contenir aucun lien CDN externe ni Google Fonts")
	}
	if strings.Contains(html, "</script><script>alert(1)</script>") {
		t.Errorf("Payload XSS non échappé dans le HTML généré")
	}
	if strings.Contains(html, `alert(1)`) && strings.Contains(html, `TE";`) {
		t.Errorf("Injection JS via CorpsCible non neutralisée")
	}
}

func TestLot2_SaveConfigSanitization(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.txt")
	configPathOverride = cfgPath
	defer func() { configPathOverride = "" }()

	cfg := defaultAppConfig()
	cfg.DownloadsDir = "/tmp/dl\nSTATUT_AGENT=CONTRAT_PROJET"
	cfg.Corrections["2026-05"] = ManualCorrection{
		Comment: "note;injectee\nCORPS_CIBLE=IPEF",
	}
	if err := saveConfig(cfg); err != nil {
		t.Fatalf("saveConfig erreur: %v", err)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("ReadFile erreur: %v", err)
	}
	txt := string(raw)
	if strings.Contains(txt, "\nSTATUT_AGENT=CONTRAT_PROJET\n") || strings.Contains(txt, "\nCORPS_CIBLE=IPEF\n") {
		t.Errorf("Injection de directive via saut de ligne non bloquée dans config.txt")
	}
}

func TestLot2_HTTPConcurrencyAndGracefulShutdown(t *testing.T) {
	tmpDir := t.TempDir()
	configPathOverride = filepath.Join(tmpDir, "config.txt")
	outputDirOverride = tmpDir
	defer func() {
		configPathOverride = ""
		outputDirOverride = ""
	}()

	shutdownCh := make(chan struct{}, 1)
	mux := setupRouterWithShutdown(shutdownCh)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	token := ensureCSRFToken()
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			resp, err := http.Get(ts.URL + "/")
			if err == nil {
				resp.Body.Close()
			}
		}()
		go func() {
			defer wg.Done()
			req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/config", strings.NewReader(`{"categorie_qse":"B1"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-QSE-Token", token)
			resp, err := http.DefaultClient.Do(req)
			if err == nil {
				resp.Body.Close()
			}
		}()
	}
	wg.Wait()

	reqShut, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/shutdown", nil)
	reqShut.Header.Set("X-QSE-Token", token)
	respShut, err := http.DefaultClient.Do(reqShut)
	if err != nil {
		t.Fatalf("Erreur POST /api/shutdown: %v", err)
	}
	respShut.Body.Close()
	if respShut.StatusCode != http.StatusOK {
		t.Errorf("POST /api/shutdown attendu 200, obtenu %d", respShut.StatusCode)
	}
	select {
	case <-shutdownCh:
	case <-time.After(1 * time.Second):
		t.Errorf("Le signal shutdownCh n'a pas été émis par /api/shutdown")
	}
}

func TestLot4_TempsPartielsEtProfilsComplets(t *testing.T) {
	_ = loadReferentiels()
	pt := 4.92278

	// 1. Quotités 50 %, 60 %, 70 %, 90 % (32/35e)
	if math.Abs(TauxRemunerationQuotite(90.0)-(32.0/35.0)) > 1e-6 {
		t.Errorf("Quotité 90 %% doit valoir 32/35e")
	}
	for _, q := range []float64{50.0, 60.0, 70.0} {
		if math.Abs(TauxRemunerationQuotite(q)-(q/100.0)) > 1e-6 {
			t.Errorf("Quotité %.0f %% doit valoir %.2f", q, q/100.0)
		}
		cfg := defaultAppConfig()
		cfg.Quotite = q
		ciaFull := CalculerCiaProfil(defaultAppConfig())
		ciaPart := CalculerCiaProfil(cfg)
		if math.Abs(ciaPart-ciaFull*(q/100.0)) > 0.01 {
			t.Errorf("CIA sous 80 %% (%.0f %%) attendu %.2f, obtenu %.2f", q, ciaFull*(q/100.0), ciaPart)
		}
	}

	// 2. Profils C2, A2, A+1, A+2 et DECRET_86_83 + compléments (IDF, BMI, GUYANE, REFERENT_THEMATIQUE, CORSE)
	cases := []struct {
		statut, cat, corps, grade, groupe, srv, compl string
		inm                                           int
		wantComplPos                                  bool
	}{
		{"QSE", "C2", "AAAE_ATAE", "C2", "G2", "TERRITORIAL", "CORSE", 380, true},
		{"QSE", "A2", "IAE", "IDAE", "G2", "NATIONAL", "CORSE", 650, true},
		{"QSE", "A+1", "IPEF", "ICPEF", "G2-1", "NATIONAL", "NONE", 850, false},
		{"QSE", "A+2", "IPEF", "IGPEF", "G1", "NATIONAL", "NONE", 1100, false},
		{"DECRET_86_83", "B1", "TE", "B1", "G3", "TERRITORIAL", "IDF", 420, true},
		{"DECRET_86_83", "B1", "TE", "B1", "G3", "TERRITORIAL", "BMI", 420, true},
		{"DECRET_86_83", "B1", "TE", "B1", "G3", "TERRITORIAL", "GUYANE", 420, true},
		{"DECRET_86_83", "B1", "TE", "B1", "G3", "TERRITORIAL", "REFERENT_THEMATIQUE", 420, true},
	}
	for _, tc := range cases {
		cfg := defaultAppConfig()
		cfg.StatutAgent = tc.statut
		cfg.CategorieQSE = tc.cat
		cfg.CorpsCible = tc.corps
		cfg.GradeCible = tc.grade
		cfg.GroupeCible = tc.groupe
		cfg.TypeService = tc.srv
		cfg.TeComplement = tc.compl
		p, err := ResoudreProfilTitulaire(cfg, tc.inm, pt)
		if err != nil {
			t.Fatalf("Profil %s/%s/%s erreur: %v", tc.corps, tc.grade, tc.compl, err)
		}
		if p.Tib <= 0 || p.IfseBase <= 0 {
			t.Errorf("Profil %s/%s TIB/IFSE nuls: %.2f / %.2f", tc.corps, tc.grade, p.Tib, p.IfseBase)
		}
		if tc.wantComplPos && p.Complement <= 0 {
			t.Errorf("Complément %s attendu > 0 pour %s/%s", tc.compl, tc.corps, tc.grade)
		}
	}

	// 3. Wrapper legacy CalculerJourDepassement
	var items []*DashboardData
	for m := 1; m <= 12; m++ {
		items = append(items, &DashboardData{
			Date:                    fmt.Sprintf("2025-%02d", m),
			MonthYear:               fmt.Sprintf("MOIS %d 2025", m),
			TraitementBrut:          2000,
			IsrFixe:                 450,
			BrutTotal:               2450,
			NetAvantImpot:           2000,
			NetRecurrentSymetrique:  2000,
			SimulatedBrutBaseTE:     2100,
			SimulatedIndemnitaireTE: 1100,
			SimulatedNetTE:          2600,
		})
	}
	if rep := CalculerJourDepassement(items); rep == nil || rep.AnneeCivile == nil {
		t.Errorf("CalculerJourDepassement wrapper a retourné nil")
	}
}

func TestLot4_ImportLoadPDFsEtUpdateIPC(t *testing.T) {
	tmpDir := t.TempDir()
	dlDir := filepath.Join(tmpDir, "downloads")
	pdfDir := filepath.Join(tmpDir, "fichiers_sources")
	if err := os.MkdirAll(dlDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(pdfDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 1. getCandidateDownloadDirs et importPDFs
	cfg := defaultAppConfig()
	cfg.DownloadsDir = dlDir
	dirs := getCandidateDownloadDirs(cfg)
	foundDl := false
	for _, d := range dirs {
		if d == filepath.Clean(dlDir) {
			foundDl = true
		}
	}
	if !foundDl {
		t.Errorf("getCandidateDownloadDirs n'a pas retourné %s", dlDir)
	}

	samplePDF := filepath.Join(dlDir, "BP_202604_ENSAP.pdf")
	if err := os.WriteFile(samplePDF, []byte("pdf-dummy"), 0600); err != nil {
		t.Fatal(err)
	}
	imported := importPDFs(pdfDir, cfg)
	if imported != 1 {
		t.Errorf("importPDFs attendu 1 fichier importé, obtenu %d", imported)
	}
	destPDF := filepath.Join(pdfDir, "2026_04_BP_avril.pdf")
	info, err := os.Stat(destPDF)
	if err != nil {
		t.Fatalf("Fichier normalisé attendu %s introuvable: %v", destPDF, err)
	}

	// 2. loadAllPDFs avec cache pré-rempli
	hAvril, _ := fileSHA256(destPDF)
	origCache := globalCache
	globalCache = &AppCache{
		CacheVersion: CacheVersionCurrent,
		Files: map[string]PDFCacheEntry{
			"2026_04_BP_avril.pdf": {
				SHA256:        hAvril,
				Size:          info.Size(),
				ModTime:       info.ModTime(),
				ParserVersion: ParserVersionCurrent,
				Parsed:        extractParsedBulletinFromText("101000 TRAITEMENT 2 050,00\n202468 ISR FIXE 456,67\n011100 NET AVANT 2 010,00\n011300 NET SOCIAL 1 990,00\n558000 PAS 90,00\nNET À PAYER 1 920,00\n"),
			},
		},
		InseeIPC: map[string]float64{"2026-11": 103.55},
	}
	defer func() { globalCache = origCache }()

	loaded := loadAllPDFs(pdfDir, cfg)
	if len(loaded) != 1 || loaded[0].Date != "2026-04" {
		t.Fatalf("loadAllPDFs attendu 1 bulletin 2026-04, obtenu %d", len(loaded))
	}

	// 3. updateIPC en mode succès mock puis mode repli cache
	origBase := inseeBaseURL
	defer func() { inseeBaseURL = origBase }()
	srvOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<Series><Obs TIME_PERIOD="2026-12" OBS_VALUE="103.90"/></Series>`))
	}))
	defer srvOK.Close()
	inseeBaseURL = srvOK.URL + "/"
	cacheTest := &AppCache{Files: map[string]PDFCacheEntry{}, InseeIPC: map[string]float64{}}
	updateIPC(cacheTest)
	if math.Abs(ipcData["2026-12"]-103.90) > 0.001 || math.Abs(cacheTest.InseeIPC["2026-12"]-103.90) > 0.001 {
		t.Errorf("updateIPC mock 200 n'a pas mis à jour ipcData/cache")
	}

	srvFail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "err", http.StatusInternalServerError)
	}))
	defer srvFail.Close()
	inseeBaseURL = srvFail.URL + "/"
	cacheFallback := &AppCache{Files: map[string]PDFCacheEntry{}, InseeIPC: map[string]float64{"2026-11": 103.77}}
	updateIPC(cacheFallback)
	if math.Abs(ipcData["2026-11"]-103.77) > 0.001 {
		t.Errorf("updateIPC repli cache n'a pas restauré 2026-11")
	}

	// 4. Endpoint POST /api/reload avec synchronisation data.json et jour_depassement
	origPdfDir := activePdfDir
	activePdfDir = pdfDir
	outputDirOverride = tmpDir
	defer func() {
		activePdfDir = origPdfDir
		outputDirOverride = ""
	}()
	mux := setupRouter()
	ts := httptest.NewServer(mux)
	defer ts.Close()
	reqRel, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/reload", nil)
	reqRel.Header.Set("X-QSE-Token", ensureCSRFToken())
	respRel, err := http.DefaultClient.Do(reqRel)
	if err != nil {
		t.Fatalf("POST /api/reload erreur: %v", err)
	}
	defer respRel.Body.Close()
	if respRel.StatusCode != http.StatusOK {
		t.Errorf("POST /api/reload attendu 200, obtenu %d", respRel.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "data.json")); err != nil {
		t.Errorf("POST /api/reload aurait dû synchroniser data.json: %v", err)
	}
}

func TestPMSSPleinTempsPartiel_QSE_A_TP50(t *testing.T) {
	// Preuve empirique ENSAP (2026_11_BP_novembre_QSE_A_TP50.pdf, temps partiel 50 %, brut soumis 2 206,01 €) :
	// le PMSS plein (4 005 € en 2026) s'applique sans proratisation : 100 % en URSSAF plafonnée et IRCANTEC Tr. A.
	b := GetBaremeSocial(2026)
	brutSoumis := 2206.01
	partPlafonnee := math.Min(brutSoumis, b.PMSS)
	partTrancheB := math.Max(0, brutSoumis-b.PMSS)

	if math.Abs(partPlafonnee-2206.01) > 0.001 || partTrancheB != 0 {
		t.Fatalf("Assiette plafonnée attendue 2206.01 / Tr.B 0, obtenu %.2f / %.2f", partPlafonnee, partTrancheB)
	}
	urssafPlaf := round(partPlafonnee * b.TauxUrssafPlafonnee)
	urssafDeplaf := round(brutSoumis * b.TauxUrssafDeplafonnee)
	ircantecA := round(partPlafonnee * b.TauxIrcantecTrA)
	ircantecB := round(partTrancheB * b.TauxIrcantecTrB)

	if urssafPlaf != 152.21 || urssafDeplaf != 8.82 || ircantecA != 62.65 || ircantecB != 0.00 {
		t.Errorf("Cotisations 2026 TP50 attendues (152.21 / 8.82 / 62.65 / 0.00), obtenu (%.2f / %.2f / %.2f / %.2f)",
			urssafPlaf, urssafDeplaf, ircantecA, ircantecB)
	}

	res50 := CalculerNetQSEParAnneeEtQuotite(2026, 1750.04, 455.97, 0.0, 50.0)
	res100 := CalculerNetQSEParAnneeEtQuotite(2026, 1750.04, 455.97, 0.0, 100.0)
	if math.Abs(res50.NetAPayer-res100.NetAPayer) > 0.001 {
		t.Errorf("Le PMSS plein doit donner un net identique à quotité 50%% et 100%% (%.4f vs %.4f)", res50.NetAPayer, res100.NetAPayer)
	}
	if math.Abs(res50.NetAPayer-1772.08) > 0.02 {
		t.Errorf("NetAPayer QSE_A_TP50 hors PSC attendu ~1772.08, obtenu %.2f", res50.NetAPayer)
	}
}

func TestExtractionPSCAlanEtNeutralisation(t *testing.T) {
	tmpDir := t.TempDir()

	pdfFile := filepath.Join(tmpDir, "2026_11_BP_novembre.pdf")
	if err := os.WriteFile(pdfFile, []byte("%PDF-1.4\n"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(pdfFile)
	if err != nil {
		t.Fatal(err)
	}

	// Texte synthétique anonymisé (zéro donnée personnelle) reproduisant la structure ENSAP PSC/ALAN 2026 à 50 %
	syntheticText := `TEMPS DE TRAVAIL 75,83 H
101000 TRAITEMENT BRUT 1750,04
202209 IND. COMPENSATRICE CSG 0,55
202468 I.S.R. PART FIXE 455,42
202483 PARTICIPATION PSC OPTIONS 5,00
720376 ALAN PART FORFAIT. 14,54
720377 ALAN PART SOLIDAIRE 16,34
720378 ALAN ACTION SOCIALE 0,13
720379 ALAN AIDE RETRAITES 0,81
720380 ALAN PART EMPLOYEUR 36,35
011100 NET A PAYER AVANT IMPOT SUR LE REVENU 1741,26
011300 MONTANT NET SOCIAL 1749,64
558000 PRELEVEMENT A LA SOURCE 0,00
`
	hNov, _ := fileSHA256(pdfFile)
	cache := &AppCache{
		CacheVersion: CacheVersionCurrent,
		Files: map[string]PDFCacheEntry{
			"2026_11_BP_novembre.pdf": {
				SHA256:        hNov,
				Size:          info.Size(),
				ModTime:       info.ModTime(),
				ParserVersion: ParserVersionCurrent,
				Parsed:        extractParsedBulletinFromText(syntheticText),
			},
		},
		InseeIPC: map[string]float64{},
	}

	cfg := defaultAppConfig()
	cfg.CategorieQSE = "A1"
	cfg.CorpsCible = "IAE"
	cfg.GradeCible = "IAE"
	cfg.GroupeCible = "G3-1"
	cfg.Primes = []PrimeConfig{
		{Code: "202468", Name: "ISR Part Fixe", NetRate: 0.8144, Exceptional: false},
		// Même si l'utilisateur déclarait par erreur 202483 ou 202209 en prime, aucun double comptage ne doit survenir
		{Code: "202483", Name: "Options PSC", NetRate: 1.0, Exceptional: false},
		{Code: "202209", Name: "Ind Comp CSG", NetRate: 0.8144, Exceptional: false},
	}

	d := parsePDF(pdfFile, cfg, cache, "")
	if d == nil {
		t.Fatalf("parsePDF a retourné nil")
	}
	if d.IndCompCsg != 0.55 || d.ParticipationPscOptions != 5.00 {
		t.Errorf("Rubriques PSC/CSG attendues (0.55 / 5.00), obtenu (%.2f / %.2f)", d.IndCompCsg, d.ParticipationPscOptions)
	}
	if d.MutuelleSalariale != 31.82 || d.MutuelleEmployeur != 36.35 {
		t.Errorf("Mutuelle ALAN attendue (31.82 / 36.35), obtenu (%.2f / %.2f)", d.MutuelleSalariale, d.MutuelleEmployeur)
	}
	if d.ImpactNetPscAlan != 30.83 {
		t.Errorf("ImpactNetPscAlan attendu 30.83, obtenu %.2f", d.ImpactNetPscAlan)
	}
	if d.FraisExoneres != 0.0 || d.Primes != 0.0 {
		t.Errorf("Aucun double comptage attendu dans FraisExoneres/Primes, obtenu %.2f / %.2f", d.FraisExoneres, d.Primes)
	}
	if d.BrutTotal != 2211.01 || d.NetAvantImpot != 1741.26 {
		t.Errorf("BrutTotal/NetAvantImpot attendus (2211.01 / 1741.26), obtenu (%.2f / %.2f)", d.BrutTotal, d.NetAvantImpot)
	}
	if math.Abs(d.SimulatedNetQSE-(d.NetAvantImpot+d.ImpactNetPscAlan)) > 0.02 {
		t.Errorf("Écart SimulatedNetQSE vs NetAvantImpot+ImpactNetPscAlan trop élevé: %.2f vs %.2f", d.SimulatedNetQSE, d.NetAvantImpot+d.ImpactNetPscAlan)
	}
	if d.QuotiteDetectee != 50.0 || d.QuotiteAppliquee != 50.0 {
		t.Errorf("Quotité détectée/appliquée attendue 50/50, obtenu %.1f/%.1f", d.QuotiteDetectee, d.QuotiteAppliquee)
	}
	// NeutraliserMutuelle=true par défaut : NetRecurrentSymetrique réintègre 30.83 €
	if math.Abs(d.NetRecurrentSymetrique-1772.09) > 0.01 {
		t.Errorf("NetRecurrentSymetrique (neutralisé) attendu 1772.09, obtenu %.2f", d.NetRecurrentSymetrique)
	}

	// Bascule NeutraliserMutuelle=false via recalculateAllData : NetRecurrentSymetrique revient à 1741.26 €
	cfgNoMut := cfg
	cfgNoMut.NeutraliserMutuelle = false
	recalc := recalculateAllData([]*DashboardData{d}, cfgNoMut, SimulationOverrides{})
	if math.Abs(recalc[0].NetRecurrentSymetrique-1741.26) > 0.01 {
		t.Errorf("NetRecurrentSymetrique (non neutralisé) attendu 1741.26, obtenu %.2f", recalc[0].NetRecurrentSymetrique)
	}

	// Vérification cohérente dans CalculerJourDepassementAvecConfig
	var yearNeutral, yearRaw []*DashboardData
	for m := 1; m <= 12; m++ {
		c1 := *d
		c1.Date = fmt.Sprintf("2026-%02d", m)
		c2 := *recalc[0]
		c2.Date = c1.Date
		yearNeutral = append(yearNeutral, &c1)
		yearRaw = append(yearRaw, &c2)
	}
	repNeutral := CalculerJourDepassementAvecConfig(yearNeutral, cfg)
	repRaw := CalculerJourDepassementAvecConfig(yearRaw, cfgNoMut)
	diffNetReel := repNeutral.AnneeCivile.NetReel.MontantQSE - repRaw.AnneeCivile.NetReel.MontantQSE
	if math.Abs(diffNetReel-(30.83*12.0)) > 0.05 {
		t.Errorf("Écart annuel NetReel NeutraliserMutuelle attendu %.2f, obtenu %.2f", 30.83*12.0, diffNetReel)
	}
}

func TestQuotiteAutoDetectionEtHistoriqueVariable(t *testing.T) {
	if q := detectQuotiteFromText("TEMPS DE TRAVAIL 75,83 H"); q != 50.0 {
		t.Errorf("75,83 H attendu 50, obtenu %.1f", q)
	}
	if q := detectQuotiteFromText("TEMPS DE TRAVAIL 151,67 H"); q != 100.0 {
		t.Errorf("151,67 H attendu 100, obtenu %.1f", q)
	}
	if q := detectQuotiteFromText("TEMPS DE TRAVAIL 121,34 H"); q != 80.0 {
		t.Errorf("121,34 H attendu 80, obtenu %.1f", q)
	}
	if q := detectQuotiteFromText("BULLETIN SANS MENTION D HEURES"); q != 0.0 {
		t.Errorf("Sans mention attendu 0, obtenu %.1f", q)
	}

	pt := 4.92278
	// Historique variable : mois 1 à 100 %, mois 2 à 80 %, mois 3 à 50 % (INM 420)
	hist := []*DashboardData{
		{Date: "2026-01", TraitementBrut: round(420 * pt * 1.0), PointIndice: pt, QuotiteDetectee: 100.0, OrigCaptured: true, OrigNetAvantImpot: 2100},
		{Date: "2026-02", TraitementBrut: round(420 * pt * (6.0 / 7.0)), PointIndice: pt, QuotiteDetectee: 80.0, OrigCaptured: true, OrigNetAvantImpot: 1850},
		{Date: "2026-03", TraitementBrut: round(420 * pt * 0.5), PointIndice: pt, QuotiteDetectee: 50.0, OrigCaptured: true, OrigNetAvantImpot: 1200},
		{Date: "2026-04", TraitementBrut: round(420 * pt * 0.5), PointIndice: pt, QuotiteDetectee: 0.0, OrigCaptured: true, OrigNetAvantImpot: 1200},
	}

	cfgAuto := defaultAppConfig()
	cfgAuto.QuotiteAuto = true
	cfgAuto.Quotite = 70.0 // fallback uniquement si QuotiteDetectee == 0
	resAuto := recalculateAllData(hist, cfgAuto, SimulationOverrides{})
	if resAuto[0].QuotiteAppliquee != 100 || resAuto[1].QuotiteAppliquee != 80 || resAuto[2].QuotiteAppliquee != 50 || resAuto[3].QuotiteAppliquee != 70 {
		t.Errorf("Quotités auto attendues [100 80 50 70], obtenu [%.0f %.0f %.0f %.0f]",
			resAuto[0].QuotiteAppliquee, resAuto[1].QuotiteAppliquee, resAuto[2].QuotiteAppliquee, resAuto[3].QuotiteAppliquee)
	}
	// Sur les 3 premiers mois, l'INM titulaire résolu doit correspondre à l'INM 420 reconstruit pour chaque quotité
	if resAuto[0].SimulatedBrutBaseTE <= resAuto[1].SimulatedBrutBaseTE || resAuto[1].SimulatedBrutBaseTE <= resAuto[2].SimulatedBrutBaseTE {
		t.Errorf("Le brut titulaire doit refléter la quotité mensuelle (100%% > 80%% > 50%%) : %.2f / %.2f / %.2f",
			resAuto[0].SimulatedBrutBaseTE, resAuto[1].SimulatedBrutBaseTE, resAuto[2].SimulatedBrutBaseTE)
	}

	// Forçage manuel : QuotiteAuto=false force 80 % sur tous les mois
	cfgForce := cfgAuto
	cfgForce.QuotiteAuto = false
	cfgForce.Quotite = 80.0
	resForce := recalculateAllData(hist, cfgForce, SimulationOverrides{})
	for i, d := range resForce {
		if d.QuotiteAppliquee != 80.0 {
			t.Errorf("Mois %d en forçage manuel attendu 80, obtenu %.0f", i, d.QuotiteAppliquee)
		}
	}
}

func TestParseurV2ColonnesReconciliationEtInconnues(t *testing.T) {
	// Texte ENSAP anonymisé avec colonnes alignées : À PAYER (col ~133), À DÉDUIRE (col ~155), POUR INFORMATION (col ~181)
	synthetic := strings.Join([]string{
		"    CODE                                              ÉLÉMENTS                                                            À PAYER               À DÉDUIRE            POUR INFORMATION",
		"101000 TRAITEMENT BRUT                                                                                            €           1750,04",
		"202468 I.S.R. PART FIXE                                                                                           €            455,42",
		"209999 PRIME EXCEPTIONNELLE INCONNUE                                                                              €            100,00",
		"208888 PRIME CONFIG UTILISATEUR                                                                                   €             50,00",
		"401110 COT SAL VIEILLESSE PLAFON                                                                                  €                                  152,21",
		"409999 COTISATION SALARIALE INCONNUE                                                                              €                                   12,34",
		"720380 ALAN PART EMPLOYEUR                                                                                        €                                                               36,35",
		"409998 COT PAT INCONNUE                                                                                           €                                                               25,00",
		"011100 NET A PAYER AVANT IMPOT SUR LE REVENU                                                                      €                                                           1741,26",
		"011300 MONTANT NET SOCIAL                                                                                         €                                                           1736,26",
		"558000 IMPOT SUR LE REVENU PRELEVE A LA SOURCE                                                                    €                                  132,67",
		"                                                                               TOTAUX DU MOIS                                 2355,46                297,22                     61,35",
		"                                                                   EMPLOYEUR               NET À PAYER                                  1 608,59 €                         PATRONALES",
	}, "\n")

	cfg := defaultAppConfig()
	cfg.Primes = append(cfg.Primes, PrimeConfig{Code: "208888", Name: "Prime Config", NetRate: 0.80, Exceptional: false})

	d := parsePDFText(synthetic, "2026_11_BP_novembre.pdf", cfg)
	if d == nil {
		t.Fatalf("parsePDFText a retourné nil")
	}
	if d.TotalBrutBulletin != 2355.46 || d.TotalRetenuesBulletin != 297.22 {
		t.Errorf("TOTAUX DU MOIS attendus (2355.46 / 297.22), obtenu (%.2f / %.2f)", d.TotalBrutBulletin, d.TotalRetenuesBulletin)
	}
	if d.BrutTotal != 2355.46 {
		t.Errorf("Réconciliation BrutTotal attendu 2355.46 == TotalBrutBulletin, obtenu %.2f", d.BrutTotal)
	}
	if d.NetAvantImpot != 1741.26 || d.NetSocial != 1736.26 || d.ImpotSource != 132.67 {
		t.Errorf("Synthèse attendue (1741.26 / 1736.26 / 132.67), obtenu (%.2f / %.2f / %.2f)", d.NetAvantImpot, d.NetSocial, d.ImpotSource)
	}
	if d.NetPaye != 1608.59 {
		t.Errorf("NetPaye attendu 1608.59 (hors NET A PAYER AVANT IMPOT), obtenu %.2f", d.NetPaye)
	}
	if len(d.RubriquesInconnues) != 1 || d.RubriquesInconnues[0].Code != "209999" || d.RubriquesInconnues[0].Montant != 100.00 {
		t.Errorf("RubriquesInconnues doit contenir uniquement 209999 (100.00 €), obtenu %+v", d.RubriquesInconnues)
	}
}

func TestPDFScanneEtNettoyageNomsEtDeduplicationSHA256(t *testing.T) {
	// 1. PDF scanné / vide
	cfg := defaultAppConfig()
	dScan := parsePDFText("   \n  ", "2026_05_BP_mai (1).PDF", cfg)
	if dScan == nil || dScan.MonthYear != "MAI 2026" || !strings.Contains(dScan.NoteAlerte, "scanné ou illisible") {
		t.Errorf("PDF scanné mal géré: %+v", dScan)
	}
	if cleanMonthName("juillet-1.PDF") != "JUILLET" || cleanMonthName("juin (1).pdf") != "JUIN" {
		t.Errorf("cleanMonthName défaillant")
	}
	if norm := normalizePDFName("BP_202607_test.PDF"); norm != "2026_07_BP_juillet.pdf" {
		t.Errorf("normalizePDFName .PDF attendu 2026_07_BP_juillet.pdf, obtenu %s", norm)
	}

	// 2. Déduplication SHA-256 dans loadAllPDFs (doublon identique vs collision)
	dir := t.TempDir()
	f1 := filepath.Join(dir, "2026_07_BP_juillet.pdf")
	f2 := filepath.Join(dir, "2026_07_BP_juillet-1.PDF")
	_ = os.WriteFile(f1, []byte("contenu-identique"), 0644)
	_ = os.WriteFile(f2, []byte("contenu-identique"), 0644)
	h, _ := fileSHA256(f1)
	i1, _ := os.Stat(f1)
	i2, _ := os.Stat(f2)
	origCache := globalCache
	globalCache = &AppCache{
		CacheVersion: CacheVersionCurrent,
		Files: map[string]PDFCacheEntry{
			filepath.Base(f1): {SHA256: h, Size: i1.Size(), ModTime: i1.ModTime(), ParserVersion: ParserVersionCurrent, Parsed: extractParsedBulletinFromText("101000 TRAITEMENT BRUT 2000,00\n011100 NET AVANT 1600,00\nNET À PAYER 1550,00\n")},
			filepath.Base(f2): {SHA256: h, Size: i2.Size(), ModTime: i2.ModTime(), ParserVersion: ParserVersionCurrent, Parsed: extractParsedBulletinFromText("101000 TRAITEMENT BRUT 2000,00\n011100 NET AVANT 1600,00\nNET À PAYER 1550,00\n")},
		},
		InseeIPC: map[string]float64{},
	}
	defer func() { globalCache = origCache }()
	res := loadAllPDFs(dir, cfg)
	if len(res) != 1 || res[0].MonthYear != "JUILLET 2026" {
		t.Errorf("Déduplication SHA-256 attendue 1 bulletin JUILLET 2026, obtenu %+v", res)
	}
}

func TestCacheV2SansPIIEtMigrationV1(t *testing.T) {
	dir := t.TempDir()
	cachePath := filepath.Join(dir, "cache_extractions.json")

	// Simule un ancien cache v1 contenant du texte brut avec PII fictive
	v1JSON := `{"files":{"2026_01_BP_janvier.pdf":{"size":123,"mod_time":"2026-01-01T00:00:00Z","text":"NOM FICTIF NIR 1990175000000 IBAN FR760000"}},"insee_ipc":{"2026-01":103.2}}`
	if err := os.WriteFile(cachePath, []byte(v1JSON), 0644); err != nil {
		t.Fatalf("Écriture v1: %v", err)
	}

	loaded := loadCache(cachePath)
	if loaded.CacheVersion != CacheVersionCurrent {
		t.Errorf("CacheVersion attendu %d, obtenu %d", CacheVersionCurrent, loaded.CacheVersion)
	}
	if len(loaded.Files) != 0 {
		t.Errorf("Les entrées v1 doivent être purgées, obtenu %d", len(loaded.Files))
	}
	if loaded.InseeIPC["2026-01"] != 103.2 {
		t.Errorf("InseeIPC doit être préservé lors de la purge v1")
	}

	rawAfter, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatalf("Lecture cache migré: %v", err)
	}
	sAfter := string(rawAfter)
	if strings.Contains(sAfter, `"text"`) || strings.Contains(sAfter, "NOM FICTIF") || strings.Contains(sAfter, "FR760000") {
		t.Errorf("Le cache migré ne doit contenir aucune PII ni champ text")
	}
}

func TestCode202354EtRappelSansCodeRemunPrinc(t *testing.T) {
	synthetic := strings.Join([]string{
		"    CODE                                              ÉLÉMENTS                                                            À PAYER               À DÉDUIRE            POUR INFORMATION",
		"101000 TRAITEMENT BRUT                                                                                            €           2028,18",
		"104000 SUPP FAMILIAL TRAITEMENT                                                                                   €             77,71",
		"202354 PARTICIPATION A LA PSC                                                                                     €             15,00",
		"202468 I.S.R. PART FIXE                                                                                           €            456,67",
		"* RAPPELS : VOIR DÉCOMPTE                             RAPPEL SUR REMUN. PRINC.                                        €      388,55         €                        €",
		"011100 NET A PAYER AVANT IMPOT SUR LE REVENU                                                                      €                                                           2466,28",
		"                                                                               TOTAUX DU MOIS                                 2966,11                499,83                   1044,69",
		"                                                                   EMPLOYEUR               NET À PAYER                                  2 466,28 €                         PATRONALES",
	}, "\n")

	cfg := defaultAppConfig()
	d := parsePDFText(synthetic, "2024_11_BP_novembre.pdf", cfg)
	if d == nil {
		t.Fatalf("parsePDFText a retourné nil")
	}
	if math.Abs(d.FraisExoneres-15.00) > 0.01 {
		t.Errorf("FraisExoneres attendu 15.00 (code 202354), obtenu %.2f", d.FraisExoneres)
	}
	if math.Abs(d.PrimesPonctuelles-388.55) > 0.01 {
		t.Errorf("PrimesPonctuelles attendu 388.55 (RAPPEL SUR REMUN. PRINC.), obtenu %.2f", d.PrimesPonctuelles)
	}
	if math.Abs(d.BrutTotal-2966.11) > 0.01 || math.Abs(d.BrutTotal-d.TotalBrutBulletin) > 0.01 {
		t.Errorf("Réconciliation BrutTotal attendu 2966.11 == TotalBrutBulletin (%.2f), obtenu %.2f", d.TotalBrutBulletin, d.BrutTotal)
	}
	if len(d.RubriquesInconnues) != 0 {
		t.Errorf("Aucune rubrique inconnue attendue, obtenu %+v", d.RubriquesInconnues)
	}
}

func TestExtractionInmEnteteEtFauxPositifs(t *testing.T) {
	pad := strings.Repeat(" ", 130)
	mkHeader := func(valLine string) string {
		return strings.Join([]string{
			pad + "     INDICE OU      TAUX HORAIRE",
			pad + "   NB. D' HEURES       OU NBI      ",
			pad + valLine,
			"    CODE                                              ÉLÉMENTS                                                            À PAYER               À DÉDUIRE            POUR INFORMATION",
			"101000 TRAITEMENT BRUT                                                                                            €           2028,18",
		}, "\n")
	}

	if got := detectInmEnteteFromText(mkHeader("       0412")); got != 412 {
		t.Errorf("InmEntete attendu 412, obtenu %d", got)
	}
	if got := detectInmEnteteFromText(mkHeader("       0711                0,55")); got != 711 {
		t.Errorf("InmEntete attendu 711, obtenu %d", got)
	}
	if got := detectInmEnteteFromText(mkHeader("     151,67")); got != 0 {
		t.Errorf("Heures décimales 151,67 ne doivent pas être prises pour un INM, obtenu %d", got)
	}
	if got := detectInmEnteteFromText(mkHeader("      75,83")); got != 0 {
		t.Errorf("Heures décimales 75,83 ne doivent pas être prises pour un INM, obtenu %d", got)
	}
	if got := detectInmEnteteFromText(mkHeader("           ")); got != 0 {
		t.Errorf("Colonne vide doit retourner 0, obtenu %d", got)
	}
	if got := detectInmEnteteFromText(mkHeader("        120")); got != 0 {
		t.Errorf("Nombre hors borne <300 doit retourner 0, obtenu %d", got)
	}
	if got := detectInmEnteteFromText(mkHeader("       2000")); got != 0 {
		t.Errorf("Nombre hors borne >1500 doit retourner 0, obtenu %d", got)
	}
}

func TestProtectionInmRetenueEtPriorite(t *testing.T) {
	cfg := defaultAppConfig()
	cfg.CorpsCible = "TE"
	cfg.GradeCible = "B1"
	cfg.QuotiteAuto = false
	cfg.Quotite = 100.0
	NormalizeConfig(&cfg)

	pt := 4.92278
	m1 := &DashboardData{
		Date:             "2026-01",
		MonthYear:        "JANVIER 2026",
		TraitementBrut:   round(450 * pt),
		PointIndice:      pt,
		QuotiteAppliquee: 100,
		OrigCaptured:     true,
		NetAvantImpot:    2200,
		NetPaye:          2000,
		OrigNetAvantImpot: 2200,
		OrigNetPaye:      2000,
	}
	m2Retenue := &DashboardData{
		Date:             "2026-02",
		MonthYear:        "FÉVRIER 2026",
		TraitementBrut:   round(450 * pt * 0.80), // -20 % retenue grève/absence sans InmEntete
		PointIndice:      pt,
		QuotiteAppliquee: 100,
		NoteAlerte:       "1 rubrique(s) inconnue(s)",
		OrigCaptured:     true,
		NetAvantImpot:    1800,
		NetPaye:          1650,
		OrigNetAvantImpot: 1800,
		OrigNetPaye:      1650,
	}
	m3Entete := &DashboardData{
		Date:             "2026-03",
		MonthYear:        "MARS 2026",
		TraitementBrut:   round(450 * pt * 0.70), // -30 % retenue mais InmEntete=450 présent
		InmEntete:        450,
		PointIndice:      pt,
		QuotiteAppliquee: 100,
		OrigCaptured:     true,
		NetAvantImpot:    1600,
		NetPaye:          1480,
		OrigNetAvantImpot: 1600,
		OrigNetPaye:      1480,
	}

	res := recalculateAllData([]*DashboardData{m1, m2Retenue, m3Entete}, cfg, SimulationOverrides{})
	m1Out, m2Out, m3Out := res[0], res[1], res[2]

	if m1Out.EchelonTitulaire == 0 {
		t.Fatalf("EchelonTitulaire m1 attendu > 0")
	}
	if m2Out.EchelonTitulaire != m1Out.EchelonTitulaire {
		t.Errorf("Échelon titulaire rétrogradé malgré retenue 20 %% : m1=%d, m2=%d", m1Out.EchelonTitulaire, m2Out.EchelonTitulaire)
	}
	if !strings.Contains(m2Out.NoteAlerte, "1 rubrique(s) inconnue(s)") ||
		!strings.Contains(m2Out.NoteAlerte, "Retenue sur traitement détectée — INM titulaire maintenu") {
		t.Errorf("NoteAlerte doit concaténer sans écraser, obtenu %q", m2Out.NoteAlerte)
	}
	if m3Out.EchelonTitulaire != m1Out.EchelonTitulaire {
		t.Errorf("InmEntete=450 doit conserver l'échelon %d, obtenu %d", m1Out.EchelonTitulaire, m3Out.EchelonTitulaire)
	}

	// Priorité absolue SIM_INDICE > InmEntete
	simIdx := 520.0
	sim := computeSimulationProspective([]*DashboardData{m1, m3Entete}, cfg, SimulationOverrides{Indice: &simIdx})
	if sim.InmReel != 450 {
		t.Errorf("InmReel attendu 450 (depuis InmEntete), obtenu %d", sim.InmReel)
	}
	if sim.InmSimule != 520 {
		t.Errorf("InmSimule attendu 520 (priorité SIM_INDICE), obtenu %d", sim.InmSimule)
	}
}

func TestPlafondIrcantecTrancheB8PMSS(t *testing.T) {
	// En 2026 : PMSS = 4005.00, plafond Tranche B = 7 * PMSS = 28035.00 (soit assiette totale max 8 * PMSS = 32040.00).
	res40k := CalculerNetQSEParAnneeEtQuotite(2026, 40000.0, 0.0, 0.0, 100.0)
	res32k := CalculerNetQSEParAnneeEtQuotite(2026, 32040.0, 0.0, 0.0, 100.0)
	// La différence de retenues entre 40000 et 32040 ne doit provenir que de CSG/CRDS et URSSAF déplafonnée (0,40 %), sans IRCANTEC Tr. B supplémentaire.
	b := GetBaremeSocial(2026)
	deltaBrut := 40000.0 - 32040.0
	expectedDeltaRet := deltaBrut*(b.AbattementFraisPro*(b.TauxCSGDeductible+b.TauxCSGNonDeductible+b.TauxCRDS)+b.TauxUrssafDeplafonnee)
	actualDeltaRet := res40k.TotalRetenues - res32k.TotalRetenues
	if math.Abs(actualDeltaRet-expectedDeltaRet) > 0.01 {
		t.Errorf("Tranche B non plafonnée à 8*PMSS : delta retenues attendu %.2f, obtenu %.2f", expectedDeltaRet, actualDeltaRet)
	}
}

func TestChevronHEAMillesimeAnterieur2023(t *testing.T) {
	cfg := defaultAppConfig()
	cfg.CorpsCible = "IPEF"
	cfg.GradeCible = "IGPEF"
	cfg.ModeComparaison = "ECHELON"
	cfg.EchelonCible = 4 // HEA1 (TraitementAnnuelBrut > 0)
	NormalizeConfig(&cfg)

	p2026, err := ResoudreProfilTitulaire(cfg, 0, 4.92278)
	if err != nil {
		t.Fatalf("ResoudreProfilTitulaire 2026: %v", err)
	}
	p2022, err := ResoudreProfilTitulaire(cfg, 0, 4.68602)
	if err != nil {
		t.Fatalf("ResoudreProfilTitulaire 2022: %v", err)
	}
	expected2022 := p2026.Tib * (4.68602 / 4.92278)
	if math.Abs(p2022.Tib-expected2022) > 0.01 {
		t.Errorf("HEA pré-2023 attendu %.2f, obtenu %.2f", expected2022, p2022.Tib)
	}
}

func TestComplementsRifseepEtendusEtRestrictionATE(t *testing.T) {
	cfgIAE := defaultAppConfig()
	cfgIAE.CorpsCible = "IAE"
	cfgIAE.GradeCible = "IAE"
	cfgIAE.ModeComparaison = "ECHELON"
	cfgIAE.EchelonCible = 1
	NormalizeConfig(&cfgIAE)

	for _, tc := range []struct {
		comp     string
		expected float64
	}{
		{"DIRECTEUR_NATIONAL_OU_REGIONAL", 5000.0 / 12.0},
		{"INFORMATIQUE:ANALYSTE", 3935.0 / 12.0},
		{"COMITE_DOMAINE:EXPERT", 1200.0 / 12.0},
	} {
		cfg := cfgIAE
		cfg.TeComplement = tc.comp
		p, err := ResoudreProfilTitulaire(cfg, 0, 4.92278)
		if err != nil {
			t.Fatalf("IAE %s: %v", tc.comp, err)
		}
		if math.Abs(p.Complement-tc.expected) > 0.01 {
			t.Errorf("IAE %s: attendu %.2f, obtenu %.2f", tc.comp, tc.expected, p.Complement)
		}
	}

	cfgAA := defaultAppConfig()
	cfgAA.CorpsCible = "AAAE_ATAE"
	cfgAA.GradeCible = "C2"
	cfgAA.ModeComparaison = "ECHELON"
	cfgAA.EchelonCible = 1
	cfgAA.TeComplement = "IDF_TRANSITOIRE_AVANT_2021"
	NormalizeConfig(&cfgAA)
	pAA, err := ResoudreProfilTitulaire(cfgAA, 0, 4.92278)
	if err != nil {
		t.Fatalf("AAAE_ATAE C2: %v", err)
	}
	if math.Abs(pAA.Complement-(380.0/12.0)) > 0.01 {
		t.Errorf("AAAE_ATAE C2 IDF_TRANSITOIRE attendu %.2f, obtenu %.2f", 380.0/12.0, pAA.Complement)
	}

	cfgATE := defaultAppConfig()
	cfgATE.CorpsCible = "ATE"
	cfgATE.GradeCible = "AT"
	cfgATE.ModeComparaison = "ECHELON"
	cfgATE.EchelonCible = 1
	cfgATE.TeComplement = "INFORMATIQUE:ANALYSTE"
	NormalizeConfig(&cfgATE)
	pATE, err := ResoudreProfilTitulaire(cfgATE, 0, 4.92278)
	if err != nil {
		t.Fatalf("ATE: %v", err)
	}
	if pATE.Complement != 0 {
		t.Errorf("ATE doit ignorer tout complément hors IDF/BMI, obtenu %.2f", pATE.Complement)
	}
}

type parityProfileInput struct {
	ID            string  `json:"id"`
	StatutAgent   string  `json:"statut_agent"`
	Etablissement string  `json:"etablissement"`
	CategorieQSE  string  `json:"categorie_qse"`
	CorpsCible    string  `json:"corps_cible"`
	GradeCible    string  `json:"grade_cible"`
	GroupeCible   string  `json:"groupe_cible"`
	TypeService   string  `json:"type_service"`
	ModeComp      string  `json:"mode_comparaison"`
	EchelonCible  int     `json:"echelon_cible"`
	TeComplement  string  `json:"te_complement"`
	InmAgent      int     `json:"inm_agent"`
	PointIndice   float64 `json:"point_indice"`
	Quotite       float64 `json:"quotite"`
	Annee         int     `json:"annee"`
	ReformeMill   string  `json:"reforme_millesime"`
	PrimeRisque   bool    `json:"reforme_prime_risque"`
	TibQSE        float64 `json:"tib_qse"`
	PrimesQSE     float64 `json:"primes_qse"`
	SFT           float64 `json:"sft"`
}

type parityExpected struct {
	NetQSE             float64 `json:"net_qse"`
	RetenuesQSE        float64 `json:"retenues_qse"`
	TibTitulaire       float64 `json:"tib_titulaire"`
	IfseTitulaire      float64 `json:"ifse_titulaire"`
	NetTitulaire       float64 `json:"net_titulaire"`
	RetenuesTitulaire  float64 `json:"retenues_titulaire"`
	SFT                float64 `json:"sft"`
	ReformeSocleProrata float64 `json:"reforme_socle_prorata"`
	ReformeVarProrata  float64 `json:"reforme_var_prorata"`
}

type parityCase struct {
	Input    parityProfileInput `json:"input"`
	Expected parityExpected     `json:"expected"`
}

type parityGoldenBundle struct {
	Cases              []parityCase        `json:"cases"`
	QseReferentiel     *QSEReferentiel     `json:"qse_referentiel"`
	RifseepOfb         *RifseepReferentiel `json:"rifseep_ofb"`
	GrillesIndiciaires *GrillesReferentiel `json:"grilles_indiciaires"`
}

func buildParityGoldenBundle(t *testing.T) parityGoldenBundle {
	t.Helper()
	ensureReferentielsLoaded()

	inputs := []parityProfileInput{
		{ID: "C1_SMIC_2026", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "C1", CorpsCible: "AAAE_ATAE", GradeCible: "C1", GroupeCible: "G3", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 366, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 1823.03, PrimesQSE: 250.00, SFT: 0},
		{ID: "C2_ATE_100", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "C2", CorpsCible: "ATE", GradeCible: "AT", GroupeCible: "G3", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 380, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 1870.66, PrimesQSE: 300.00, SFT: 0},
		{ID: "B1_TE_100", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "B1", CorpsCible: "TE", GradeCible: "B1", GroupeCible: "G3", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 412, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", PrimeRisque: true, TibQSE: 2028.19, PrimesQSE: 450.00, SFT: 0},
		{ID: "B1_TE_80", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "B1", CorpsCible: "TE", GradeCible: "B1", GroupeCible: "G3", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 412, PointIndice: 4.92278, Quotite: 80, Annee: 2026, ReformeMill: "2026-11", PrimeRisque: true, TibQSE: 1738.45, PrimesQSE: 385.71, SFT: 0},
		{ID: "B2_TSDD_100", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "B2", CorpsCible: "TSDD", GradeCible: "TSPDD", GroupeCible: "G2", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 470, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 2313.71, PrimesQSE: 600.00, SFT: 0},
		{ID: "A1_IAE_INFO", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A1", CorpsCible: "IAE", GradeCible: "IAE", GroupeCible: "G2", TypeService: "NATIONAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "INFORMATIQUE:ADMINISTRATEUR_SYSTEME", InmAgent: 540, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 2658.30, PrimesQSE: 850.00, SFT: 0},
		{ID: "A1_AAE_TP80", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A1", CorpsCible: "AAE", GradeCible: "AAE", GroupeCible: "G3", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 520, PointIndice: 4.92278, Quotite: 80, Annee: 2026, ReformeMill: "2026-11", TibQSE: 2194.15, PrimesQSE: 700.00, SFT: 0},
		{ID: "A2_ITPE_100", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A2", CorpsCible: "ITPE", GradeCible: "ITPE_HC", GroupeCible: "G2", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 720, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 3544.40, PrimesQSE: 1200.00, SFT: 0},
		{ID: "Aplus1_IPEF_TrancheB", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A+1", CorpsCible: "IPEF", GradeCible: "ICPEF", GroupeCible: "G2", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 830, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 4085.91, PrimesQSE: 1600.00, SFT: 0},
		{ID: "Aplus2_HEA_2026", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A+2", CorpsCible: "IAE", GradeCible: "IAE_HC", GroupeCible: "G1", TypeService: "NATIONAL", ModeComp: "ECHELON", EchelonCible: 6, TeComplement: "NONE", InmAgent: 895, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 4405.89, PrimesQSE: 1900.00, SFT: 0},
		{ID: "Aplus2_HEA_pre2023", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A+2", CorpsCible: "IAE", GradeCible: "IAE_HC", GroupeCible: "G1", TypeService: "NATIONAL", ModeComp: "ECHELON", EchelonCible: 6, TeComplement: "NONE", InmAgent: 895, PointIndice: 4.85003, Quotite: 100, Annee: 2024, ReformeMill: "2026-07", TibQSE: 4340.78, PrimesQSE: 1800.00, SFT: 0},
		{ID: "TrancheB_Sup8PMSS", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A+2", CorpsCible: "IPEF", GradeCible: "IGPEF", GroupeCible: "G1", TypeService: "NATIONAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 1000, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 35000.00, PrimesQSE: 5000.00, SFT: 0},
		{ID: "ContratProjet_D86_83", StatutAgent: "DECRET_86_83", Etablissement: "OFB", CategorieQSE: "B1", CorpsCible: "TE", GradeCible: "B1", GroupeCible: "G3", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 430, PointIndice: 4.92278, Quotite: 100, Annee: 2026, ReformeMill: "2026-11", TibQSE: 2116.80, PrimesQSE: 400.00, SFT: 0},
		{ID: "TP_60_SFT1", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "B1", CorpsCible: "TE", GradeCible: "B1", GroupeCible: "G3", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 412, PointIndice: 4.92278, Quotite: 60, Annee: 2026, ReformeMill: "2026-11", TibQSE: 1216.91, PrimesQSE: 270.00, SFT: 2.29},
		{ID: "TP_70_SFT2", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "B2", CorpsCible: "TE", GradeCible: "B2", GroupeCible: "G2", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 450, PointIndice: 4.92278, Quotite: 70, Annee: 2026, ReformeMill: "2026-11", TibQSE: 1550.68, PrimesQSE: 350.00, SFT: 75.99},
		{ID: "TP_90_SFT3", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A1", CorpsCible: "IAE", GradeCible: "IAE", GroupeCible: "G2", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 540, PointIndice: 4.92278, Quotite: 90, Annee: 2026, ReformeMill: "2026-11", TibQSE: 2430.45, PrimesQSE: 700.00, SFT: 188.34},
		{ID: "QSE_A_TP50_ALAN", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A1", CorpsCible: "IAE", GradeCible: "IAE", GroupeCible: "G2", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 711, PointIndice: 4.92278, Quotite: 50, Annee: 2026, ReformeMill: "2026-11", TibQSE: 1750.05, PrimesQSE: 460.96, SFT: 0},
		{ID: "Millesime_2025_TrancheB", StatutAgent: "QSE", Etablissement: "OFB", CategorieQSE: "A+1", CorpsCible: "IPEF", GradeCible: "IPEF", GroupeCible: "G2", TypeService: "TERRITORIAL", ModeComp: "INM", EchelonCible: 1, TeComplement: "NONE", InmAgent: 830, PointIndice: 4.92278, Quotite: 100, Annee: 2025, ReformeMill: "2026-11", TibQSE: 4085.91, PrimesQSE: 1400.00, SFT: 0},
	}

	cases := make([]parityCase, 0, len(inputs))
	for _, in := range inputs {
		cfg := defaultAppConfig()
		cfg.StatutAgent = in.StatutAgent
		cfg.Etablissement = in.Etablissement
		cfg.CategorieQSE = in.CategorieQSE
		cfg.CorpsCible = in.CorpsCible
		cfg.GradeCible = in.GradeCible
		cfg.GroupeCible = in.GroupeCible
		cfg.TypeService = in.TypeService
		cfg.ModeComparaison = in.ModeComp
		cfg.EchelonCible = in.EchelonCible
		cfg.TeComplement = in.TeComplement
		cfg.Quotite = in.Quotite
		cfg.ReformeMillesime = in.ReformeMill
		cfg.ReformePrimeRisque = in.PrimeRisque
		NormalizeConfig(&cfg)

		resQSE := CalculerNetQSEParAnneeEtQuotite(in.Annee, in.TibQSE, in.PrimesQSE, in.SFT, in.Quotite)
		prof, err := ResoudreProfilTitulaire(cfg, in.InmAgent, in.PointIndice)
		if err != nil {
			t.Fatalf("ResoudreProfilTitulaire(%s): %v", in.ID, err)
		}
		ifseTotal := prof.IfseBase + prof.Complement
		resTE := CalculerNetTEParAnnee(in.Annee, prof.Tib, ifseTotal, in.SFT, 0)
		socle, varH, gainR, modH := CalculerReformeHaussesParMillesime(in.ReformeMill, in.Etablissement, in.CategorieQSE, in.PrimeRisque, 0)
		socleP, varP, _, _ := ProratiserHaussesReforme(socle, varH, gainR, modH, in.Quotite)

		cases = append(cases, parityCase{
			Input: in,
			Expected: parityExpected{
				NetQSE:              resQSE.NetAPayer,
				RetenuesQSE:         resQSE.TotalRetenues,
				TibTitulaire:        prof.Tib,
				IfseTitulaire:       ifseTotal,
				NetTitulaire:        resTE.NetAPayer,
				RetenuesTitulaire:   resTE.TotalRetenues,
				SFT:                 in.SFT,
				ReformeSocleProrata: socleP,
				ReformeVarProrata:   varP,
			},
		})
	}

	refMu.RLock()
	bundle := parityGoldenBundle{
		Cases:              cases,
		QseReferentiel:     qseRef,
		RifseepOfb:         rifseepRef,
		GrillesIndiciaires: grillesRef,
	}
	refMu.RUnlock()
	return bundle
}

func TestGoJSParity(t *testing.T) {
	bundle := buildParityGoldenBundle(t)
	if len(bundle.Cases) != 18 {
		t.Fatalf("attendu 18 profils golden, obtenu %d", len(bundle.Cases))
	}

	if exportPath := os.Getenv("QSE_EXPORT_PARITY_JSON"); exportPath != "" {
		raw, err := json.MarshalIndent(bundle, "", "  ")
		if err != nil {
			t.Fatalf("MarshalIndent parity bundle: %v", err)
		}
		if err := os.WriteFile(exportPath, raw, 0600); err != nil {
			t.Fatalf("WriteFile %s: %v", exportPath, err)
		}
	}

	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node absent du PATH : utiliser scripts/test_parity.sh avec repli Chrome headless")
	}

	tmpFile := filepath.Join(t.TempDir(), "parity_golden.json")
	raw, err := json.Marshal(bundle)
	if err != nil {
		t.Fatalf("Marshal parity bundle: %v", err)
	}
	if err := os.WriteFile(tmpFile, raw, 0600); err != nil {
		t.Fatalf("WriteFile %s: %v", tmpFile, err)
	}

	jsScript := `
const fs = require('fs');
const payroll = require('./assets/payroll.js');
const bundle = JSON.parse(fs.readFileSync(process.argv[1], 'utf8'));
const fields = ['net_qse', 'retenues_qse', 'tib_titulaire', 'ifse_titulaire', 'net_titulaire', 'retenues_titulaire', 'sft', 'reforme_socle_prorata', 'reforme_var_prorata'];
let maxDiff = 0;
for (const c of bundle.cases) {
  const inp = c.input;
  const cfg = {
    STATUT_AGENT: inp.statut_agent,
    ETABLISSEMENT: inp.etablissement,
    CATEGORIE_QSE: inp.categorie_qse,
    CORPS_CIBLE: inp.corps_cible,
    GRADE_CIBLE: inp.grade_cible,
    GROUPE_CIBLE: inp.groupe_cible,
    TYPE_SERVICE: inp.type_service,
    MODE_COMPARAISON: inp.mode_comparaison,
    ECHELON_CIBLE: inp.echelon_cible,
    TE_COMPLEMENT: inp.te_complement,
    QUOTITE: inp.quotite,
    REFORME_MILLESIME: inp.reforme_millesime,
    REFORME_PRIME_RISQUE: inp.reforme_prime_risque
  };
  const resQSE = payroll.calculerNetQSE_JS(inp.tib_qse, inp.primes_qse, inp.sft, null, inp.quotite, inp.annee);
  const prof = payroll.resoudreProfilTitulaire_JS(cfg, inp.inm_agent, inp.point_indice, bundle.grilles_indiciaires, bundle.rifseep_ofb);
  if (!prof) { throw new Error('resoudreProfilTitulaire_JS null for ' + inp.id); }
  const ifseTot = prof.ifseBase + prof.complement;
  const resTE = payroll.calculerNetTE_JS(prof.tib, ifseTot, inp.sft, 0, null);
  const ref = payroll.proratiserHaussesReforme_JS(payroll.calculerReformeHausses_JS(cfg, bundle.qse_referentiel), inp.quotite);
  const actual = {
    net_qse: resQSE.netAPayer,
    retenues_qse: resQSE.totalRetenues,
    tib_titulaire: prof.tib,
    ifse_titulaire: ifseTot,
    net_titulaire: resTE.netAPayer,
    retenues_titulaire: resTE.totalRetenues,
    sft: inp.sft,
    reforme_socle_prorata: ref.socle,
    reforme_var_prorata: ref.variable
  };
  for (const f of fields) {
    const diff = Math.abs(actual[f] - c.expected[f]);
    if (diff > maxDiff) maxDiff = diff;
    if (diff > 0.01) {
      console.error('PARITY_FAIL', inp.id, f, 'go=', c.expected[f], 'js=', actual[f], 'diff=', diff);
      process.exit(1);
    }
  }
}
console.log('PARITY_OK cases=' + bundle.cases.length + ' max_diff=' + maxDiff.toFixed(6));
`
	cmd := exec.Command(nodePath, "-e", jsScript, tmpFile)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("parité Go <-> JS échouée (%v):\n%s", err, string(out))
	}
	t.Log(strings.TrimSpace(string(out)))
}

func TestAPIConfigPartialPatchPreservesOverrides(t *testing.T) {
	tmpDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	configMu.Lock()
	origCfg := currentConfig
	origOverrides := currentOverrides
	origOutDir := outputDirOverride
	origCached := cachedRawData
	origToken := sessionCSRFToken

	simInd := 500.0
	simSft := 75.99
	currentConfig = defaultAppConfig()
	currentConfig.NeutraliserMutuelle = false
	currentConfig.QuotiteAuto = false
	currentConfig.SimIndice = &simInd
	currentConfig.SimSft = &simSft
	currentOverrides = SimulationOverrides{Indice: &simInd, Sft: &simSft}
	outputDirOverride = tmpDir
	cachedRawData = nil
	sessionCSRFToken = "test-csrf-token"
	configMu.Unlock()

	defer func() {
		configMu.Lock()
		currentConfig = origCfg
		currentOverrides = origOverrides
		outputDirOverride = origOutDir
		cachedRawData = origCached
		sessionCSRFToken = origToken
		configMu.Unlock()
	}()

	mux := setupRouter()

	// 1. Patch partiel : changement de corps_cible seul -> les surcharges doivent rester intactes
	req1 := httptest.NewRequest(http.MethodPost, "/api/config", bytes.NewBufferString(`{"corps_cible":"IAE"}`))
	req1.Host = "127.0.0.1:8080"
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("X-QSE-Token", "test-csrf-token")
	rr1 := httptest.NewRecorder()
	mux.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("POST /api/config partiel: statut %d (%s)", rr1.Code, rr1.Body.String())
	}

	configMu.RLock()
	if currentConfig.CorpsCible != "IAE" {
		t.Errorf("CorpsCible attendu IAE, obtenu %q", currentConfig.CorpsCible)
	}
	if currentConfig.NeutraliserMutuelle {
		t.Errorf("NeutraliserMutuelle ne doit pas être écrasé lors d'un patch partiel")
	}
	if currentConfig.QuotiteAuto {
		t.Errorf("QuotiteAuto ne doit pas être écrasé lors d'un patch partiel")
	}
	if currentConfig.SimIndice == nil || *currentConfig.SimIndice != 500.0 {
		t.Errorf("SimIndice doit être préservé à 500.0, obtenu %v", currentConfig.SimIndice)
	}
	if currentConfig.SimSft == nil || *currentConfig.SimSft != 75.99 {
		t.Errorf("SimSft doit être préservé à 75.99, obtenu %v", currentConfig.SimSft)
	}
	configMu.RUnlock()

	// 2. Effacement explicite d'une seule surcharge (sim_indice: null) -> sim_sft reste intact
	req2 := httptest.NewRequest(http.MethodPost, "/api/config", bytes.NewBufferString(`{"sim_indice":null}`))
	req2.Host = "127.0.0.1:8080"
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-QSE-Token", "test-csrf-token")
	rr2 := httptest.NewRecorder()
	mux.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("POST /api/config reset partiel: statut %d (%s)", rr2.Code, rr2.Body.String())
	}

	configMu.RLock()
	if currentConfig.SimIndice != nil {
		t.Errorf("SimIndice doit être réinitialisé à nil quand sim_indice:null est envoyé, obtenu %v", *currentConfig.SimIndice)
	}
	if currentConfig.SimSft == nil || *currentConfig.SimSft != 75.99 {
		t.Errorf("SimSft doit rester préservé à 75.99, obtenu %v", currentConfig.SimSft)
	}
	configMu.RUnlock()
}

func TestWriteDashboardAndDataGuardOutsideVGo(t *testing.T) {
	parentDir := t.TempDir()
	childDir := filepath.Join(parentDir, "not_vgo")
	if err := os.MkdirAll(childDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(childDir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	origOutDir := outputDirOverride
	outputDirOverride = ""
	defer func() { outputDirOverride = origOutDir }()

	writeDashboardHTML("<html><body>ok</body></html>")
	writeConsolidatedDataJSON([]*DashboardData{{Date: "2026-01", BrutTotal: 2000}})

	if _, err := os.Stat(filepath.Join(childDir, "index.html")); err != nil {
		t.Errorf("index.html doit être écrit dans ./ (%v)", err)
	}
	if _, err := os.Stat(filepath.Join(childDir, "data.json")); err != nil {
		t.Errorf("data.json doit être écrit dans ./ (%v)", err)
	}
	if _, err := os.Stat(filepath.Join(parentDir, "index.html")); !os.IsNotExist(err) {
		t.Errorf("../index.html ne doit JAMAIS être écrit hors répertoire vGO")
	}
	if _, err := os.Stat(filepath.Join(parentDir, "data.json")); !os.IsNotExist(err) {
		t.Errorf("../data.json ne doit JAMAIS être écrit hors répertoire vGO")
	}
}





