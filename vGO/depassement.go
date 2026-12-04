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
	"math"
	"sort"
	"time"
)

var moisFrancais = map[time.Month]string{
	time.January:   "janvier",
	time.February:  "février",
	time.March:     "mars",
	time.April:     "avril",
	time.May:       "mai",
	time.June:      "juin",
	time.July:      "juillet",
	time.August:    "août",
	time.September: "septembre",
	time.October:   "octobre",
	time.November:  "novembre",
	time.December:  "décembre",
}

// GetFrenchHolidays retourne l'ensemble des jours fériés légaux français métropolitains
// pour une année civile donnée (incluant lundi de Pâques, Ascension et lundi de Pentecôte).
func GetFrenchHolidays(year int) map[string]bool {
	holidays := []time.Time{
		time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(year, time.May, 1, 0, 0, 0, 0, time.UTC),
		time.Date(year, time.May, 8, 0, 0, 0, 0, time.UTC),
		time.Date(year, time.July, 14, 0, 0, 0, 0, time.UTC),
		time.Date(year, time.August, 15, 0, 0, 0, 0, time.UTC),
		time.Date(year, time.November, 1, 0, 0, 0, 0, time.UTC),
		time.Date(year, time.November, 11, 0, 0, 0, 0, time.UTC),
		time.Date(year, time.December, 25, 0, 0, 0, 0, time.UTC),
	}

	// Algorithme de Meeus/Jones/Butcher pour le dimanche de Pâques
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := ((h + l - 7*m + 114) % 31) + 1
	easter := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)

	holidays = append(holidays,
		easter.AddDate(0, 0, 1),  // Lundi de Pâques
		easter.AddDate(0, 0, 39), // Jeudi de l'Ascension
		easter.AddDate(0, 0, 50), // Lundi de Pentecôte
	)

	res := make(map[string]bool, len(holidays))
	for _, dt := range holidays {
		res[dt.Format("2006-01-02")] = true
	}
	return res
}

// GetWorkingDays retourne la liste ordonnée des jours ouvrés (lundi à vendredi hors jours fériés)
// inclus entre startDate et endDate.
func GetWorkingDays(startDate, endDate time.Time) []time.Time {
	allHols := make(map[string]bool)
	for y := startDate.Year(); y <= endDate.Year(); y++ {
		for k := range GetFrenchHolidays(y) {
			allHols[k] = true
		}
	}
	var wds []time.Time
	for cur := startDate; !cur.After(endDate); cur = cur.AddDate(0, 0, 1) {
		wd := cur.Weekday()
		if wd != time.Saturday && wd != time.Sunday && !allHols[cur.Format("2006-01-02")] {
			wds = append(wds, cur)
		}
	}
	return wds
}

func isLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}

func daysInYear(year int) int {
	if isLeapYear(year) {
		return 366
	}
	return 365
}

func formatDepassementCalendaire(ratio float64, year int) (string, float64) {
	totalDays := float64(daysInYear(year))
	if ratio >= 1.0 {
		return "Fin d'année", 0.0
	}
	if ratio <= 0 {
		return fmt.Sprintf("1 janvier à 00h00"), totalDays
	}
	daysPaid := ratio * totalDays
	freeDays := totalDays - daysPaid
	sec := int64(daysPaid * 86400.0)
	dt := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(sec) * time.Second)
	return fmt.Sprintf("%d %s à %02dh%02d", dt.Day(), moisFrancais[dt.Month()], dt.Hour(), dt.Minute()), round(freeDays)
}

// formatDepassementOuvre transpose un ratio sur les jours ouvrés d'une année
// selon une journée type de 7 heures travaillées (8h30-12h00 et 13h00-16h30).
func formatDepassementOuvre(ratio float64, workingDays []time.Time) (string, float64) {
	totalWD := len(workingDays)
	if totalWD == 0 {
		return "N/A", 0.0
	}
	if ratio >= 1.0 {
		return "Fin d'année", 0.0
	}
	if ratio <= 0 {
		first := workingDays[0]
		return fmt.Sprintf("%d %s à 08h30", first.Day(), moisFrancais[first.Month()]), float64(totalWD)
	}
	paidWD := ratio * float64(totalWD)
	intWD := int(paidWD)
	fracWD := paidWD - float64(intWD)
	freeWD := float64(totalWD) - paidWD
	if intWD >= totalWD {
		return "Fin d'année", 0.0
	}
	targetDay := workingDays[intWD]
	workedHours := fracWD * 7.0
	hourFloat := 8.5 + workedHours
	if workedHours > 3.5 {
		hourFloat += 1.0
	}
	h := int(hourFloat)
	m := int((hourFloat - float64(h)) * 60.0)
	return fmt.Sprintf("%d %s à %02dh%02d", targetDay.Day(), moisFrancais[targetDay.Month()], h, m), round(freeWD)
}

func buildIndicateur(libelle string, qse, te float64, year int, workingDays []time.Time) DepassementIndicateur {
	ratio := 0.0
	if te > 0 {
		ratio = qse / te
	}
	calStr, calFree := formatDepassementCalendaire(ratio, year)
	wdStr, wdFree := formatDepassementOuvre(ratio, workingDays)
	return DepassementIndicateur{
		Libelle:              libelle,
		MontantQSE:           round(qse),
		MontantTE:            round(te),
		RatioPct:             round(ratio * 100.0),
		EcartAnnuel:          round(qse - te),
		DateCalendaire:       calStr,
		JoursGratuitsCal:     calFree,
		DateOuvree:           wdStr,
		JoursGratuitsOuvres:  wdFree,
		JoursOuvresReference: len(workingDays),
	}
}

type reformeScenario struct {
	libelle     string
	hausseBrute float64
	gainNet     float64
}

func buildProjections(baseQSE, baseTE float64, year int, workingDays []time.Time, scenarios []reformeScenario) []DepassementProjection {
	if baseTE <= 0 || len(scenarios) == 0 {
		return nil
	}
	baseRatio := baseQSE / baseTE
	totalCal := float64(daysInYear(year))
	totalWD := float64(len(workingDays))
	baseFreeCal := totalCal * (1.0 - math.Min(baseRatio, 1.0))
	baseFreeWD := totalWD * (1.0 - math.Min(baseRatio, 1.0))

	var out []DepassementProjection
	for _, sc := range scenarios {
		q1 := baseQSE + sc.gainNet
		r1 := q1 / baseTE
		calStr, _ := formatDepassementCalendaire(r1, year)
		wdStr, _ := formatDepassementOuvre(r1, workingDays)
		freeCal1 := totalCal * (1.0 - math.Min(r1, 1.0))
		freeWD1 := totalWD * (1.0 - math.Min(r1, 1.0))
		out = append(out, DepassementProjection{
			Libelle:             sc.libelle,
			HausseBrute:         sc.hausseBrute,
			GainNetAnnuel:       round(sc.gainNet),
			MontantQSE:          round(q1),
			MontantTE:           round(baseTE),
			RatioPct:            round(r1 * 100.0),
			EcartResiduel:       round(q1 - baseTE),
			DateCalendaire:      calStr,
			DateOuvree:          wdStr,
			JoursRegagnesCal:    round(baseFreeCal - freeCal1),
			JoursRegagnesOuvres: round(baseFreeWD - freeWD1),
		})
	}
	return out
}

func computePeriode(titre, sousTitre string, items []*DashboardData, calYear int, wdPeriode int, scenarios []reformeScenario, exclureSft bool, neutraliserMutuelle bool) *DepassementPeriode {
	if len(items) == 0 {
		return nil
	}
	var qseBrut, qseNetReel, qseNetRec, teBrut, teNet float64
	for _, d := range items {
		mutuelleAdj := 0.0
		if neutraliserMutuelle {
			mutuelleAdj = d.ImpactNetPscAlan
		}
		if exclureSft {
			bareme := GetBaremeSocial(extractYear(d.Date))
			sftNet := d.Sft * (1.0 - (bareme.TauxCSGDeductible+bareme.TauxCSGNonDeductible+bareme.TauxCRDS)*bareme.AbattementFraisPro)
			qseBrut += d.BrutTotal - d.Sft
			qseNetReel += d.NetAvantImpot + mutuelleAdj - sftNet
			teBrut += d.SimulatedBrutBaseTE + d.SimulatedIndemnitaireTE
		} else {
			qseBrut += d.BrutTotal
			qseNetReel += d.NetAvantImpot + mutuelleAdj
			teBrut += d.SimulatedBrutBaseTE + d.SimulatedIndemnitaireTE + d.Sft
		}
		if d.NetRecurrentSymetrique > 0 {
			qseNetRec += d.NetRecurrentSymetrique
		} else {
			qseNetRec += d.NetRecurrent
		}
		teNet += d.SimulatedNetTE
	}

	wdCal := GetWorkingDays(
		time.Date(calYear, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(calYear, time.December, 31, 0, 0, 0, 0, time.UTC),
	)
	if wdPeriode <= 0 {
		wdPeriode = len(wdCal)
	}

	return &DepassementPeriode{
		Titre:              titre,
		SousTitre:          sousTitre,
		AnneeCalendrier:    calYear,
		JoursCalendaires:   daysInYear(calYear),
		JoursOuvres:        len(wdCal),
		JoursOuvresPeriode: wdPeriode,
		BrutGlobal:         buildIndicateur("Brut global", qseBrut, teBrut, calYear, wdCal),
		NetReel:            buildIndicateur("Net réel", qseNetReel, teNet, calYear, wdCal),
		NetRecurrentSym:    buildIndicateur("Net récurrent symétrique", qseNetRec, teNet, calYear, wdCal),
		ProjectionsNetReel: buildProjections(qseNetReel, teNet, calYear, wdCal, scenarios),
		ProjectionsNetRec:  buildProjections(qseNetRec, teNet, calYear, wdCal, scenarios),
	}
}

// CalculerJourDepassementAvecConfig calcule le rapport du « Jour du dépassement salarial »
// à partir des données réelles consolidées et du profil configuré (QSE multi-catégories ou hors QSE).
func CalculerJourDepassementAvecConfig(allData []*DashboardData, config AppConfig) *JourDepassementReport {
	if len(allData) == 0 {
		return nil
	}
	NormalizeConfig(&config)

	sorted := make([]*DashboardData, len(allData))
	copy(sorted, allData)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Date < sorted[j].Date
	})

	last := sorted[len(sorted)-1]
	quotiteRef := ResolveQuotiteMois(last.QuotiteDetectee, config)
	if last.QuotiteAppliquee > 0 && config.QuotiteAuto {
		quotiteRef = last.QuotiteAppliquee
	}
	var scenarios []reformeScenario
	var gainNetBase, gainNetRisque float64

	if config.StatutAgent == "QSE" {
		socleH, varH, gainRisque, _ := CalculerReformeHaussesParMillesime(config.ReformeMillesime, config.Etablissement, config.CategorieQSE, true, 0.0)
		socleH, varH, gainRisque, _ = ProratiserHaussesReforme(socleH, varH, gainRisque, 0.0, quotiteRef)
		hausseBase := socleH + varH
		hausseRisque := hausseBase + gainRisque

		tibRef := last.TraitementBrut
		primesRef := last.IsrFixe + last.IsrSujetion + last.PrimeRisque
		sftRef := last.Sft
		baseNet := CalculerNetQSEParAnneeEtQuotite(DernierMillesime, tibRef, primesRef, sftRef, quotiteRef).NetAPayer
		gainNetBase = (CalculerNetQSEParAnneeEtQuotite(DernierMillesime, tibRef, primesRef+hausseBase/12.0, sftRef, quotiteRef).NetAPayer - baseNet) * 12.0

		scenarios = append(scenarios, reformeScenario{
			libelle:     fmt.Sprintf("Réforme socle et variable (+%.0f € brut)", hausseBase),
			hausseBrute: hausseBase,
			gainNet:     gainNetBase,
		})
		if gainRisque > 0 {
			gainNetRisque = (CalculerNetQSEParAnneeEtQuotite(DernierMillesime, tibRef, primesRef+hausseRisque/12.0, sftRef, quotiteRef).NetAPayer - baseNet) * 12.0
			scenarios = append(scenarios, reformeScenario{
				libelle:     fmt.Sprintf("Réforme avec prime de risque (+%.0f € brut)", hausseRisque),
				hausseBrute: hausseRisque,
				gainNet:     gainNetRisque,
			})
		}
	}

	report := &JourDepassementReport{
		ReformeMillesime:     config.ReformeMillesime,
		GainNetReformeBase:   round(gainNetBase),
		GainNetReformeRisque: round(gainNetRisque),
		GainNet820:           round(gainNetBase),
		GainNet3320:          round(gainNetRisque),
	}

	byYear := make(map[int][]*DashboardData)
	for _, d := range sorted {
		y := extractYear(d.Date)
		byYear[y] = append(byYear[y], d)
	}
	latestFullYear := 0
	for y, list := range byYear {
		if len(list) == 12 && y > latestFullYear {
			latestFullYear = y
		}
	}
	if latestFullYear > 0 {
		report.AnneeCivile = computePeriode(
			fmt.Sprintf("Année civile %d", latestFullYear),
			fmt.Sprintf("Janvier à décembre %d (données réelles)", latestFullYear),
			byYear[latestFullYear],
			latestFullYear,
			0,
			scenarios,
			config.ExclureSft,
			config.NeutraliserMutuelle,
		)
	}

	if len(sorted) >= 12 {
		last12 := sorted[len(sorted)-12:]
		firstDateStr := last12[0].Date
		lastDateStr := last12[len(last12)-1].Date
		tStart, err1 := time.Parse("2006-01", firstDateStr)
		tEnd, err2 := time.Parse("2006-01", lastDateStr)
		wdPeriode := 0
		calYear := extractYear(lastDateStr)
		if err1 == nil && err2 == nil {
			endOfMonth := tEnd.AddDate(0, 1, -1)
			wdPeriode = len(GetWorkingDays(tStart, endOfMonth))
		}
		report.DouzeMoisGliss = computePeriode(
			"12 derniers mois glissants",
			fmt.Sprintf("%s à %s (bulletins réels hors simulation)", firstDateStr, lastDateStr),
			last12,
			calYear,
			wdPeriode,
			scenarios,
			config.ExclureSft,
			config.NeutraliserMutuelle,
		)
	}

	return report
}

// CalculerJourDepassement conserve la signature v0.1.1 avec le profil par défaut (QSE B1 / TE, réforme 2026-07).
func CalculerJourDepassement(allData []*DashboardData) *JourDepassementReport {
	cfg := defaultAppConfig()
	cfg.ReformeMillesime = "2026-07"
	return CalculerJourDepassementAvecConfig(allData, cfg)
}
