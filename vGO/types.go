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

const (
	CacheVersionCurrent  = 2
	ParserVersionCurrent = 4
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
	StatutAgent           string                      `json:"statut_agent"`
	CategorieQSE          string                      `json:"categorie_qse"`
	CorpsCible            string                      `json:"corps_cible"`
	GradeCible            string                      `json:"grade_cible"`
	GroupeCible           string                      `json:"groupe_cible"`
	TypeService           string                      `json:"type_service"`
	ModeComparaison       string                      `json:"mode_comparaison"`
	EchelonCible          int                         `json:"echelon_cible"`
	Quotite               float64                     `json:"quotite"`
	QuotiteAuto           bool                        `json:"quotite_auto"`
	ReformeMillesime      string                      `json:"reforme_millesime"`
	GrilleNonVerifiee     bool                        `json:"grille_non_verifiee"`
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
	NeutraliserMutuelle   bool                        `json:"neutraliser_mutuelle"`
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
	Date                    string   `json:"date"`
	MonthYear               string   `json:"month_year"`
	TraitementBrut          float64  `json:"traitement_brut"`
	IsrFixe                 float64  `json:"isr_fixe"`
	IsrSujetion             float64  `json:"isr_sujetion,omitempty"`
	IsrResultats            float64  `json:"isr_resultats"`
	IsrResultatsNet         float64  `json:"isr_resultats_net"`
	PrimeRisque             float64  `json:"prime_risque,omitempty"`
	Sft                     float64  `json:"sft"`
	Primes                  float64  `json:"primes"`
	FraisExoneres           float64  `json:"frais_exoneres"`
	IndCompCsg              float64  `json:"ind_comp_csg"`
	ParticipationPscOptions float64  `json:"participation_psc_options"`
	MutuelleSalariale       float64  `json:"mutuelle_salariale"`
	MutuelleEmployeur       float64  `json:"mutuelle_employeur"`
	ImpactNetPscAlan        float64  `json:"impact_net_psc_alan"`
	QuotiteDetectee         float64            `json:"quotite_detectee,omitempty"`
	QuotiteAppliquee        float64            `json:"quotite_appliquee"`
	InmEntete               int                `json:"inm_entete,omitempty"`
	TotalBrutBulletin       float64            `json:"total_brut_bulletin,omitempty"`
	TotalRetenuesBulletin   float64            `json:"total_retenues_bulletin,omitempty"`
	RubriquesInconnues      []RubriqueInconnue `json:"rubriques_inconnues,omitempty"`
	PrimesPonctuelles       float64  `json:"primes_ponctuelles"`
	PrimesPonctuellesNet    float64  `json:"primes_ponctuelles_net"`
	BrutTotal               float64  `json:"brut_total"`
	NetAvantImpot           float64  `json:"net_avant_impot"`
	NetSocial               float64  `json:"net_social"`
	ImpotSource             float64  `json:"impot_source"`
	NetPaye                 float64  `json:"net_paye"`
	Ipc                     *float64 `json:"ipc"`
	PointIndice             float64  `json:"point_indice"`
	SmicNet                 float64  `json:"smic_net"`
	NetRecurrent            float64  `json:"net_recurrent"`
	NetRecurrentSymetrique  float64  `json:"net_recurrent_symetrique"`
	NetFixeMensuel          float64  `json:"net_fixe_mensuel"`
	NoteCorrection          string   `json:"note_correction,omitempty"`
	NoteLissage             string   `json:"note_lissage,omitempty"`
	NoteAlerte              string   `json:"note_alerte,omitempty"`
	GrilleNonVerifiee       bool     `json:"grille_non_verifiee,omitempty"`
	CorpsCible              string   `json:"corps_cible,omitempty"`
	GradeCible              string   `json:"grade_cible,omitempty"`
	EchelonTitulaire        int      `json:"echelon_titulaire,omitempty"`
	SimulatedNetQSE         float64  `json:"simulated_net_qse"`
	SimulatedNetTE          float64  `json:"simulated_net_te"`
	SimulatedNetTEFixe      float64  `json:"simulated_net_te_fixe"`
	SimulatedBrutBaseTE     float64  `json:"simulated_brut_base_te"`
	SimulatedIndemnitaireTE float64  `json:"simulated_indemnitaire_te"`
	SimulatedIfseTE         float64  `json:"simulated_ifse_te"`
	SimulatedComplTE        float64  `json:"simulated_compl_te"`
	SimulatedCiaTE          float64  `json:"simulated_cia_te"`
	OrigCaptured            bool     `json:"-"`
	OrigNetPaye             float64  `json:"-"`
	OrigNetSocial           float64  `json:"-"`
	OrigNetAvantImpot       float64  `json:"-"`
	OrigPrimesSoumises      float64  `json:"-"`
}

type BaremeSocial struct {
	Annee                 int     `json:"annee"`
	PMSS                  float64 `json:"pmss"`
	AbattementFraisPro    float64 `json:"abattement_frais_pro"`
	TauxCSGDeductible     float64 `json:"taux_csg_deductible"`
	TauxCSGNonDeductible  float64 `json:"taux_csg_non_deductible"`
	TauxCRDS              float64 `json:"taux_crds"`
	TauxUrssafPlafonnee   float64 `json:"taux_urssaf_plafonnee"`
	TauxUrssafDeplafonnee float64 `json:"taux_urssaf_deplafonnee"`
	TauxIrcantecTrA       float64 `json:"taux_ircantec_tr_a"`
	TauxIrcantecTrB       float64 `json:"taux_ircantec_tr_b"`
	TauxPensionCivile     float64 `json:"taux_pension_civile"`
	TauxRAFP              float64 `json:"taux_rafp"`
}

type SimulationProspective struct {
	Active              bool           `json:"active"`
	MoisReference       string         `json:"mois_reference"`
	DateReference       string         `json:"date_reference"`
	InmReel             int            `json:"inm_reel"`
	InmSimule           int            `json:"inm_simule"`
	EchelonTEReel       int            `json:"echelon_te_reel"`
	EchelonTESimule     int            `json:"echelon_te_simule"`
	Overrides           SimulationOverrides `json:"overrides"`
	MoisReel            *DashboardData `json:"mois_reel,omitempty"`
	MoisProjete         *DashboardData `json:"mois_projete,omitempty"`
	DeltaBrutQSE        float64        `json:"delta_brut_qse"`
	DeltaNetQSE         float64        `json:"delta_net_qse"`
	DeltaBrutTE         float64        `json:"delta_brut_te"`
	DeltaNetTE          float64        `json:"delta_net_te"`
}

type DepassementIndicateur struct {
	Libelle              string  `json:"libelle"`
	MontantQSE           float64 `json:"montant_qse"`
	MontantTE            float64 `json:"montant_te"`
	RatioPct             float64 `json:"ratio_pct"`
	EcartAnnuel          float64 `json:"ecart_annuel"`
	DateCalendaire       string  `json:"date_calendaire"`
	JoursGratuitsCal     float64 `json:"jours_gratuits_cal"`
	DateOuvree           string  `json:"date_ouvree"`
	JoursGratuitsOuvres  float64 `json:"jours_gratuits_ouvres"`
	JoursOuvresReference int     `json:"jours_ouvres_reference"`
}

type DepassementProjection struct {
	Libelle             string  `json:"libelle"`
	HausseBrute         float64 `json:"hausse_brute"`
	GainNetAnnuel       float64 `json:"gain_net_annuel"`
	MontantQSE          float64 `json:"montant_qse"`
	MontantTE           float64 `json:"montant_te"`
	RatioPct            float64 `json:"ratio_pct"`
	EcartResiduel       float64 `json:"ecart_residuel"`
	DateCalendaire      string  `json:"date_calendaire"`
	DateOuvree          string  `json:"date_ouvree"`
	JoursRegagnesCal    float64 `json:"jours_regagnes_cal"`
	JoursRegagnesOuvres float64 `json:"jours_regagnes_ouvres"`
}

type DepassementPeriode struct {
	Titre               string                  `json:"titre"`
	SousTitre           string                  `json:"sous_titre"`
	AnneeCalendrier     int                     `json:"annee_calendrier"`
	JoursCalendaires    int                     `json:"jours_calendaires"`
	JoursOuvres         int                     `json:"jours_ouvres"`
	JoursOuvresPeriode  int                     `json:"jours_ouvres_periode"`
	BrutGlobal          DepassementIndicateur   `json:"brut_global"`
	NetReel             DepassementIndicateur   `json:"net_reel"`
	NetRecurrentSym     DepassementIndicateur   `json:"net_recurrent_symetrique"`
	ProjectionsNetReel  []DepassementProjection `json:"projections_net_reel"`
	ProjectionsNetRec   []DepassementProjection `json:"projections_net_recurrent"`
}

type JourDepassementReport struct {
	AnneeCivile          *DepassementPeriode `json:"annee_civile,omitempty"`
	DouzeMoisGliss       *DepassementPeriode `json:"douze_mois_glissants,omitempty"`
	ReformeMillesime     string              `json:"reforme_millesime,omitempty"`
	GainNetReformeBase   float64             `json:"gain_net_reforme_base"`
	GainNetReformeRisque float64             `json:"gain_net_reforme_risque"`
	GainNet820           float64             `json:"gain_net_820"`
	GainNet3320          float64             `json:"gain_net_3320"`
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

type RubriqueInconnue struct {
	Code    string  `json:"code"`
	Libelle string  `json:"libelle"`
	Montant float64 `json:"montant"`
}

type ParsedRubrique struct {
	Code    string  `json:"code"`
	Libelle string  `json:"libelle"`
	Colonne string  `json:"colonne"`
	Montant float64 `json:"montant"`
}

type ParsedBulletin struct {
	Rubriques             []ParsedRubrique `json:"rubriques"`
	TotalBrutBulletin     float64          `json:"total_brut_bulletin"`
	TotalRetenuesBulletin float64          `json:"total_retenues_bulletin"`
	TotalPatronalBulletin float64          `json:"total_patronal_bulletin"`
	NetAvantImpot         *float64         `json:"net_avant_impot,omitempty"`
	NetSocial             *float64         `json:"net_social,omitempty"`
	ImpotSource           *float64         `json:"impot_source,omitempty"`
	NetPaye               *float64         `json:"net_paye,omitempty"`
	QuotiteDetectee       float64          `json:"quotite_detectee,omitempty"`
	InmEntete             int              `json:"inm_entete,omitempty"`
	TexteIllisible        bool             `json:"texte_illisible,omitempty"`
}

type PDFCacheEntry struct {
	SHA256        string          `json:"sha256"`
	Size          int64           `json:"size"`
	ModTime       time.Time       `json:"mod_time"`
	ParserVersion int             `json:"parser_version"`
	Parsed        *ParsedBulletin `json:"parsed"`
}

type AppCache struct {
	CacheVersion int                      `json:"cache_version"`
	Files        map[string]PDFCacheEntry `json:"files"`
	InseeIPC     map[string]float64       `json:"insee_ipc"`
}
