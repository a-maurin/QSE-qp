/*
 * Copyright (C) 2026 Maurin Aguirre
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
)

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

func CalculerNetQSE(tib, primes, sft float64) ResultatCalcul {
	brutHorsSFT := tib + primes
	brutGlobal := brutHorsSFT + sft
	assietteCSG := brutGlobal * AbattementFraisPro
	partPlafonnee := math.Min(brutHorsSFT, PMSS)
	partTrancheB := math.Max(0, brutHorsSFT-PMSS)

	csgD := assietteCSG * TauxCSGDeductible
	csgND := assietteCSG * TauxCSGNonDeductible
	crds := assietteCSG * TauxCRDS
	urssafPlaf := partPlafonnee * TauxUrssafPlafonnee
	urssafDeplaf := brutHorsSFT * TauxUrssafDeplafonnee
	ircantecA := partPlafonnee * TauxIrcantecTrA
	ircantecB := partTrancheB * TauxIrcantecTrB

	totalRetenues := csgD + csgND + crds + urssafPlaf + urssafDeplaf + ircantecA + ircantecB
	return ResultatCalcul{BrutGlobal: brutGlobal, TotalRetenues: totalRetenues, NetAPayer: brutGlobal - totalRetenues}
}

func CalculerNetTE(tib, primes, sft, nbi float64) ResultatCalcul {
	brutGlobal := tib + primes + sft + nbi
	assietteCSG := brutGlobal * AbattementFraisPro
	assiettePension := tib + nbi
	plafondRAFP := tib * 0.20
	assietteRAFP := math.Min(primes, plafondRAFP)

	csgD := assietteCSG * TauxCSGDeductible
	csgND := assietteCSG * TauxCSGNonDeductible
	crds := assietteCSG * TauxCRDS
	pensionCivile := assiettePension * TauxPensionCivile
	rafp := assietteRAFP * TauxRAFP

	totalRetenues := csgD + csgND + crds + pensionCivile + rafp
	return ResultatCalcul{BrutGlobal: brutGlobal, TotalRetenues: totalRetenues, NetAPayer: brutGlobal - totalRetenues}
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

func CalculerReformeHausses(etablissement, categorie string, primeRisqueActif bool, modulation float64) (float64, float64, float64, float64) {
	item, ok := ReformeBaremes[categorie]
	if !ok {
		item = ReformeBaremes["B1"]
	}
	socle := item.SocleOfb
	if etablissement == "PNX_CONSERVATOIRE" || etablissement == "PNX" || etablissement == "CONSERVATOIRE" {
		socle = item.SoclePnx
	}
	var primeRisque float64
	if primeRisqueActif {
		primeRisque = item.PrimeRisque
	}
	return socle, item.PartVariable, primeRisque, modulation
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
