package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
		ExclureSft:        true,
		AjusterAcompte:    true,
		SimIndice:         &simIndice,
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
		Files: map[string]PDFCacheEntry{
			"test.pdf": {
				Size:    1024,
				ModTime: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
				Text:    "EXTRAIT TEST",
			},
		},
		InseeIPC: map[string]float64{
			"2026-01": 105.5,
		},
	}

	saveCache(cache, tmpCache)
	loaded := loadCache(tmpCache)

	if loaded == nil || len(loaded.Files) != 1 {
		t.Fatalf("Cache non rechargé correctement")
	}
	if loaded.Files["test.pdf"].Text != "EXTRAIT TEST" {
		t.Errorf("Texte attendu 'EXTRAIT TEST', obtenu '%s'", loaded.Files["test.pdf"].Text)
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
	cache := &AppCache{Files: map[string]PDFCacheEntry{}}

	// Bulletin 1 : janvier 2025 avec forfait télétravail 14.40 € (exonéré 1:1)
	fJan := filepath.Join(tmpDir, "2025_01_BP_janvier.pdf")
	_ = os.WriteFile(fJan, []byte("dummy"), 0644)
	infoJan, _ := os.Stat(fJan)
	cache.Files[filepath.Base(fJan)] = PDFCacheEntry{
		Size:    infoJan.Size(),
		ModTime: infoJan.ModTime(),
		Text: `
101000 TRAITEMENT BRUT 2 028,18
104000 SUPP FAMILIAL TRAITEMENT 77,71
200042 FORFAIT TELETRAVAIL 14,40
202468 I.S.R. PART FIXE 456,67
011100 NET A PAYER AVANT IMPOT 2 076,10
011300 MONTANT NET SOCIAL 2 076,10
558000 IMPOT SUR LE REVENU 50,00
NET À PAYER 2 026,10
`,
	}

	// Bulletin 2 : juin 2025 avec ISR part résultats 400.00 € (321.48 € net réel)
	fJuin := filepath.Join(tmpDir, "2025_06_BP_juin.pdf")
	_ = os.WriteFile(fJuin, []byte("dummy"), 0644)
	infoJuin, _ := os.Stat(fJuin)
	cache.Files[filepath.Base(fJuin)] = PDFCacheEntry{
		Size:    infoJuin.Size(),
		ModTime: infoJuin.ModTime(),
		Text: `
101000 TRAITEMENT BRUT 2 028,18
104000 SUPP FAMILIAL TRAITEMENT 77,71
202468 I.S.R. PART FIXE 456,67
202470 I.S.R. PART RESULTATS 400,00
011100 NET A PAYER AVANT IMPOT 2 383,18
011300 MONTANT NET SOCIAL 2 383,18
558000 IMPOT SUR LE REVENU 60,00
NET À PAYER 2 323,18
`,
	}

	// Bulletin 3 : août 2025 avec vacation formation 540.00 € (434.00 € net réel)
	fAout := filepath.Join(tmpDir, "2025_08_BP_aout.pdf")
	_ = os.WriteFile(fAout, []byte("dummy"), 0644)
	infoAout, _ := os.Stat(fAout)
	cache.Files[filepath.Base(fAout)] = PDFCacheEntry{
		Size:    infoAout.Size(),
		ModTime: infoAout.ModTime(),
		Text: `
101000 TRAITEMENT BRUT 2 028,18
104000 SUPP FAMILIAL TRAITEMENT 77,71
201670 REM. ACT. FORM. RECRUT. 540,00
202468 I.S.R. PART FIXE 456,67
011100 NET A PAYER AVANT IMPOT 2 495,70
011300 MONTANT NET SOCIAL 2 495,70
558000 IMPOT SUR LE REVENU 60,00
NET À PAYER 2 435,70
`,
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

	// 3. Test POST /api/recalculate
	recalcPayload := `{"indice": 460.0}`
	respRecalc, err := http.Post(ts.URL+"/api/recalculate", "application/json", strings.NewReader(recalcPayload))
	if err != nil {
		t.Fatalf("Erreur requête POST /api/recalculate: %v", err)
	}
	if respRecalc.StatusCode != http.StatusOK {
		t.Errorf("POST /api/recalculate statut attendu 200, obtenu %d", respRecalc.StatusCode)
	}
	respRecalc.Body.Close()

	// 4. Test POST /api/config
	cfgPayload := `{"categorie_qse": "B1", "grade": "B1", "sim_indice": 460.0}`
	respCfg, err := http.Post(ts.URL+"/api/config", "application/json", strings.NewReader(cfgPayload))
	if err != nil {
		t.Fatalf("Erreur requête POST /api/config: %v", err)
	}
	if respCfg.StatusCode != http.StatusOK {
		t.Errorf("POST /api/config statut attendu 200, obtenu %d", respCfg.StatusCode)
	}
	respCfg.Body.Close()
}




