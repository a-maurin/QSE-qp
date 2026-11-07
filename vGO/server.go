/*
 * Copyright (C) 2026 Maurin Aguirre
 * Preservation of Author Attribution and Legal Notices:
 * QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3
 */

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed template.html
var htmlTemplate string

var (
	ipcData = map[string]float64{
		"2024-01": 97.78, "2024-02": 98.61, "2024-03": 98.82, "2024-04": 99.33,
		"2024-05": 99.36, "2024-06": 99.43, "2024-07": 99.62, "2024-08": 100.16,
		"2024-09": 98.90, "2024-10": 99.18, "2024-11": 99.03, "2024-12": 99.22,
		"2025-01": 99.32, "2025-02": 99.33, "2025-03": 99.52, "2025-04": 100.09,
		"2025-05": 99.96, "2025-06": 100.35, "2025-07": 100.56, "2025-08": 100.99,
		"2025-09": 99.99, "2025-10": 100.06, "2025-11": 99.87, "2025-12": 99.95,
		"2026-01": 99.57, "2026-02": 100.20, "2026-03": 101.18, "2026-04": 102.24,
		"2026-05": 102.37, "2026-06": 102.17,
	}

	cachedRawData    []*DashboardData
	currentOverrides SimulationOverrides
	currentConfig    AppConfig
	configMu         sync.RWMutex
	globalCache      *AppCache
	pdftotextPath    string
	activePdfDir     string
)

func deepCopyData(src []*DashboardData) []*DashboardData {
	dst := make([]*DashboardData, len(src))
	for i, v := range src {
		itemCopy := *v
		dst[i] = &itemCopy
	}
	return dst
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("Impossible d'ouvrir le navigateur automatiquement : %v", err)
	}
}

func fetchIPCFromINSEE(seriesID string) map[string]float64 {
	url := fmt.Sprintf("https://bdm.insee.fr/series/sdmx/data/SERIES_BDM/%s", seriesID)
	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	res := make(map[string]float64)
	decoder := xml.NewDecoder(bytes.NewReader(body))
	for {
		t, err := decoder.Token()
		if err != nil {
			break
		}
		switch se := t.(type) {
		case xml.StartElement:
			if se.Name.Local == "Obs" {
				var obs struct {
					TimePeriod    string `xml:"TIME_PERIOD,attr"`
					ObsValueAttr  string `xml:"OBS_VALUE,attr"`
					ObsDimensions []struct {
						ID    string `xml:"id,attr"`
						Value string `xml:"value,attr"`
					} `xml:"ObsDimension"`
					ObsValue *struct {
						Value string `xml:"value,attr"`
					} `xml:"ObsValue"`
				}
				_ = decoder.DecodeElement(&obs, &se)
				timePeriod := obs.TimePeriod
				obsValue := obs.ObsValueAttr

				if timePeriod == "" || obsValue == "" {
					for _, dim := range obs.ObsDimensions {
						if timePeriod == "" {
							if dim.Value != "" {
								timePeriod = dim.Value
							} else {
								timePeriod = dim.ID
							}
						}
					}
					if obs.ObsValue != nil {
						obsValue = obs.ObsValue.Value
					}
				}

				if len(timePeriod) == 7 && strings.Contains(timePeriod, "-") {
					if val, err := strconv.ParseFloat(obsValue, 64); err == nil {
						res[timePeriod] = val
					}
				}
			}
		}
	}
	return res
}

func updateIPC(cache *AppCache) {
	dynIpc := fetchIPCFromINSEE("011814056")
	if dynIpc != nil && len(dynIpc) > 0 {
		for k, v := range dynIpc {
			ipcData[k] = v
			if cache != nil {
				cache.InseeIPC[k] = v
			}
		}
		log.Printf("Données IPC mises à jour depuis l'INSEE : %d valeurs", len(dynIpc))
	} else if cache != nil && len(cache.InseeIPC) > 0 {
		for k, v := range cache.InseeIPC {
			ipcData[k] = v
		}
		log.Printf("Données IPC chargées depuis le cache local : %d valeurs", len(cache.InseeIPC))
	}
}

func recalculateAllData(src []*DashboardData, config AppConfig, overrides SimulationOverrides) []*DashboardData {
	allData := deepCopyData(src)
	if len(allData) == 0 {
		return allData
	}

	gradeTarget := config.TeGradeCible
	if gradeTarget == "" || gradeTarget == "TE" {
		gradeTarget = "B1"
	}
	ciaAnnuel := CalculerCiaAnnuel(config.TeCiaMode, config.TeCiaNiveauPoste, config.TeCiaNiveauPerf, config.TeCiaAnnuel)
	ciaMensuel := ciaAnnuel / 12.0

	// 1. Recalculer TE sur toute la période pour cohérence de la courbe comparative
	for _, d := range allData {
		if d.TraitementBrut > 0 && d.PointIndice > 0 {
			inmQSE := int(math.Round(d.TraitementBrut / d.PointIndice))
			cible, ok := lookupTEConfig(gradeTarget, inmQSE)
			var tibTE, baseIfseTE, complTE float64
			if ok {
				tibTE = float64(cible.InmTE) * d.PointIndice
				switch config.TeGroupeCible {
				case 1:
					baseIfseTE = cible.IfseG1
				case 2:
					baseIfseTE = cible.IfseG2
				default:
					baseIfseTE = cible.IfseG3
				}
				switch strings.ToUpper(config.TeComplement) {
				case "IDF":
					complTE = cible.ComplIDF
				case "BMI":
					complTE = cible.ComplBMI
				default:
					complTE = 0.0
				}
			} else {
				tibTE = d.TraitementBrut
				baseIfseTE = 1122.96
			}

			primesTE := baseIfseTE + complTE + ciaMensuel
			sftTE := 0.0
			if !config.ExclureSft {
				sftTE = d.Sft
			}
			resTE := CalculerNetTE(tibTE, primesTE, sftTE, 0.0)

			d.SimulatedNetTE = round(resTE.NetAPayer)
			d.SimulatedBrutBaseTE = round(tibTE)
			d.SimulatedIndemnitaireTE = round(primesTE)
			d.SimulatedIfseTE = round(baseIfseTE)
			d.SimulatedComplTE = round(complTE)
			d.SimulatedCiaTE = round(ciaMensuel)
		}
	}

	// 2. Application des simulations QSE sur le dernier mois
	last := allData[len(allData)-1]
	oldNetPaye := last.NetPaye
	oldSftNet := 0.0
	if config.ExclureSft {
		oldSftNet = last.Sft * (1.0 - (TauxCSGDeductible+TauxCSGNonDeductible+TauxCRDS)*AbattementFraisPro)
	}

	oldTIB := last.TraitementBrut
	oldPrimes := last.IsrFixe + last.IsrResultats + last.Primes
	oldSFT := last.Sft

	if overrides.Indice != nil && *overrides.Indice > 0 {
		last.TraitementBrut = *overrides.Indice * last.PointIndice
	}
	if overrides.Sft != nil {
		last.Sft = *overrides.Sft
	}
	if overrides.Isr != nil {
		last.IsrFixe = *overrides.Isr
	}

	newTotalPrimes := last.IsrFixe + last.IsrResultats + last.Primes
	last.BrutTotal = round(last.TraitementBrut + last.Sft + newTotalPrimes)

	oldResQSE := CalculerNetQSE(oldTIB, oldPrimes, oldSFT)
	newResQSE := CalculerNetQSE(last.TraitementBrut, newTotalPrimes, last.Sft)
	deltaNet := newResQSE.NetAPayer - oldResQSE.NetAPayer

	oldNetAvantImpot := last.NetAvantImpot
	baseNetAvant := oldNetAvantImpot
	if baseNetAvant <= 0 {
		baseNetAvant = oldNetPaye
	}
	last.NetAvantImpot = baseNetAvant + deltaNet
	if last.NetSocial > 0 {
		last.NetSocial = last.NetSocial + deltaNet
	} else {
		last.NetSocial = last.NetAvantImpot
	}
	last.SimulatedNetQSE = round(newResQSE.NetAPayer)

	if overrides.TauxPas != nil {
		last.ImpotSource = last.NetAvantImpot * (*overrides.TauxPas / 100.0)
	} else if oldNetAvantImpot > 0 {
		taux := last.ImpotSource / oldNetAvantImpot
		last.ImpotSource = last.NetAvantImpot * taux
	}

	last.NetPaye = last.NetAvantImpot - last.ImpotSource

	newSftNet := 0.0
	if config.ExclureSft {
		newSftNet = last.Sft * (1.0 - (TauxCSGDeductible+TauxCSGNonDeductible+TauxCRDS)*AbattementFraisPro)
	}

	last.NetRecurrent = last.NetRecurrent + (last.NetPaye - oldNetPaye) - (newSftNet - oldSftNet)

	// Recalcul TE du dernier mois avec nouvel indice simulé
	inmQSE := int(math.Round(last.TraitementBrut / last.PointIndice))
	cible, ok := lookupTEConfig(gradeTarget, inmQSE)
	var tibTE, baseIfseTE, complTE float64
	if ok {
		tibTE = float64(cible.InmTE) * last.PointIndice
		switch config.TeGroupeCible {
		case 1:
			baseIfseTE = cible.IfseG1
		case 2:
			baseIfseTE = cible.IfseG2
		default:
			baseIfseTE = cible.IfseG3
		}
		switch strings.ToUpper(config.TeComplement) {
		case "IDF":
			complTE = cible.ComplIDF
		case "BMI":
			complTE = cible.ComplBMI
		default:
			complTE = 0.0
		}
	} else {
		tibTE = last.TraitementBrut
		baseIfseTE = 1122.96
	}

	primesTE := baseIfseTE + complTE + ciaMensuel
	sftTE := 0.0
	if !config.ExclureSft {
		sftTE = last.Sft
	}
	resTE := CalculerNetTE(tibTE, primesTE, sftTE, 0.0)

	last.SimulatedNetTE = round(resTE.NetAPayer)
	last.SimulatedBrutBaseTE = round(tibTE)
	last.SimulatedIndemnitaireTE = round(primesTE)
	last.SimulatedIfseTE = round(baseIfseTE)
	last.SimulatedComplTE = round(complTE)
	last.SimulatedCiaTE = round(ciaMensuel)

	last.BrutTotal = round(last.BrutTotal)
	last.NetAvantImpot = round(last.NetAvantImpot)
	last.NetSocial = round(last.NetSocial)
	last.ImpotSource = round(last.ImpotSource)
	last.NetPaye = round(last.NetPaye)
	last.NetRecurrent = round(last.NetRecurrent)

	if overrides.Indice != nil || overrides.Sft != nil || overrides.Isr != nil || overrides.TauxPas != nil {
		last.NoteCorrection = "Valeurs simulées (Paramétrage)."
	}

	return allData
}

func generateHTML(config AppConfig, overrides SimulationOverrides) string {
	allData := recalculateAllData(cachedRawData, config, overrides)

	jsonData, err := json.MarshalIndent(allData, "", "  ")
	if err != nil {
		log.Fatalf("Erreur sérialisation JSON: %v", err)
	}

	newJsonStr := string(jsonData)
	if newJsonStr == "null" || len(allData) == 0 {
		newJsonStr = ""
	} else if len(newJsonStr) >= 2 {
		newJsonStr = newJsonStr[1 : len(newJsonStr)-1]
	}
	newJsonStr = strings.ReplaceAll(newJsonStr, "\n", "\n    ")

	grilleJsonData, _ := json.Marshal(grilleTE)
	grilleJsonStr := string(grilleJsonData)

	readmePath := "../README.md"
	if _, err := os.Stat(readmePath); os.IsNotExist(err) {
		readmePath = "README.md"
	}
	readmeContent := ""
	if b, err := os.ReadFile(readmePath); err == nil {
		readmeContent = string(b)
		readmeContent = strings.ReplaceAll(readmeContent, "\\", "\\\\")
		readmeContent = strings.ReplaceAll(readmeContent, "`", "\\`")
	}

	reFormatter := regexp.MustCompile(`\{\s*\{\s*([A-Z_]+)\s*\}\s*\}`)
	cleanTemplate := reFormatter.ReplaceAllString(htmlTemplate, "{{$1}}")

	updatedHtml := strings.Replace(cleanTemplate, "{{RAW_DATA}}", "\n    "+newJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{GRILLE_TE_JSON}}", grilleJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{README_CONTENT}}", readmeContent, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{TE_GRADE_CIBLE}}", config.TeGradeCible, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{TE_GROUPE_CIBLE}}", strconv.Itoa(config.TeGroupeCible), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{TE_COMPLEMENT}}", config.TeComplement, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{TE_CIA_MODE}}", config.TeCiaMode, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{TE_CIA_NIVEAU_POSTE}}", config.TeCiaNiveauPoste, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{TE_CIA_NIVEAU_PERF}}", strconv.Itoa(config.TeCiaNiveauPerf), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{TE_TAUX_NET}}", fmt.Sprintf("%.4f", config.TeTauxNet), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{TE_CIA_ANNUEL}}", fmt.Sprintf("%.2f", config.TeCiaAnnuel), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{EXCLURE_SFT}}", strconv.FormatBool(config.ExclureSft), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{ETABLISSEMENT}}", config.Etablissement, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{CATEGORIE_QSE}}", config.CategorieQSE, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{REFORME_HAUSSE_SOCLE}}", fmt.Sprintf("%.2f", config.ReformeHausseSocle), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{REFORME_HAUSSE_VARIABLE}}", fmt.Sprintf("%.2f", config.ReformeHausseVariable), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{REFORME_PRIME_RISQUE}}", strconv.FormatBool(config.ReformePrimeRisque), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{REFORME_MODULATION}}", fmt.Sprintf("%.2f", config.ReformeModulation), 1)

	simIndiceStr := ""
	if overrides.Indice != nil {
		simIndiceStr = fmt.Sprintf("%.0f", *overrides.Indice)
	} else if config.SimIndice != nil {
		simIndiceStr = fmt.Sprintf("%.0f", *config.SimIndice)
	}
	simSftStr := ""
	if overrides.Sft != nil {
		simSftStr = fmt.Sprintf("%.2f", *overrides.Sft)
	} else if config.SimSft != nil {
		simSftStr = fmt.Sprintf("%.2f", *config.SimSft)
	}
	simIsrStr := ""
	if overrides.Isr != nil {
		simIsrStr = fmt.Sprintf("%.2f", *overrides.Isr)
	} else if config.SimIsr != nil {
		simIsrStr = fmt.Sprintf("%.2f", *config.SimIsr)
	}
	simTauxPasStr := ""
	if overrides.TauxPas != nil {
		simTauxPasStr = fmt.Sprintf("%.2f", *overrides.TauxPas)
	} else if config.SimTauxPas != nil {
		simTauxPasStr = fmt.Sprintf("%.2f", *config.SimTauxPas)
	}

	updatedHtml = strings.Replace(updatedHtml, "{{SIM_INDICE}}", simIndiceStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{SIM_SFT}}", simSftStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{SIM_ISR}}", simIsrStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{SIM_TAUX_PAS}}", simTauxPasStr, 1)

	return updatedHtml
}

func loadAllPDFs(pdfDir string, config AppConfig) []*DashboardData {
	files, err := os.ReadDir(pdfDir)
	if err != nil {
		log.Printf("Erreur lecture dossier pdf %s: %v", pdfDir, err)
		return nil
	}

	latestFiles := make(map[string]string)
	latestTimes := make(map[string]time.Time)

	for _, f := range files {
		if !f.IsDir() {
			matched, _ := filepath.Match("[0-9][0-9][0-9][0-9]_[0-9][0-9]_*.pdf", f.Name())
			if matched {
				prefix := f.Name()[:7]
				filePath := filepath.Join(pdfDir, f.Name())
				info, err := f.Info()
				if err != nil {
					continue
				}
				if currentLatest, exists := latestTimes[prefix]; !exists || info.ModTime().After(currentLatest) {
					latestTimes[prefix] = info.ModTime()
					latestFiles[prefix] = filePath
				}
			}
		}
	}

	var pdfFiles []string
	for _, path := range latestFiles {
		pdfFiles = append(pdfFiles, path)
	}
	sort.Strings(pdfFiles)

	log.Printf("Bulletins PDF retenus dans '%s' : %d", pdfDir, len(pdfFiles))

	var allData []*DashboardData
	for i, pdf := range pdfFiles {
		res := parsePDF(pdf, config, globalCache, pdftotextPath)
		if res != nil {
			allData = append(allData, res)
			log.Printf("[%02d/%02d] 📄 %s -> Brut: %.2f € | Net Payé: %.2f €", i+1, len(pdfFiles), res.MonthYear, res.TraitementBrut, res.NetPaye)
		} else {
			log.Printf("[%02d/%02d] ❌ Échec extraction sur %s", i+1, len(pdfFiles), filepath.Base(pdf))
		}
	}
	saveCache(globalCache, resolveCachePath())
	return allData
}

func resolvePdfDir() string {
	candidates := []string{"../fichiers_sources", "fichiers_sources"}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	_ = os.MkdirAll("../fichiers_sources", 0755)
	return "../fichiers_sources"
}

func main() {
	logFile, err := os.OpenFile("qse-qp_debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		defer logFile.Close()
		multiWriter := io.MultiWriter(os.Stdout, logFile)
		log.SetOutput(multiWriter)
	}
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Println("=== Démarrage de QSE-qp (multiplateforme Windows / Linux) ===")

	if err := loadGrilleTE(); err != nil {
		log.Fatalf("ERREUR CRITIQUE: %v", err)
	}

	var cleanupPoppler func()
	pdftotextPath, cleanupPoppler, err = getPdfToTextPath()
	if err != nil {
		log.Printf("AVERTISSEMENT: %v (seul le cache existant sera exploité)", err)
	} else {
		log.Printf("Moteur PDF opérationnel : %s", pdftotextPath)
		defer cleanupPoppler()
	}

	globalCache = loadCache(resolveCachePath())
	updateIPC(globalCache)

	configMu.Lock()
	currentConfig = readConfig()
	currentOverrides = SimulationOverrides{
		Indice:  currentConfig.SimIndice,
		Sft:     currentConfig.SimSft,
		Isr:     currentConfig.SimIsr,
		TauxPas: currentConfig.SimTauxPas,
	}
	configMu.Unlock()

	activePdfDir = resolvePdfDir()
	importPDFs(activePdfDir, currentConfig)

	cachedRawData = loadAllPDFs(activePdfDir, currentConfig)

	configMu.RLock()
	initialHTML := generateHTML(currentConfig, currentOverrides)
	configMu.RUnlock()

	_ = os.WriteFile("../index.html", []byte(initialHTML), 0644)
	_ = os.WriteFile("index.html", []byte(initialHTML), 0644)
	log.Printf("✅ Fichiers index.html mis à jour.")

	for _, a := range os.Args[1:] {
		if a == "--batch" || a == "--no-server" {
			log.Printf("Mode batch : génération terminée.")
			return
		}
	}

	mux := setupRouter()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("Erreur création serveur HTTP: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d", port)

	log.Printf("Dashboard prêt (%d bulletins). Serveur actif sur %s", len(cachedRawData), url)
	openBrowser(url)

	if err := http.Serve(listener, mux); err != nil {
		log.Fatalf("Erreur serveur HTTP: %v", err)
	}
}

func setupRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		configMu.RLock()
		cfg := currentConfig
		ovr := currentOverrides
		configMu.RUnlock()

		html := generateHTML(cfg, ovr)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(html))
	})

	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		configMu.RLock()
		defer configMu.RUnlock()

		data := map[string]interface{}{
			"config":    currentConfig,
			"overrides": currentOverrides,
			"rawData":   cachedRawData,
			"grilleTE":  grilleTE,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(data)
	})

	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		var newCfg struct {
			Etablissement      *string  `json:"etablissement"`
			CategorieQSE       *string  `json:"categorie_qse"`
			Grade              *string  `json:"grade"`
			Groupe             *int     `json:"groupe"`
			Zone               *string  `json:"zone"`
			CiaMode            *string  `json:"cia_mode"`
			CiaPoste           *string  `json:"cia_poste"`
			CiaPerf            *int     `json:"cia_perf"`
			CiaCustom          *float64 `json:"cia_custom"`
			ReformeHausseSocle *float64 `json:"reforme_hausse_socle"`
			ReformeHausseVar   *float64 `json:"reforme_hausse_var"`
			ReformePrimeRisque *bool    `json:"reforme_prime_risque"`
			ReformeModulation  *float64 `json:"reforme_modulation"`
			SimIndice          *float64 `json:"sim_indice"`
			SimSft             *float64 `json:"sim_sft"`
			SimIsr             *float64 `json:"sim_isr"`
			SimTauxPas          *float64 `json:"sim_taux_pas"`
			ClearOverrides      *bool    `json:"clear_overrides"`
			CorrectionDate      *string  `json:"correction_date"`
			CorrectionNetPaye   *float64 `json:"correction_net_paye"`
			CorrectionNetSocial *float64 `json:"correction_net_social"`
			CorrectionNetAvant  *float64 `json:"correction_net_avant"`
			CorrectionComment   *string  `json:"correction_comment"`
			DeleteCorrection    *bool    `json:"delete_correction"`
		}

		if err := json.NewDecoder(r.Body).Decode(&newCfg); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		configMu.Lock()
		cfg := currentConfig
		if newCfg.Etablissement != nil {
			cfg.Etablissement = *newCfg.Etablissement
		}
		if newCfg.CategorieQSE != nil {
			cfg.CategorieQSE = *newCfg.CategorieQSE
		}
		if newCfg.Grade != nil {
			cfg.TeGradeCible = *newCfg.Grade
		}
		if newCfg.Groupe != nil {
			cfg.TeGroupeCible = *newCfg.Groupe
		}
		if newCfg.Zone != nil {
			cfg.TeComplement = *newCfg.Zone
		}
		if newCfg.CiaMode != nil {
			cfg.TeCiaMode = *newCfg.CiaMode
		}
		if newCfg.CiaPoste != nil {
			cfg.TeCiaNiveauPoste = *newCfg.CiaPoste
		}
		if newCfg.CiaPerf != nil {
			cfg.TeCiaNiveauPerf = *newCfg.CiaPerf
		}
		if newCfg.CiaCustom != nil {
			cfg.TeCiaAnnuel = *newCfg.CiaCustom
		}
		if newCfg.ReformePrimeRisque != nil {
			cfg.ReformePrimeRisque = *newCfg.ReformePrimeRisque
		}
		if newCfg.ReformeModulation != nil {
			cfg.ReformeModulation = *newCfg.ReformeModulation
		}

		if newCfg.ReformeHausseSocle != nil {
			cfg.ReformeHausseSocle = *newCfg.ReformeHausseSocle
		} else {
			s, _, _, _ := CalculerReformeHausses(cfg.Etablissement, cfg.CategorieQSE, cfg.ReformePrimeRisque, cfg.ReformeModulation)
			cfg.ReformeHausseSocle = s
		}
		if newCfg.ReformeHausseVar != nil {
			cfg.ReformeHausseVariable = *newCfg.ReformeHausseVar
		} else {
			_, v, _, _ := CalculerReformeHausses(cfg.Etablissement, cfg.CategorieQSE, cfg.ReformePrimeRisque, cfg.ReformeModulation)
			cfg.ReformeHausseVariable = v
		}

		if newCfg.ClearOverrides != nil && *newCfg.ClearOverrides {
			cfg.SimIndice = nil
			cfg.SimSft = nil
			cfg.SimIsr = nil
			cfg.SimTauxPas = nil
			currentOverrides = SimulationOverrides{}
		} else if newCfg.CorrectionDate == nil || *newCfg.CorrectionDate == "" {
			if newCfg.SimIndice != nil && *newCfg.SimIndice <= 0 {
				newCfg.SimIndice = nil
			}
			if newCfg.SimSft != nil && *newCfg.SimSft < 0 {
				newCfg.SimSft = nil
			}
			if newCfg.SimIsr != nil && *newCfg.SimIsr < 0 {
				newCfg.SimIsr = nil
			}
			if newCfg.SimTauxPas != nil && *newCfg.SimTauxPas < 0 {
				newCfg.SimTauxPas = nil
			}
			cfg.SimIndice = newCfg.SimIndice
			cfg.SimSft = newCfg.SimSft
			cfg.SimIsr = newCfg.SimIsr
			cfg.SimTauxPas = newCfg.SimTauxPas
			currentOverrides = SimulationOverrides{
				Indice:  cfg.SimIndice,
				Sft:     cfg.SimSft,
				Isr:     cfg.SimIsr,
				TauxPas: cfg.SimTauxPas,
			}
		}

		if newCfg.CorrectionDate != nil && *newCfg.CorrectionDate != "" {
			dateKey := *newCfg.CorrectionDate
			if newCfg.DeleteCorrection != nil && *newCfg.DeleteCorrection {
				delete(cfg.Corrections, dateKey)
			} else {
				comment := ""
				if newCfg.CorrectionComment != nil {
					comment = *newCfg.CorrectionComment
				}
				if cfg.Corrections == nil {
					cfg.Corrections = make(map[string]ManualCorrection)
				}
				cfg.Corrections[dateKey] = ManualCorrection{
					NetPaye:       newCfg.CorrectionNetPaye,
					NetSocial:     newCfg.CorrectionNetSocial,
					NetAvantImpot: newCfg.CorrectionNetAvant,
					Comment:       comment,
				}
			}
			for _, d := range cachedRawData {
				if d.Date == dateKey {
					if newCfg.DeleteCorrection != nil && *newCfg.DeleteCorrection {
						d.NoteCorrection = ""
					} else {
						if newCfg.CorrectionNetPaye != nil {
							d.NetPaye = *newCfg.CorrectionNetPaye
						}
						if newCfg.CorrectionNetSocial != nil {
							d.NetSocial = *newCfg.CorrectionNetSocial
						}
						if newCfg.CorrectionNetAvant != nil {
							d.NetAvantImpot = *newCfg.CorrectionNetAvant
						}
						if newCfg.CorrectionComment != nil {
							d.NoteCorrection = *newCfg.CorrectionComment
						}
					}
					break
				}
			}
		}

		_ = saveConfig(cfg)
		currentConfig = cfg

		syncHTML := generateHTML(cfg, currentOverrides)
		_ = os.WriteFile("../index.html", []byte(syncHTML), 0644)
		_ = os.WriteFile("index.html", []byte(syncHTML), 0644)

		configMu.Unlock()
		logAudit("Mise à jour des paramètres Salarié & Réforme QSE")

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("/api/recalculate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		var overrides SimulationOverrides
		if err := json.NewDecoder(r.Body).Decode(&overrides); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		configMu.Lock()
		currentOverrides = overrides
		configMu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("/api/reload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		configMu.Lock()
		cfg := currentConfig
		ovr := currentOverrides
		imported := importPDFs(activePdfDir, cfg)
		cachedRawData = loadAllPDFs(activePdfDir, cfg)

		syncHTML := generateHTML(cfg, ovr)
		_ = os.WriteFile("../index.html", []byte(syncHTML), 0644)
		_ = os.WriteFile("index.html", []byte(syncHTML), 0644)
		configMu.Unlock()

		log.Printf("Rechargement des bulletins : %d nouveau(x) importé(s), %d total.", imported, len(cachedRawData))

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":   "ok",
			"imported": imported,
			"total":    len(cachedRawData),
			"rawData":  cachedRawData,
		})
	})

	mux.HandleFunc("/api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"shutting down"}`))
		go func() {
			time.Sleep(400 * time.Millisecond)
			os.Exit(0)
		}()
	})

	return mux
}
