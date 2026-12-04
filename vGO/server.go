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
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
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

//go:embed assets/chart.umd.min.js
var embeddedChartJS string

//go:embed assets/marked.min.js
var embeddedMarkedJS string

//go:embed assets/payroll.js
var embeddedPayrollJS string

var (
	ipcData = map[string]float64{
		"2024-01": 97.78, "2024-02": 98.61, "2024-03": 98.82, "2024-04": 99.33,
		"2024-05": 99.36, "2024-06": 99.43, "2024-07": 99.62, "2024-08": 100.16,
		"2024-09": 98.90, "2024-10": 99.18, "2024-11": 99.03, "2024-12": 99.22,
		"2025-01": 99.32, "2025-02": 99.33, "2025-03": 99.52, "2025-04": 100.09,
		"2025-05": 99.96, "2025-06": 100.35, "2025-07": 100.56, "2025-08": 100.99,
		"2025-09": 99.99, "2025-10": 100.06, "2025-11": 99.87, "2025-12": 99.95,
		"2026-01": 99.57, "2026-02": 100.20, "2026-03": 101.18, "2026-04": 102.24,
		"2026-05": 102.37, "2026-06": 102.09, "2026-07": 102.67, "2026-08": 103.35,
		"2026-09": 103.07, "2026-10": 103.46,
	}

	inseeBaseURL = "https://bdm.insee.fr/series/sdmx/data/SERIES_BDM/"

	cachedRawData    []*DashboardData
	currentOverrides SimulationOverrides
	currentConfig    AppConfig
	configMu         sync.RWMutex
	globalCache      *AppCache
	pdftotextPath     string
	activePdfDir      string
	outputDirOverride string
	csrfMu            sync.Mutex
	sessionCSRFToken  string

	templatePlaceholderRegex = regexp.MustCompile(`\{\s*\{\s*([A-Z0-9_]+)\s*\}\s*\}`)
)

type optionalFloat64 struct {
	Set   bool
	Value *float64
}

func (o *optionalFloat64) UnmarshalJSON(data []byte) error {
	o.Set = true
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		o.Value = nil
		return nil
	}
	var v float64
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}

func isRunningFromVGoDir() bool {
	wd, err := os.Getwd()
	if err != nil {
		return false
	}
	return filepath.Base(wd) == "vGO"
}

func ensureCSRFToken() string {
	csrfMu.Lock()
	defer csrfMu.Unlock()
	if sessionCSRFToken == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			sessionCSRFToken = fmt.Sprintf("fallback-%d", time.Now().UnixNano())
		} else {
			sessionCSRFToken = hex.EncodeToString(buf)
		}
	}
	return sessionCSRFToken
}

func marshalSafeJS(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	s := string(b)
	s = strings.ReplaceAll(s, "</", "<\\/")
	s = strings.ReplaceAll(s, "\u2028", "\\u2028")
	s = strings.ReplaceAll(s, "\u2029", "\\u2029")
	return s, nil
}

func escapeInlineScript(js string) string {
	js = strings.ReplaceAll(js, "</script", "<\\/script")
	js = strings.ReplaceAll(js, "</SCRIPT", "<\\/SCRIPT")
	return js
}

func requireLocalPOST(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		if !strings.HasPrefix(origin, "http://127.0.0.1:") && !strings.HasPrefix(origin, "http://localhost:") {
			http.Error(w, "Forbidden Origin", http.StatusForbidden)
			return false
		}
	}
	expected := ensureCSRFToken()
	provided := r.Header.Get("X-QSE-Token")
	if len(provided) != len(expected) || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		http.Error(w, "Forbidden CSRF Token", http.StatusForbidden)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	return true
}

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
	url := fmt.Sprintf("%s%s", inseeBaseURL, seriesID)
	client := &http.Client{Timeout: 4 * time.Second}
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

	if resp.StatusCode != http.StatusOK {
		log.Printf("Réponse HTTP INSEE inattendue (%d) pour la série %s", resp.StatusCode, seriesID)
		return nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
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
		if cache != nil {
			saveCache(cache, resolveCachePath())
		}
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

	NormalizeConfig(&config)

	// 1. Recalculer le volet contractuel (quotité mensuelle, SFT, mutuelle, corrections) et le comparatif titulaire (jamais de contamination par SIM_INDICE)
	var prevTraitementBrut, prevQuotite float64
	var prevInm int
	for _, d := range allData {
		annee := extractYear(d.Date)
		bareme := GetBaremeSocial(annee)
		quotiteMois := ResolveQuotiteMois(d.QuotiteDetectee, config)
		d.QuotiteAppliquee = quotiteMois
		tauxRem := TauxRemunerationQuotite(quotiteMois)
		cfgMois := config
		cfgMois.Quotite = quotiteMois

		if d.OrigCaptured {
			d.NetPaye = d.OrigNetPaye
			d.NetSocial = d.OrigNetSocial
			d.NetAvantImpot = d.OrigNetAvantImpot
			d.NoteCorrection = ""
			if corr, ok := config.Corrections[d.Date]; ok {
				if corr.NetPaye != nil {
					d.NetPaye = *corr.NetPaye
				}
				if corr.NetSocial != nil {
					d.NetSocial = *corr.NetSocial
				}
				if corr.NetAvantImpot != nil {
					d.NetAvantImpot = *corr.NetAvantImpot
				}
				d.NoteCorrection = corr.Comment
			}

			sftNet := 0.0
			if config.ExclureSft {
				sftNet = d.Sft * (1.0 - (bareme.TauxCSGDeductible+bareme.TauxCSGNonDeductible+bareme.TauxCRDS)*bareme.AbattementFraisPro)
			}
			primesSoumises := d.OrigPrimesSoumises + d.IndCompCsg
			resQSE := CalculerNetQSEParAnneeEtQuotite(annee, d.TraitementBrut, primesSoumises, d.Sft, quotiteMois)
			resQSEHorsPonctuels := CalculerNetQSEParAnneeEtQuotite(annee, d.TraitementBrut, primesSoumises-d.PrimesPonctuelles, d.Sft, quotiteMois)
			resQSEFixe := CalculerNetQSEParAnneeEtQuotite(annee, d.TraitementBrut, primesSoumises-d.PrimesPonctuelles-d.IsrResultats, d.Sft, quotiteMois)

			ponctuelSoumisNet := 0.0
			if d.PrimesPonctuelles > 0 {
				ponctuelSoumisNet = round(resQSE.NetAPayer - resQSEHorsPonctuels.NetAPayer)
			}
			isrResultatsNet := 0.0
			if d.IsrResultats > 0 {
				isrResultatsNet = round(resQSEHorsPonctuels.NetAPayer - resQSEFixe.NetAPayer)
			}
			mutuelleAdj := 0.0
			if config.NeutraliserMutuelle {
				mutuelleAdj = d.ImpactNetPscAlan
			}
			netRecurrentSym := round(d.NetAvantImpot + mutuelleAdj - sftNet - d.FraisExoneres - ponctuelSoumisNet)
			if netRecurrentSym <= 0 && d.NetPaye > 0 {
				netRecurrentSym = round(d.NetPaye + mutuelleAdj - sftNet)
			}
			netFixeMensuel := round(netRecurrentSym - isrResultatsNet)
			if netFixeMensuel < 0 {
				netFixeMensuel = 0
			}

			d.PrimesPonctuellesNet = round(ponctuelSoumisNet)
			d.IsrResultatsNet = round(isrResultatsNet)
			d.NetRecurrentSymetrique = netRecurrentSym
			d.NetRecurrent = netRecurrentSym
			d.NetFixeMensuel = netFixeMensuel
			d.SimulatedNetQSE = round(resQSE.NetAPayer + d.FraisExoneres)
		} else if corr, ok := config.Corrections[d.Date]; ok {
			if corr.NetPaye != nil {
				d.NetPaye = *corr.NetPaye
			}
			if corr.NetSocial != nil {
				d.NetSocial = *corr.NetSocial
			}
			if corr.NetAvantImpot != nil {
				d.NetAvantImpot = *corr.NetAvantImpot
			}
			d.NoteCorrection = corr.Comment
		}

		if (d.TraitementBrut > 0 && d.PointIndice > 0) || strings.EqualFold(config.ModeComparaison, "ECHELON") {
			pt := d.PointIndice
			if pt <= 0 {
				pt = getPointIndice(d.Date)
			}
			inmQSE := 0
			retenueDetectee := false
			if d.InmEntete >= 300 && d.InmEntete <= 1500 {
				inmQSE = d.InmEntete
			} else if prevInm > 0 && prevTraitementBrut > 0 && math.Abs(quotiteMois-prevQuotite) < 0.01 &&
				d.TraitementBrut > 0 && d.TraitementBrut < prevTraitementBrut*0.95 {
				inmQSE = prevInm
				retenueDetectee = true
				d.NoteAlerte = appendNoteAlerte(d.NoteAlerte, "Retenue sur traitement détectée — INM titulaire maintenu")
			} else if d.TraitementBrut > 0 && pt > 0 && tauxRem > 0 {
				inmQSE = int(math.Round(d.TraitementBrut / (pt * tauxRem)))
			}
			if !retenueDetectee && inmQSE > 0 && d.TraitementBrut > 0 {
				prevInm = inmQSE
				prevTraitementBrut = d.TraitementBrut
				prevQuotite = quotiteMois
			}
			profil, err := ResoudreProfilTitulaire(cfgMois, inmQSE, pt)
			var tibTE, baseIfseTE, complTE, ciaMensuel float64
			if err == nil {
				tibTE = profil.Tib
				baseIfseTE = profil.IfseBase
				complTE = profil.Complement
				ciaMensuel = profil.CiaMensuel
				d.GrilleNonVerifiee = profil.GrilleNonVerifiee
				d.CorpsCible = profil.Corps
				d.GradeCible = profil.Grade
				d.EchelonTitulaire = profil.Echelon
			} else {
				tibTE = d.TraitementBrut
				ciaMensuel = CalculerCiaProfil(cfgMois) / 12.0
			}

			primesTEFixe := baseIfseTE + complTE
			primesTE := primesTEFixe + ciaMensuel
			sftTE := 0.0
			if !config.ExclureSft {
				sftTE = d.Sft
			}
			resTE := CalculerNetTEParAnnee(annee, tibTE, primesTE, sftTE, 0.0)
			resTEFixe := CalculerNetTEParAnnee(annee, tibTE, primesTEFixe, sftTE, 0.0)

			d.SimulatedNetTE = round(resTE.NetAPayer)
			d.SimulatedNetTEFixe = round(resTEFixe.NetAPayer)
			d.SimulatedBrutBaseTE = round(tibTE)
			d.SimulatedIndemnitaireTE = round(primesTE)
			d.SimulatedIfseTE = round(baseIfseTE)
			d.SimulatedComplTE = round(complTE)
			d.SimulatedCiaTE = round(ciaMensuel)
		}
	}

	return allData
}

// computeSimulationProspective isole strictement les overrides de simulation (SIM_INDICE, SIM_SFT, SIM_ISR, SIM_TAUX_PAS)
// dans une structure dédiée sans jamais altérer la série réelle consolidée.
func computeSimulationProspective(realData []*DashboardData, config AppConfig, overrides SimulationOverrides) *SimulationProspective {
	hasOverride := (overrides.Indice != nil && *overrides.Indice > 0) ||
		overrides.Sft != nil ||
		overrides.Isr != nil ||
		overrides.TauxPas != nil

	if len(realData) == 0 || !hasOverride {
		return &SimulationProspective{Active: false, Overrides: overrides}
	}

	NormalizeConfig(&config)
	lastReelCopy := deepCopyData([]*DashboardData{realData[len(realData)-1]})[0]
	projete := deepCopyData([]*DashboardData{realData[len(realData)-1]})[0]
	quotiteMois := ResolveQuotiteMois(projete.QuotiteDetectee, config)
	if projete.QuotiteAppliquee > 0 && config.QuotiteAuto {
		quotiteMois = projete.QuotiteAppliquee
	}
	tauxRem := TauxRemunerationQuotite(quotiteMois)
	cfgMois := config
	cfgMois.Quotite = quotiteMois

	annee := extractYear(projete.Date)
	bareme := GetBaremeSocial(annee)

	inmReel := 0
	if lastReelCopy.InmEntete >= 300 && lastReelCopy.InmEntete <= 1500 {
		inmReel = lastReelCopy.InmEntete
	} else if lastReelCopy.PointIndice > 0 && tauxRem > 0 {
		inmReel = int(math.Round(lastReelCopy.TraitementBrut / (lastReelCopy.PointIndice * tauxRem)))
	}
	echelonTEReel := 0
	if pReel, err := ResoudreProfilTitulaire(cfgMois, inmReel, lastReelCopy.PointIndice); err == nil {
		echelonTEReel = pReel.Echelon
	}

	oldNetPaye := projete.NetPaye
	oldSftNet := 0.0
	if config.ExclureSft {
		oldSftNet = projete.Sft * (1.0 - (bareme.TauxCSGDeductible+bareme.TauxCSGNonDeductible+bareme.TauxCRDS)*bareme.AbattementFraisPro)
	}

	oldTIB := projete.TraitementBrut
	oldPrimesSoumises := projete.IsrFixe + projete.IsrResultats + projete.Primes - projete.FraisExoneres + projete.IndCompCsg
	oldSFT := projete.Sft

	if overrides.Indice != nil && *overrides.Indice > 0 {
		projete.TraitementBrut = round(*overrides.Indice * projete.PointIndice * tauxRem)
	}
	if overrides.Sft != nil {
		projete.Sft = *overrides.Sft
	}
	if overrides.Isr != nil {
		projete.IsrFixe = *overrides.Isr
	}

	newPrimesSoumises := projete.IsrFixe + projete.IsrResultats + projete.Primes - projete.FraisExoneres + projete.IndCompCsg
	projete.BrutTotal = round(projete.TraitementBrut + projete.Sft + newPrimesSoumises + projete.ParticipationPscOptions + projete.FraisExoneres)

	oldResQSE := CalculerNetQSEParAnneeEtQuotite(annee, oldTIB, oldPrimesSoumises, oldSFT, quotiteMois)
	newResQSE := CalculerNetQSEParAnneeEtQuotite(annee, projete.TraitementBrut, newPrimesSoumises, projete.Sft, quotiteMois)
	deltaNet := newResQSE.NetAPayer - oldResQSE.NetAPayer

	oldNetAvantImpot := projete.NetAvantImpot
	baseNetAvant := oldNetAvantImpot
	if baseNetAvant <= 0 {
		baseNetAvant = oldNetPaye
	}
	projete.NetAvantImpot = baseNetAvant + deltaNet
	if projete.NetSocial > 0 {
		projete.NetSocial = projete.NetSocial + deltaNet
	} else {
		projete.NetSocial = projete.NetAvantImpot
	}
	projete.SimulatedNetQSE = round(newResQSE.NetAPayer + projete.FraisExoneres)

	if overrides.TauxPas != nil {
		projete.ImpotSource = projete.NetAvantImpot * (*overrides.TauxPas / 100.0)
	} else if oldNetAvantImpot > 0 {
		taux := projete.ImpotSource / oldNetAvantImpot
		projete.ImpotSource = projete.NetAvantImpot * taux
	}

	projete.NetPaye = projete.NetAvantImpot - projete.ImpotSource

	newSftNet := 0.0
	if config.ExclureSft {
		newSftNet = projete.Sft * (1.0 - (bareme.TauxCSGDeductible+bareme.TauxCSGNonDeductible+bareme.TauxCRDS)*bareme.AbattementFraisPro)
	}

	baseRec := projete.NetRecurrentSymetrique
	if baseRec <= 0 {
		baseRec = projete.NetRecurrent
	}
	projete.NetRecurrentSymetrique = round(baseRec + deltaNet - (newSftNet - oldSftNet))
	projete.NetRecurrent = projete.NetRecurrentSymetrique
	projete.NetFixeMensuel = round(projete.NetFixeMensuel + deltaNet - (newSftNet - oldSftNet))

	inmSimule := 0
	if overrides.Indice != nil && *overrides.Indice > 0 {
		inmSimule = int(math.Round(*overrides.Indice))
	} else if projete.InmEntete >= 300 && projete.InmEntete <= 1500 {
		inmSimule = projete.InmEntete
	} else if projete.PointIndice > 0 && tauxRem > 0 {
		inmSimule = int(math.Round(projete.TraitementBrut / (projete.PointIndice * tauxRem)))
	}
	echelonTESimule := 0
	var tibTE, baseIfseTE, complTE, ciaMensuel float64
	if pSim, err := ResoudreProfilTitulaire(config, inmSimule, projete.PointIndice); err == nil {
		echelonTESimule = pSim.Echelon
		tibTE = pSim.Tib
		baseIfseTE = pSim.IfseBase
		complTE = pSim.Complement
		ciaMensuel = pSim.CiaMensuel
	} else {
		tibTE = projete.TraitementBrut
		ciaMensuel = CalculerCiaProfil(config) / 12.0
	}

	primesTEFixe := baseIfseTE + complTE
	primesTE := primesTEFixe + ciaMensuel
	sftTE := 0.0
	if !config.ExclureSft {
		sftTE = projete.Sft
	}
	resTE := CalculerNetTEParAnnee(annee, tibTE, primesTE, sftTE, 0.0)
	resTEFixe := CalculerNetTEParAnnee(annee, tibTE, primesTEFixe, sftTE, 0.0)

	projete.SimulatedNetTE = round(resTE.NetAPayer)
	projete.SimulatedNetTEFixe = round(resTEFixe.NetAPayer)
	projete.SimulatedBrutBaseTE = round(tibTE)
	projete.SimulatedIndemnitaireTE = round(primesTE)
	projete.SimulatedIfseTE = round(baseIfseTE)
	projete.SimulatedComplTE = round(complTE)
	projete.SimulatedCiaTE = round(ciaMensuel)

	projete.BrutTotal = round(projete.BrutTotal)
	projete.NetAvantImpot = round(projete.NetAvantImpot)
	projete.NetSocial = round(projete.NetSocial)
	projete.ImpotSource = round(projete.ImpotSource)
	projete.NetPaye = round(projete.NetPaye)
	projete.NoteCorrection = "Simulation prospective (hors historique réel)."

	brutTEReel := lastReelCopy.SimulatedBrutBaseTE + lastReelCopy.SimulatedIndemnitaireTE + lastReelCopy.Sft
	brutTEProjete := projete.SimulatedBrutBaseTE + projete.SimulatedIndemnitaireTE + projete.Sft

	return &SimulationProspective{
		Active:          true,
		MoisReference:   lastReelCopy.MonthYear,
		DateReference:   lastReelCopy.Date,
		InmReel:         inmReel,
		InmSimule:       inmSimule,
		EchelonTEReel:   echelonTEReel,
		EchelonTESimule: echelonTESimule,
		Overrides:       overrides,
		MoisReel:        lastReelCopy,
		MoisProjete:     projete,
		DeltaBrutQSE:    round(projete.BrutTotal - lastReelCopy.BrutTotal),
		DeltaNetQSE:     round(projete.NetAvantImpot - lastReelCopy.NetAvantImpot),
		DeltaBrutTE:     round(brutTEProjete - brutTEReel),
		DeltaNetTE:      round(projete.SimulatedNetTE - lastReelCopy.SimulatedNetTE),
	}
}

func writeConsolidatedDataJSON(allData []*DashboardData) {
	if len(allData) == 0 {
		return
	}
	jsonBytes, err := json.MarshalIndent(allData, "", "  ")
	if err != nil {
		log.Printf("Erreur sérialisation data.json: %v", err)
		return
	}
	target := "data.json"
	if outputDirOverride != "" {
		target = filepath.Join(outputDirOverride, "data.json")
	} else if isRunningFromVGoDir() {
		if _, err := os.Stat("../fichiers_sources"); err == nil {
			target = "../data.json"
		} else if _, err := os.Stat("../data.json"); err == nil {
			target = "../data.json"
		}
	}
	if err := os.WriteFile(target, jsonBytes, 0600); err != nil {
		log.Printf("Erreur écriture %s: %v", target, err)
	} else {
		log.Printf("Source unique de vérité synchronisée : %s (%d bulletins)", target, len(allData))
	}
}

func writeDashboardHTML(htmlContent string) {
	if outputDirOverride != "" {
		_ = os.WriteFile(filepath.Join(outputDirOverride, "index.html"), []byte(htmlContent), 0600)
		return
	}
	if isRunningFromVGoDir() {
		_ = os.WriteFile("../index.html", []byte(htmlContent), 0600)
	}
	_ = os.WriteFile("index.html", []byte(htmlContent), 0600)
}

func generateHTML(raw []*DashboardData, config AppConfig, overrides SimulationOverrides) (string, error) {
	ensureReferentielsLoaded()
	NormalizeConfig(&config)
	allData := recalculateAllData(raw, config, overrides)
	simProsp := computeSimulationProspective(allData, config, overrides)
	depassement := CalculerJourDepassementAvecConfig(allData, config)

	jsonData, err := json.MarshalIndent(allData, "", "  ")
	if err != nil {
		return "", fmt.Errorf("erreur sérialisation JSON: %w", err)
	}

	newJsonStr := strings.ReplaceAll(string(jsonData), "</", "<\\/")
	newJsonStr = strings.ReplaceAll(newJsonStr, "\u2028", "\\u2028")
	newJsonStr = strings.ReplaceAll(newJsonStr, "\u2029", "\\u2029")
	if newJsonStr == "null" || len(allData) == 0 {
		newJsonStr = ""
	} else if len(newJsonStr) >= 2 {
		newJsonStr = newJsonStr[1 : len(newJsonStr)-1]
	}
	newJsonStr = strings.ReplaceAll(newJsonStr, "\n", "\n    ")

	grilleJsonStr, err := marshalSafeJS(grilleTE)
	if err != nil {
		return "", err
	}

	refMu.RLock()
	qseRefJsonStr, err1 := marshalSafeJS(qseRef)
	rifseepJsonStr, err2 := marshalSafeJS(rifseepRef)
	grillesJsonStr, err3 := marshalSafeJS(grillesRef)
	refMu.RUnlock()
	if err1 != nil || err2 != nil || err3 != nil {
		return "", fmt.Errorf("erreur sérialisation référentiels")
	}

	simProspJsonStr, err := marshalSafeJS(simProsp)
	if err != nil {
		return "", err
	}
	depassementJsonStr, err := marshalSafeJS(depassement)
	if err != nil {
		return "", err
	}

	readmePath := "../README.md"
	if _, err := os.Stat(readmePath); os.IsNotExist(err) {
		readmePath = "README.md"
	}
	readmeRaw := ""
	if b, err := os.ReadFile(readmePath); err == nil {
		readmeRaw = string(b)
	}
	readmeJSON, err := marshalSafeJS(readmeRaw)
	if err != nil {
		return "", err
	}
	csrfJSON, err := marshalSafeJS(ensureCSRFToken())
	if err != nil {
		return "", err
	}

	cleanTemplate := templatePlaceholderRegex.ReplaceAllString(htmlTemplate, "{{$1}}")

	updatedHtml := strings.Replace(cleanTemplate, "{{RAW_DATA}}", "\n    "+newJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{GRILLE_TE_JSON}}", grilleJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{QSE_REFERENTIEL_JSON}}", qseRefJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{RIFSEEP_OFB_JSON}}", rifseepJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{GRILLES_INDICIAIRES_JSON}}", grillesJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{SIMULATION_PROSPECTIVE_JSON}}", simProspJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{JOUR_DEPASSEMENT_JSON}}", depassementJsonStr, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{README_CONTENT_JSON}}", readmeJSON, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{CSRF_TOKEN_JSON}}", csrfJSON, 1)
	updatedHtml = strings.Replace(updatedHtml, "{{CHART_JS_INLINE}}", escapeInlineScript(embeddedChartJS), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{MARKED_JS_INLINE}}", escapeInlineScript(embeddedMarkedJS), 1)
	updatedHtml = strings.Replace(updatedHtml, "{{PAYROLL_JS_INLINE}}", escapeInlineScript(embeddedPayrollJS), 1)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{STATUT_AGENT}}", config.StatutAgent)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{CORPS_CIBLE}}", config.CorpsCible)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{GRADE_CIBLE}}", config.GradeCible)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{GROUPE_CIBLE}}", config.GroupeCible)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{TYPE_SERVICE}}", config.TypeService)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{MODE_COMPARAISON}}", config.ModeComparaison)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{ECHELON_CIBLE}}", strconv.Itoa(config.EchelonCible))
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{QUOTITE}}", fmt.Sprintf("%.2f", config.Quotite))
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{QUOTITE_AUTO}}", strconv.FormatBool(config.QuotiteAuto))
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{NEUTRALISER_MUTUELLE}}", strconv.FormatBool(config.NeutraliserMutuelle))
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{REFORME_MILLESIME}}", config.ReformeMillesime)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{GRILLE_NON_VERIFIEE}}", strconv.FormatBool(config.GrilleNonVerifiee))
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{TE_GRADE_CIBLE}}", config.TeGradeCible)
	updatedHtml = strings.ReplaceAll(updatedHtml, "{{TE_GROUPE_CIBLE}}", strconv.Itoa(config.TeGroupeCible))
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

	return updatedHtml, nil
}

func loadAllPDFs(pdfDir string, config AppConfig) []*DashboardData {
	files, err := os.ReadDir(pdfDir)
	if err != nil {
		log.Printf("Erreur lecture dossier pdf %s: %v", pdfDir, err)
		return nil
	}

	latestFiles := make(map[string]string)
	latestTimes := make(map[string]time.Time)
	latestHashes := make(map[string]string)

	for _, f := range files {
		if !f.IsDir() {
			lowerName := strings.ToLower(f.Name())
			matched, _ := filepath.Match("[0-9][0-9][0-9][0-9]_[0-9][0-9]_*.pdf", lowerName)
			if matched {
				prefix := f.Name()[:7]
				filePath := filepath.Join(pdfDir, f.Name())
				info, err := f.Info()
				if err != nil {
					continue
				}
				hash, err := fileSHA256(filePath)
				if err != nil {
					continue
				}
				prevPath, exists := latestFiles[prefix]
				if !exists {
					latestTimes[prefix] = info.ModTime()
					latestFiles[prefix] = filePath
					latestHashes[prefix] = hash
					continue
				}
				if hash == latestHashes[prefix] {
					// Doublon binaire strictement identique : ignoré silencieusement
					continue
				}
				// Collision de contenu différent sur le même mois : on retient le plus récent et on journalise sans chemin nominatif
				if info.ModTime().After(latestTimes[prefix]) {
					log.Printf("Collision PDF (%s) : %s remplace %s (empreintes SHA-256 différentes)", prefix, filepath.Base(filePath), filepath.Base(prevPath))
					latestTimes[prefix] = info.ModTime()
					latestFiles[prefix] = filePath
					latestHashes[prefix] = hash
				} else {
					log.Printf("Collision PDF (%s) : %s conservé face à %s (empreintes SHA-256 différentes)", prefix, filepath.Base(prevPath), filepath.Base(filePath))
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
			log.Printf("[%02d/%02d] Bulletin %s analysé", i+1, len(pdfFiles), res.MonthYear)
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
	logFile, err := os.OpenFile("qse-qp_debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err == nil {
		defer logFile.Close()
		multiWriter := io.MultiWriter(os.Stdout, logFile)
		log.SetOutput(multiWriter)
	}
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Println("=== Démarrage de QSE-qp (multiplateforme Windows / Linux) ===")

	if err := loadReferentiels(); err != nil {
		log.Fatalf("ERREUR CRITIQUE référentiels: %v", err)
	}
	if err := loadGrilleTE(); err != nil {
		log.Printf("AVERTISSEMENT grille_te.csv: %v", err)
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
	consolidatedData := recalculateAllData(cachedRawData, currentConfig, currentOverrides)
	initialHTML, htmlErr := generateHTML(cachedRawData, currentConfig, currentOverrides)
	configMu.RUnlock()
	if htmlErr != nil {
		log.Fatalf("Erreur génération HTML initial: %v", htmlErr)
	}

	writeConsolidatedDataJSON(consolidatedData)
	writeDashboardHTML(initialHTML)
	log.Printf("✅ Fichiers data.json et index.html mis à jour.")

	for _, a := range os.Args[1:] {
		if a == "--batch" || a == "--no-server" {
			log.Printf("Mode batch : génération terminée.")
			return
		}
	}

	shutdownCh := make(chan struct{}, 1)
	mux := setupRouterWithShutdown(shutdownCh)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("Erreur création serveur HTTP: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d", port)

	log.Printf("Dashboard prêt (%d bulletins). Serveur actif sur %s", len(cachedRawData), url)
	openBrowser(url)

	srv := &http.Server{Handler: mux}
	serveErrCh := make(chan error, 1)
	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrCh <- err
		}
		close(serveErrCh)
	}()

	select {
	case <-shutdownCh:
		log.Println("Arrêt propre du serveur HTTP demandé...")
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Avertissement arrêt serveur HTTP: %v", err)
		}
	case err := <-serveErrCh:
		if err != nil {
			log.Fatalf("Erreur serveur HTTP: %v", err)
		}
	}
}

func setupRouter() *http.ServeMux {
	return setupRouterWithShutdown(nil)
}

func setupRouterWithShutdown(shutdownCh chan struct{}) *http.ServeMux {
	ensureCSRFToken()
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		configMu.RLock()
		cfg := currentConfig
		ovr := currentOverrides
		rawSnap := deepCopyData(cachedRawData)
		configMu.RUnlock()

		html, err := generateHTML(rawSnap, cfg, ovr)
		if err != nil {
			http.Error(w, "Erreur génération tableau de bord", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(html))
	})

	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		configMu.RLock()
		defer configMu.RUnlock()

		realData := recalculateAllData(cachedRawData, currentConfig, currentOverrides)
		simProsp := computeSimulationProspective(realData, currentConfig, currentOverrides)
		depassement := CalculerJourDepassementAvecConfig(realData, currentConfig)

		refMu.RLock()
		data := map[string]interface{}{
			"config":                 currentConfig,
			"overrides":              currentOverrides,
			"rawData":                realData,
			"simulation_prospective": simProsp,
			"jour_depassement":       depassement,
			"grilleTE":               grilleTE,
			"qse_referentiel":        qseRef,
			"rifseep_ofb":            rifseepRef,
			"grilles_indiciaires":    grillesRef,
		}
		refMu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(data)
	})

	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		if !requireLocalPOST(w, r) {
			return
		}

		var newCfg struct {
			Etablissement      *string  `json:"etablissement"`
			StatutAgent        *string  `json:"statut_agent"`
			CategorieQSE       *string  `json:"categorie_qse"`
			CorpsCible         *string  `json:"corps_cible"`
			GradeCible         *string  `json:"grade_cible"`
			GroupeCible        *string  `json:"groupe_cible"`
			TypeService        *string  `json:"type_service"`
			ModeComparaison    *string  `json:"mode_comparaison"`
			EchelonCible        *int     `json:"echelon_cible"`
			Quotite             *float64 `json:"quotite"`
			QuotiteAuto         *bool    `json:"quotite_auto"`
			NeutraliserMutuelle *bool    `json:"neutraliser_mutuelle"`
			ReformeMillesime    *string  `json:"reforme_millesime"`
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
			SimIndice          optionalFloat64 `json:"sim_indice"`
			SimSft             optionalFloat64 `json:"sim_sft"`
			SimIsr             optionalFloat64 `json:"sim_isr"`
			SimTauxPas         optionalFloat64 `json:"sim_taux_pas"`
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
		if newCfg.StatutAgent != nil {
			cfg.StatutAgent = *newCfg.StatutAgent
		}
		if newCfg.CategorieQSE != nil {
			cfg.CategorieQSE = *newCfg.CategorieQSE
		}
		if newCfg.CorpsCible != nil {
			cfg.CorpsCible = *newCfg.CorpsCible
		}
		if newCfg.GradeCible != nil {
			cfg.GradeCible = *newCfg.GradeCible
		} else if newCfg.Grade != nil {
			cfg.TeGradeCible = *newCfg.Grade
			cfg.GradeCible = *newCfg.Grade
		}
		if newCfg.GroupeCible != nil {
			cfg.GroupeCible = NormalizeGroupeCible(*newCfg.GroupeCible)
		} else if newCfg.Groupe != nil {
			cfg.TeGroupeCible = *newCfg.Groupe
			cfg.GroupeCible = fmt.Sprintf("G%d", *newCfg.Groupe)
		}
		if newCfg.TypeService != nil {
			cfg.TypeService = *newCfg.TypeService
		}
		if newCfg.ModeComparaison != nil {
			cfg.ModeComparaison = *newCfg.ModeComparaison
		}
		if newCfg.EchelonCible != nil {
			cfg.EchelonCible = *newCfg.EchelonCible
		}
		if newCfg.Quotite != nil {
			cfg.Quotite = *newCfg.Quotite
		}
		if newCfg.QuotiteAuto != nil {
			cfg.QuotiteAuto = *newCfg.QuotiteAuto
		}
		if newCfg.NeutraliserMutuelle != nil {
			cfg.NeutraliserMutuelle = *newCfg.NeutraliserMutuelle
		}
		if newCfg.ReformeMillesime != nil {
			cfg.ReformeMillesime = *newCfg.ReformeMillesime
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
		NormalizeConfig(&cfg)

		if newCfg.ReformeHausseSocle != nil {
			cfg.ReformeHausseSocle = *newCfg.ReformeHausseSocle
		} else {
			s, _, _, _ := CalculerReformeHaussesParMillesime(cfg.ReformeMillesime, cfg.Etablissement, cfg.CategorieQSE, cfg.ReformePrimeRisque, cfg.ReformeModulation)
			cfg.ReformeHausseSocle = s
		}
		if newCfg.ReformeHausseVar != nil {
			cfg.ReformeHausseVariable = *newCfg.ReformeHausseVar
		} else {
			_, v, _, _ := CalculerReformeHaussesParMillesime(cfg.ReformeMillesime, cfg.Etablissement, cfg.CategorieQSE, cfg.ReformePrimeRisque, cfg.ReformeModulation)
			cfg.ReformeHausseVariable = v
		}

		if newCfg.ClearOverrides != nil && *newCfg.ClearOverrides {
			cfg.SimIndice = nil
			cfg.SimSft = nil
			cfg.SimIsr = nil
			cfg.SimTauxPas = nil
			currentOverrides = SimulationOverrides{}
		} else if newCfg.CorrectionDate == nil || *newCfg.CorrectionDate == "" {
			if newCfg.SimIndice.Set {
				if newCfg.SimIndice.Value == nil || *newCfg.SimIndice.Value <= 0 {
					cfg.SimIndice = nil
				} else {
					cfg.SimIndice = newCfg.SimIndice.Value
				}
			}
			if newCfg.SimSft.Set {
				if newCfg.SimSft.Value == nil || *newCfg.SimSft.Value < 0 {
					cfg.SimSft = nil
				} else {
					cfg.SimSft = newCfg.SimSft.Value
				}
			}
			if newCfg.SimIsr.Set {
				if newCfg.SimIsr.Value == nil || *newCfg.SimIsr.Value < 0 {
					cfg.SimIsr = nil
				} else {
					cfg.SimIsr = newCfg.SimIsr.Value
				}
			}
			if newCfg.SimTauxPas.Set {
				if newCfg.SimTauxPas.Value == nil || *newCfg.SimTauxPas.Value < 0 {
					cfg.SimTauxPas = nil
				} else {
					cfg.SimTauxPas = newCfg.SimTauxPas.Value
				}
			}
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
				if d.Date == dateKey && !d.OrigCaptured {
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

		syncData := recalculateAllData(cachedRawData, cfg, currentOverrides)
		simProsp := computeSimulationProspective(syncData, cfg, currentOverrides)
		depassement := CalculerJourDepassementAvecConfig(syncData, cfg)
		syncHTML, htmlErr := generateHTML(cachedRawData, cfg, currentOverrides)
		writeConsolidatedDataJSON(syncData)
		if htmlErr == nil {
			writeDashboardHTML(syncHTML)
		}
		rawSnap := deepCopyData(syncData)

		configMu.Unlock()
		logAudit("Mise à jour des paramètres Salarié & Réforme QSE")

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":                 "ok",
			"rawData":                rawSnap,
			"simulation_prospective": simProsp,
			"jour_depassement":       depassement,
		})
	})

	mux.HandleFunc("/api/recalculate", func(w http.ResponseWriter, r *http.Request) {
		if !requireLocalPOST(w, r) {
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
		if !requireLocalPOST(w, r) {
			return
		}
		configMu.Lock()
		cfg := currentConfig
		ovr := currentOverrides
		imported := importPDFs(activePdfDir, cfg)
		cachedRawData = loadAllPDFs(activePdfDir, cfg)

		syncData := recalculateAllData(cachedRawData, cfg, ovr)
		simProsp := computeSimulationProspective(syncData, cfg, ovr)
		depassement := CalculerJourDepassementAvecConfig(syncData, cfg)
		syncHTML, htmlErr := generateHTML(cachedRawData, cfg, ovr)
		writeConsolidatedDataJSON(syncData)
		if htmlErr == nil {
			writeDashboardHTML(syncHTML)
		}
		rawSnap := deepCopyData(syncData)
		total := len(rawSnap)
		configMu.Unlock()

		log.Printf("Rechargement des bulletins : %d nouveau(x) importé(s), %d total.", imported, total)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":                 "ok",
			"imported":               imported,
			"total":                  total,
			"rawData":                rawSnap,
			"simulation_prospective": simProsp,
			"jour_depassement":       depassement,
		})
	})

	mux.HandleFunc("/api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if !requireLocalPOST(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"shutting down"}`))
		if shutdownCh != nil {
			go func() {
				time.Sleep(150 * time.Millisecond)
				select {
				case shutdownCh <- struct{}{}:
				default:
				}
			}()
		}
	})

	return mux
}
