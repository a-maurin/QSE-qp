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
	"time"
)

type PrimeConfig struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	NetRate     float64 `json:"net_rate"`
	Exceptional bool    `json:"exceptional"`
}

type ManualCorrection struct {
	NetPaye       *float64 `json:"net_paye,omitempty"`
	NetSocial     *float64 `json:"net_social,omitempty"`
	NetAvantImpot *float64 `json:"net_avant_impot,omitempty"`
	Comment       string   `json:"comment,omitempty"`
}

type AppConfig struct {
	DownloadsDir          string                      `json:"downloads_dir"`
	Etablissement         string                      `json:"etablissement"`
	CategorieQSE          string                      `json:"categorie_qse"`
	TeGradeCible          string                      `json:"te_grade_cible"`
	TeGroupeCible         int                         `json:"te_groupe_cible"`
	TeComplement          string                      `json:"te_complement"`
	TeCiaMode             string                      `json:"te_cia_mode"`
	TeCiaNiveauPoste      string                      `json:"te_cia_niveau_poste"`
	TeCiaNiveauPerf       int                         `json:"te_cia_niveau_perf"`
	TeTauxNet             float64                     `json:"te_taux_net"`
	TeCiaAnnuel           float64                     `json:"te_cia_annuel"`
	ExclureSft            bool                        `json:"exclure_sft"`
	AjusterAcompte        bool                        `json:"ajuster_acompte"`
	ReformeHausseSocle    float64                     `json:"reforme_hausse_socle"`
	ReformeHausseVariable float64                     `json:"reforme_hausse_variable"`
	ReformePrimeRisque    bool                        `json:"reforme_prime_risque"`
	ReformeModulation     float64                     `json:"reforme_modulation"`
	SimIndice             *float64                    `json:"sim_indice,omitempty"`
	SimSft                *float64                    `json:"sim_sft,omitempty"`
	SimIsr                *float64                    `json:"sim_isr,omitempty"`
	SimTauxPas            *float64                    `json:"sim_taux_pas,omitempty"`
	Primes                []PrimeConfig               `json:"primes"`
	Corrections           map[string]ManualCorrection `json:"corrections"`
}

type DashboardData struct {
	Date                    string  `json:"date"`
	MonthYear               string  `json:"month_year"`
	TraitementBrut          float64 `json:"traitement_brut"`
	IsrFixe                 float64 `json:"isr_fixe"`
	IsrResultats            float64 `json:"isr_resultats"`
	Sft                     float64 `json:"sft"`
	Primes                  float64 `json:"primes"`
	PrimesPonctuelles       float64 `json:"primes_ponctuelles"`
	BrutTotal               float64 `json:"brut_total"`
	NetAvantImpot           float64 `json:"net_avant_impot"`
	NetSocial               float64 `json:"net_social"`
	ImpotSource             float64 `json:"impot_source"`
	NetPaye                 float64 `json:"net_paye"`
	Ipc                     *float64 `json:"ipc"`
	PointIndice             float64 `json:"point_indice"`
	SmicNet                 float64 `json:"smic_net"`
	NetRecurrent            float64 `json:"net_recurrent"`
	NoteCorrection          string  `json:"note_correction,omitempty"`
	NoteLissage             string  `json:"note_lissage,omitempty"`
	NoteAlerte              string  `json:"note_alerte,omitempty"`
	SimulatedNetQSE         float64 `json:"simulated_net_qse"`
	SimulatedNetTE          float64 `json:"simulated_net_te"`
	SimulatedBrutBaseTE     float64 `json:"simulated_brut_base_te"`
	SimulatedIndemnitaireTE float64 `json:"simulated_indemnitaire_te"`
	SimulatedIfseTE         float64 `json:"simulated_ifse_te"`
	SimulatedComplTE        float64 `json:"simulated_compl_te"`
	SimulatedCiaTE          float64 `json:"simulated_cia_te"`
}

type TEConfig struct {
	Grade    string  `json:"grade"`
	Echelon  int     `json:"echelon"`
	InmQSE   int     `json:"inm_qse"`
	InmTE    int     `json:"inm_te"`
	IfseG1   float64 `json:"ifse_g1"`
	IfseG2   float64 `json:"ifse_g2"`
	IfseG3   float64 `json:"ifse_g3"`
	ComplIDF float64 `json:"compl_idf"`
	ComplBMI float64 `json:"compl_bmi"`
}

type SimulationOverrides struct {
	Indice  *float64 `json:"indice,omitempty"`
	Sft     *float64 `json:"sft,omitempty"`
	Isr     *float64 `json:"isr,omitempty"`
	TauxPas *float64 `json:"taux_pas,omitempty"`
}

type ResultatCalcul struct {
	BrutGlobal    float64 `json:"brut_global"`
	TotalRetenues float64 `json:"total_retenues"`
	NetAPayer     float64 `json:"net_a_payer"`
}

type ReformeBaremeItem struct {
	SocleOfb     float64 `json:"socle_ofb"`
	SoclePnx     float64 `json:"socle_pnx"`
	PartVariable float64 `json:"part_variable"`
	PrimeRisque  float64 `json:"prime_risque"`
}

type PDFCacheEntry struct {
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
	Text    string    `json:"text"`
}

type AppCache struct {
	Files    map[string]PDFCacheEntry `json:"files"`
	InseeIPC map[string]float64       `json:"insee_ipc"`
}
