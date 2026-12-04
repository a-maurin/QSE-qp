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
	_ "embed"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

//go:embed grille_te.csv
var embeddedGrilleTE []byte

var grilleTE map[string]TEConfig

const (
	PMSS                  = 4005.00
	AbattementFraisPro    = 0.9825
	TauxCSGDeductible     = 0.0680
	TauxCSGNonDeductible  = 0.0240
	TauxCRDS              = 0.0050
	TauxUrssafPlafonnee   = 0.0690
	TauxUrssafDeplafonnee = 0.0040
	TauxIrcantecTrA       = 0.0284
	TauxIrcantecTrB       = 0.0706
	TauxPensionCivile     = 0.1110
	TauxRAFP              = 0.0500
	DernierMillesime      = 2026
	SmicBrutMensuel2026   = 1823.03
)

// BaremesSociaux historise les taux de cotisations salariales par millésime.
// Aucune cotisation salariale maladie n'existe dans le régime général depuis 2018.
var BaremesSociaux = map[int]BaremeSocial{
	2024: {
		Annee:                 2024,
		PMSS:                  3864.00,
		AbattementFraisPro:    0.9825,
		TauxCSGDeductible:     0.0680,
		TauxCSGNonDeductible:  0.0240,
		TauxCRDS:              0.0050,
		TauxUrssafPlafonnee:   0.0690,
		TauxUrssafDeplafonnee: 0.0040,
		TauxIrcantecTrA:       0.0280,
		TauxIrcantecTrB:       0.0695,
		TauxPensionCivile:     0.1110,
		TauxRAFP:              0.0500,
	},
	2025: {
		Annee:                 2025,
		PMSS:                  3925.00,
		AbattementFraisPro:    0.9825,
		TauxCSGDeductible:     0.0680,
		TauxCSGNonDeductible:  0.0240,
		TauxCRDS:              0.0050,
		TauxUrssafPlafonnee:   0.0690,
		TauxUrssafDeplafonnee: 0.0040,
		TauxIrcantecTrA:       0.0280,
		TauxIrcantecTrB:       0.0695,
		TauxPensionCivile:     0.1110,
		TauxRAFP:              0.0500,
	},
	2026: {
		Annee:                 2026,
		PMSS:                  4005.00,
		AbattementFraisPro:    0.9825,
		TauxCSGDeductible:     0.0680,
		TauxCSGNonDeductible:  0.0240,
		TauxCRDS:              0.0050,
		TauxUrssafPlafonnee:   0.0690,
		TauxUrssafDeplafonnee: 0.0040,
		TauxIrcantecTrA:       0.0284,
		TauxIrcantecTrB:       0.0706,
		TauxPensionCivile:     0.1110,
		TauxRAFP:              0.0500,
	},
}

// GetBaremeSocial retourne le barème du millésime demandé, ou par défaut
// le plus proche disponible (2024 pour les années antérieures, dernier millésime connu au-delà).
func GetBaremeSocial(annee int) BaremeSocial {
	if b, ok := BaremesSociaux[annee]; ok {
		return b
	}
	if annee > 0 && annee < 2024 {
		return BaremesSociaux[2024]
	}
	return BaremesSociaux[DernierMillesime]
}

func extractYear(dateKey string) int {
	if len(dateKey) >= 4 {
		if y, err := strconv.Atoi(dateKey[:4]); err == nil && y >= 2000 && y <= 2100 {
			return y
		}
	}
	return DernierMillesime
}

var ReformeBaremes = map[string]ReformeBaremeItem{
	"A+2": {SocleOfb: 5170.0, SoclePnx: 5300.0, PartVariable: 3700.0, PrimeRisque: 0.0},
	"A+1": {SocleOfb: 4070.0, SoclePnx: 4200.0, PartVariable: 800.0, PrimeRisque: 0.0},
	"A2":  {SocleOfb: 2570.0, SoclePnx: 2700.0, PartVariable: 335.0, PrimeRisque: 0.0},
	"A1":  {SocleOfb: 2170.0, SoclePnx: 2300.0, PartVariable: 500.0, PrimeRisque: 0.0},
	"B2":  {SocleOfb: 475.0,  SoclePnx: 625.0,  PartVariable: 175.0, PrimeRisque: 2500.0},
	"B1":  {SocleOfb: 545.0,  SoclePnx: 725.0,  PartVariable: 275.0, PrimeRisque: 2500.0},
	"C2":  {SocleOfb: 445.0,  SoclePnx: 625.0,  PartVariable: 135.0, PrimeRisque: 1800.0},
	"C1":  {SocleOfb: 1375.0, SoclePnx: 1575.0, PartVariable: 235.0, PrimeRisque: 1800.0},
}

func getPointIndice(dateKey string) float64 {
	if dateKey < "2022-07" {
		return 4.68602
	} else if dateKey < "2023-07" {
		return 4.85003
	}
	return 4.92278
}

func round(val float64) float64 {
	return math.Round(val*100.0) / 100.0
}

func parseFloatSafe(val *float64) float64 {
	if val == nil {
		return 0.0
	}
	return *val
}

func ptr(f float64) *float64 { return &f }

// TauxRemunerationQuotite retourne le coefficient statutaire de rémunération pour une quotité donnée.
// En fonction publique : 80 % -> 6/7e (85,71 %), 90 % -> 32/35e (91,43 %), sinon taux facial.
func TauxRemunerationQuotite(quotite float64) float64 {
	if quotite <= 0 || quotite >= 100.0 {
		return 1.0
	}
	if math.Abs(quotite-80.0) < 0.01 {
		return 6.0 / 7.0
	}
	if math.Abs(quotite-90.0) < 0.01 {
		return 32.0 / 35.0
	}
	return quotite / 100.0
}

// ResolveQuotiteMois détermine la quotité applicable pour un bulletin donné.
// En mode automatique, la quotité détectée sur le bulletin prime ; sinon (ou si non détectée) on applique cfg.Quotite.
func ResolveQuotiteMois(quotiteDetectee float64, cfg AppConfig) float64 {
	if cfg.QuotiteAuto && quotiteDetectee > 0 && quotiteDetectee <= 100.0 {
		return quotiteDetectee
	}
	if cfg.Quotite > 0 && cfg.Quotite <= 100.0 {
		return cfg.Quotite
	}
	return 100.0
}

func CalculerNetQSEParAnneeEtQuotite(annee int, tib, primes, sft, quotite float64) ResultatCalcul {
	b := GetBaremeSocial(annee)
	// Constat empirique ENSAP (QSE_A_TP50, 50 %, 2026) : le plafond URSSAF et la Tranche A IRCANTEC
	// s'appliquent sur le PMSS plein du millésime quelle que soit la quotité, sans bascule en Tranche B.
	_ = quotite
	pmss := b.PMSS
	brutHorsSFT := tib + primes
	brutGlobal := brutHorsSFT + sft
	assietteCSG := brutGlobal * b.AbattementFraisPro
	partPlafonnee := math.Min(brutHorsSFT, pmss)
	partTrancheB := math.Min(math.Max(0, brutHorsSFT-pmss), 7.0*pmss)

	csgD := assietteCSG * b.TauxCSGDeductible
	csgND := assietteCSG * b.TauxCSGNonDeductible
	crds := assietteCSG * b.TauxCRDS
	urssafPlaf := partPlafonnee * b.TauxUrssafPlafonnee
	urssafDeplaf := brutHorsSFT * b.TauxUrssafDeplafonnee
	ircantecA := partPlafonnee * b.TauxIrcantecTrA
	ircantecB := partTrancheB * b.TauxIrcantecTrB

	totalRetenues := csgD + csgND + crds + urssafPlaf + urssafDeplaf + ircantecA + ircantecB
	return ResultatCalcul{BrutGlobal: brutGlobal, TotalRetenues: totalRetenues, NetAPayer: brutGlobal - totalRetenues}
}

func CalculerNetQSEParAnnee(annee int, tib, primes, sft float64) ResultatCalcul {
	return CalculerNetQSEParAnneeEtQuotite(annee, tib, primes, sft, 100.0)
}

func CalculerNetQSE(tib, primes, sft float64) ResultatCalcul {
	return CalculerNetQSEParAnnee(DernierMillesime, tib, primes, sft)
}

func CalculerNetTEParAnnee(annee int, tib, primes, sft, nbi float64) ResultatCalcul {
	b := GetBaremeSocial(annee)
	brutGlobal := tib + primes + sft + nbi
	assietteCSG := brutGlobal * b.AbattementFraisPro
	assiettePension := tib + nbi
	plafondRAFP := tib * 0.20
	assietteRAFP := math.Min(primes+sft, plafondRAFP)

	csgD := assietteCSG * b.TauxCSGDeductible
	csgND := assietteCSG * b.TauxCSGNonDeductible
	crds := assietteCSG * b.TauxCRDS
	pensionCivile := assiettePension * b.TauxPensionCivile
	rafp := assietteRAFP * b.TauxRAFP

	totalRetenues := csgD + csgND + crds + pensionCivile + rafp
	return ResultatCalcul{BrutGlobal: brutGlobal, TotalRetenues: totalRetenues, NetAPayer: brutGlobal - totalRetenues}
}

func CalculerNetTE(tib, primes, sft, nbi float64) ResultatCalcul {
	return CalculerNetTEParAnnee(DernierMillesime, tib, primes, sft, nbi)
}

func lookupTEConfig(gradeTarget string, inmQSE int) (TEConfig, bool) {
	if gradeTarget == "" || gradeTarget == "TE" {
		gradeTarget = "B1"
	}
	key := fmt.Sprintf("%s:%d", gradeTarget, inmQSE)
	if cible, ok := grilleTE[key]; ok {
		return cible, true
	}

	bestDiff := 999999
	var bestCible TEConfig
	found := false
	prefix := gradeTarget + ":"
	for k, v := range grilleTE {
		if strings.HasPrefix(k, prefix) {
			if v.InmQSE >= inmQSE && (v.InmQSE-inmQSE) < bestDiff {
				bestDiff = v.InmQSE - inmQSE
				bestCible = v
				found = true
			}
		}
	}
	if found {
		return bestCible, true
	}

	if gradeTarget != "B1" {
		return lookupTEConfig("B1", inmQSE)
	}

	return TEConfig{}, false
}

func CalculerCiaAnnuel(mode, poste string, perf int, custom float64) float64 {
	if strings.ToUpper(mode) == "CUSTOM" {
		return custom
	}
	bareme := map[string][]float64{
		"A": {0, 875, 1750, 2000, 2250},
		"B": {0, 437.5, 875, 1000, 1125},
		"C": {0, 350, 700, 850, 1000},
		"D": {0, 100, 200, 250, 300},
	}
	if rates, ok := bareme[strings.ToUpper(poste)]; ok && perf >= 1 && perf <= 5 {
		return rates[perf-1]
	}
	return custom
}

func CalculerReformeHaussesParMillesime(millesime, etablissement, categorie string, primeRisqueActif bool, modulation float64) (float64, float64, float64, float64) {
	ensureReferentielsLoaded()
	catUpper := strings.ToUpper(strings.TrimSpace(categorie))
	etabUpper := strings.ToUpper(strings.TrimSpace(etablissement))
	isPnx := etabUpper == "PNX_CONSERVATOIRE" || etabUpper == "PNX" || etabUpper == "CONSERVATOIRE"

	refMu.RLock()
	q := qseRef
	refMu.RUnlock()

	if q != nil {
		cat, ok := q.Categories[catUpper]
		if !ok {
			cat = q.Categories["B1"]
		}
		if millesime == "2026-11" {
			socle := cat.Reforme202611.HausseSocleOFB
			if isPnx && cat.Reforme202611.HausseSoclePNX > 0 {
				socle = cat.Reforme202611.HausseSoclePNX
			}
			var primeRisque float64
			if primeRisqueActif {
				primeRisque = cat.Reforme202611.GainPrimeRisque
			}
			return socle, cat.Reforme202611.HaussePartVariable, primeRisque, modulation
		}
		socle := cat.Reforme202607.HausseSocleOFB
		if isPnx {
			socle = cat.Reforme202607.HausseSoclePNX
		}
		var primeRisque float64
		if primeRisqueActif {
			primeRisque = cat.Reforme202607.GainPrimeRisque
		}
		return socle, cat.Reforme202607.HaussePartVariable, primeRisque, modulation
	}

	item, ok := ReformeBaremes[catUpper]
	if !ok {
		item = ReformeBaremes["B1"]
	}
	socle := item.SocleOfb
	if isPnx {
		socle = item.SoclePnx
	}
	var primeRisque float64
	if primeRisqueActif {
		primeRisque = item.PrimeRisque
	}
	return socle, item.PartVariable, primeRisque, modulation
}

func CalculerReformeHausses(etablissement, categorie string, primeRisqueActif bool, modulation float64) (float64, float64, float64, float64) {
	return CalculerReformeHaussesParMillesime("2026-07", etablissement, categorie, primeRisqueActif, modulation)
}

// ProratiserHaussesReforme applique les règles statutaires temps partiel aux hausses annuelles de réforme QSE :
// socle, prime de risque et modulation au taux de rémunération (6/7e à 80 %, 32/35e à 90 %, sinon quotité),
// part variable maintenue intégralement dès 80 % et proratisée en dessous de 80 %.
func ProratiserHaussesReforme(socle, variable, primeRisque, modulation, quotite float64) (float64, float64, float64, float64) {
	tauxRem := TauxRemunerationQuotite(quotite)
	varProrata := variable
	if quotite > 0 && quotite < 80.0 {
		varProrata = variable * (quotite / 100.0)
	}
	return socle * tauxRem, varProrata, primeRisque * tauxRem, modulation * tauxRem
}

type ProfilTitulaireResolu struct {
	Corps             string
	Grade             string
	Groupe            string
	TypeService       string
	Echelon           int
	InmTitulaire      int
	Tib               float64
	IfseBase          float64
	Complement        float64
	CiaMensuel        float64
	CiaAnnuel         float64
	GrilleNonVerifiee bool
}

func CalculerCiaProfil(cfg AppConfig) float64 {
	NormalizeConfig(&cfg)
	if cfg.TeCiaMode == "CUSTOM" {
		return cfg.TeCiaAnnuel
	}

	var ciaAnnuel float64
	if cfg.CorpsCible == "TE" || cfg.CorpsCible == "ATE" {
		ciaAnnuel = CalculerCiaAnnuel("BAREME", cfg.TeCiaNiveauPoste, cfg.TeCiaNiveauPerf, cfg.TeCiaAnnuel)
	} else {
		ensureReferentielsLoaded()
		refMu.RLock()
		r := rifseepRef
		refMu.RUnlock()
		if r != nil {
			if c, ok := r.Corps[cfg.CorpsCible]; ok {
				if gr, ok := c.Grades[cfg.GradeCible]; ok {
					if niv, ok := c.Cia.Niveaux[gr.NiveauCIA]; ok {
						if srv, ok := niv[cfg.TypeService]; ok {
							paliers := []float64{0.0, 0.5, 1.0, 1.25, 1.5}
							perf := cfg.TeCiaNiveauPerf
							if perf < 1 {
								perf = 1
							} else if perf > 5 {
								perf = 5
							}
							ciaAnnuel = srv.MontantNiveau3 * paliers[perf-1]
						}
					}
				}
			}
		}
	}

	if cfg.Quotite > 0 && cfg.Quotite < 80.0 {
		ciaAnnuel = ciaAnnuel * (cfg.Quotite / 100.0)
	}
	return ciaAnnuel
}

func resolveIfseServiceTable(ifseAnnuel map[string]map[string]*float64, groupeKey, service string) float64 {
	candidates := []string{groupeKey}
	switch groupeKey {
	case "2":
		candidates = append(candidates, "2-1", "2-2")
	case "3":
		candidates = append(candidates, "3-1", "3-2")
	case "2-1":
		candidates = append(candidates, "2", "2-2")
	case "2-2":
		candidates = append(candidates, "2", "2-1")
	case "3-1":
		candidates = append(candidates, "3", "3-2")
	case "3-2":
		candidates = append(candidates, "3", "3-1")
	case "4":
		candidates = append(candidates, "3-2", "3-1", "3")
	}
	candidates = append(candidates, "3", "3-2", "3-1", "2", "2-2", "2-1", "1")

	otherService := "NATIONAL"
	if service == "NATIONAL" {
		otherService = "TERRITORIAL"
	}

	for _, k := range candidates {
		if m, ok := ifseAnnuel[k]; ok {
			if ptrVal, exists := m[service]; exists && ptrVal != nil {
				return *ptrVal / 12.0
			}
			if ptrVal, exists := m[otherService]; exists && ptrVal != nil {
				return *ptrVal / 12.0
			}
		}
	}
	return 0.0
}

func resolveIfseEchelonTable(echelonMap map[string]EchelonIfseMensuel, echelon int, groupeKey string) float64 {
	echEntry, ok := echelonMap[strconv.Itoa(echelon)]
	if !ok {
		return 0.0
	}
	baseKey := groupeKey
	if idx := strings.Index(baseKey, "-"); idx > 0 {
		baseKey = baseKey[:idx]
	}
	for _, k := range []string{baseKey, "3", "2", "1"} {
		if v, exists := echEntry.Groupes[k]; exists {
			return v
		}
	}
	return 0.0
}

func resolveComplementMensuel(c RifseepCorps, gr RifseepGrade, complement string) float64 {
	comp := strings.ToUpper(strings.TrimSpace(complement))
	if comp == "" || comp == "NONE" {
		return 0.0
	}
	if len(gr.ComplementsMensuel) > 0 {
		if v, ok := gr.ComplementsMensuel[comp]; ok {
			return v
		}
	}
	if len(c.ComplementsAnnuels) > 0 {
		if v, ok := c.ComplementsAnnuels[strings.ToLower(comp)].(float64); ok {
			return v / 12.0
		}
		if comp == "IDF_TRANSITOIRE_AVANT_2021" {
			if subMap, ok := c.ComplementsAnnuels["idf_transitoire_avant_2021"].(map[string]interface{}); ok {
				if v, ok := subMap[strings.ToUpper(gr.Code)].(float64); ok {
					return v / 12.0
				}
			}
		}
		if idx := strings.Index(comp, ":"); idx > 0 {
			prefix := strings.ToLower(comp[:idx])
			subKey := strings.ToLower(comp[idx+1:])
			if subMap, ok := c.ComplementsAnnuels[prefix].(map[string]interface{}); ok {
				if v, ok := subMap[subKey].(float64); ok {
					return v / 12.0
				}
			}
		}
	}
	return 0.0
}

// ResoudreProfilTitulaire calcule la rémunération titulaire de référence selon la grille indiciaire
// et le barème RIFSEEP du corps/grade configuré, en appliquant la quotité de temps de travail.
func ResoudreProfilTitulaire(cfg AppConfig, inmAgent int, pointIndice float64) (ProfilTitulaireResolu, error) {
	NormalizeConfig(&cfg)
	ensureReferentielsLoaded()

	refMu.RLock()
	gRef := grillesRef
	rRef := rifseepRef
	refMu.RUnlock()

	if gRef == nil || rRef == nil {
		return ProfilTitulaireResolu{}, fmt.Errorf("référentiels non chargés")
	}

	corpsGrille, ok := gRef.Corps[cfg.CorpsCible]
	if !ok {
		return ProfilTitulaireResolu{}, fmt.Errorf("corps inconnu: %s", cfg.CorpsCible)
	}
	gradeGrille, ok := corpsGrille.Grades[cfg.GradeCible]
	if !ok || len(gradeGrille.Echelons) == 0 {
		return ProfilTitulaireResolu{}, fmt.Errorf("grade inconnu pour %s: %s", cfg.CorpsCible, cfg.GradeCible)
	}

	var selected EchelonGrille
	if cfg.ModeComparaison == "ECHELON" {
		idx := cfg.EchelonCible - 1
		if idx < 0 {
			idx = 0
		} else if idx >= len(gradeGrille.Echelons) {
			idx = len(gradeGrille.Echelons) - 1
		}
		selected = gradeGrille.Echelons[idx]
	} else {
		selected = gradeGrille.Echelons[len(gradeGrille.Echelons)-1]
		for _, ech := range gradeGrille.Echelons {
			if ech.INM >= inmAgent {
				selected = ech
				break
			}
		}
	}

	const pointIndiceRef2023 = 4.92278
	tibTP := float64(selected.INM) * pointIndice
	if selected.TraitementAnnuelBrut > 0 {
		tibTP = selected.TraitementAnnuelBrut / 12.0
		if pointIndice > 0 && pointIndice < pointIndiceRef2023 {
			tibTP = tibTP * (pointIndice / pointIndiceRef2023)
		}
	} else if pointIndice >= 4.92 && selected.INM > 0 && selected.INM <= 370 && tibTP < SmicBrutMensuel2026 {
		// Indemnité différentielle SMIC (décret n° 91-769) : plancher SMIC brut 2026 sur les premiers échelons C
		tibTP = SmicBrutMensuel2026
	}

	var ifseTP, complTP float64
	groupeKey := groupeToJSONKey(cfg.GroupeCible)
	if rCorps, ok := rRef.Corps[cfg.CorpsCible]; ok {
		if rGrade, ok := rCorps.Grades[cfg.GradeCible]; ok {
			if rCorps.ModeIfse == "par_grade_echelon_groupe" {
				ifseTP = resolveIfseEchelonTable(rGrade.EchelonsMensuel, selected.Echelon, groupeKey)
			} else {
				ifseTP = resolveIfseServiceTable(rGrade.IfseAnnuel, groupeKey, cfg.TypeService)
			}
			complTP = resolveComplementMensuel(rCorps, rGrade, cfg.TeComplement)
		}
	}

	tauxRem := TauxRemunerationQuotite(cfg.Quotite)
	ciaAnnuel := CalculerCiaProfil(cfg)

	return ProfilTitulaireResolu{
		Corps:             cfg.CorpsCible,
		Grade:             cfg.GradeCible,
		Groupe:            cfg.GroupeCible,
		TypeService:       cfg.TypeService,
		Echelon:           selected.Echelon,
		InmTitulaire:      selected.INM,
		Tib:               tibTP * tauxRem,
		IfseBase:          ifseTP * tauxRem,
		Complement:        complTP * tauxRem,
		CiaMensuel:        ciaAnnuel / 12.0,
		CiaAnnuel:         ciaAnnuel,
		GrilleNonVerifiee: !gradeGrille.Meta.Verifie100Pct,
	}, nil
}

func loadGrilleTE() error {
	var r io.Reader
	grilleTEPaths := []string{"../doc/grille_te.csv", "doc/grille_te.csv", "grille_te.csv", "../grille_te.csv"}
	for _, p := range grilleTEPaths {
		if f, err := os.Open(p); err == nil {
			defer f.Close()
			data, err := io.ReadAll(f)
			if err == nil && len(data) > 0 {
				r = bytes.NewReader(data)
				break
			}
		}
	}

	if r == nil {
		if len(embeddedGrilleTE) > 0 {
			r = bytes.NewReader(embeddedGrilleTE)
		} else {
			return fmt.Errorf("impossible de charger grille_te.csv (fichiers et ressources embarquées manquants)")
		}
	}

	reader := csv.NewReader(r)
	reader.Comma = ';'
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("erreur de lecture grille_te.csv: %w", err)
	}

	grilleTE = make(map[string]TEConfig)
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) >= 9 {
			grade := strings.TrimSpace(record[0])
			ech, _ := strconv.Atoi(strings.TrimSpace(record[1]))
			qseINM, _ := strconv.Atoi(strings.TrimSpace(record[2]))
			teINM, _ := strconv.Atoi(strings.TrimSpace(record[3]))
			g1, _ := strconv.ParseFloat(strings.TrimSpace(record[4]), 64)
			g2, _ := strconv.ParseFloat(strings.TrimSpace(record[5]), 64)
			g3, _ := strconv.ParseFloat(strings.TrimSpace(record[6]), 64)
			idf, _ := strconv.ParseFloat(strings.TrimSpace(record[7]), 64)
			bmi, _ := strconv.ParseFloat(strings.TrimSpace(record[8]), 64)

			key := fmt.Sprintf("%s:%d", grade, qseINM)
			grilleTE[key] = TEConfig{
				Grade:    grade,
				Echelon:  ech,
				InmQSE:   qseINM,
				InmTE:    teINM,
				IfseG1:   g1,
				IfseG2:   g2,
				IfseG3:   g3,
				ComplIDF: idf,
				ComplBMI: bmi,
			}
		}
	}
	log.Printf("Grille TE chargée : %d correspondances indiciaires", len(grilleTE))
	return nil
}
