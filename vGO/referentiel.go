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
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

//go:embed data/qse_referentiel.json
var embeddedQSEReferentiel []byte

//go:embed data/rifseep_ofb.json
var embeddedRifseepOFB []byte

//go:embed data/grilles_indiciaires.json
var embeddedGrillesIndiciaires []byte

//go:embed data/codes_ensap.json
var embeddedCodesENSAP []byte

type CodesENSAP struct {
	Version     int                 `json:"version"`
	Description string              `json:"description,omitempty"`
	Categories  map[string][]string `json:"categories"`
}

type QSEActuel struct {
	SocleOFB                   float64 `json:"socle_ofb"`
	PartSujetion               float64 `json:"part_sujetion"`
	PartVariableRef            float64 `json:"part_variable_ref"`
	PartVariablePlafondGestion float64 `json:"part_variable_plafond_gestion"`
	PlafondReglementaire       float64 `json:"plafond_reglementaire"`
	ComplementMaxAvecSujetion  float64 `json:"complement_max_avec_sujetion"`
	ComplementMaxSansSujetion  float64 `json:"complement_max_sans_sujetion"`
	PrimeRisqueActuelle        float64 `json:"prime_risque_actuelle"`
}

type QSEReforme202607 struct {
	HausseSocleOFB      float64 `json:"hausse_socle_ofb"`
	HausseSoclePNX      float64 `json:"hausse_socle_pnx"`
	HaussePartVariable  float64 `json:"hausse_part_variable"`
	PrimeRisqueActuelle float64 `json:"prime_risque_actuelle"`
	PrimeRisqueReforme  float64 `json:"prime_risque_reforme"`
	GainPrimeRisque     float64 `json:"gain_prime_risque"`
}

type QSEReforme202611 struct {
	SocleOFB             float64 `json:"socle_ofb"`
	HausseSocleOFB       float64 `json:"hausse_socle_ofb"`
	HausseSoclePNX       float64 `json:"hausse_socle_pnx,omitempty"`
	PartVariableRef      float64 `json:"part_variable_ref"`
	HaussePartVariable   float64 `json:"hausse_part_variable"`
	PartVariableMax      float64 `json:"part_variable_max"`
	PlafondReglementaire float64 `json:"plafond_reglementaire"`
	PrimeRisqueActuelle  float64 `json:"prime_risque_actuelle"`
	PrimeRisqueReforme   float64 `json:"prime_risque_reforme"`
	GainPrimeRisque      float64 `json:"gain_prime_risque"`
}

type QSECategorie struct {
	Code                       string          `json:"code"`
	Libelle                    string          `json:"libelle"`
	CategorieStatutaire        string          `json:"categorie_statutaire"`
	CorpsTitulaireDefaut       string          `json:"corps_titulaire_defaut"`
	GradeTitulaireDefaut       string          `json:"grade_titulaire_defaut"`
	CorpsTitulairesCompatibles []string        `json:"corps_titulaires_compatibles"`
	Actuel2025                 QSEActuel       `json:"actuel_2025"`
	Reforme202607              QSEReforme202607 `json:"reforme_2026_07"`
	Reforme202611              QSEReforme202611 `json:"reforme_2026_11"`
}

type QSEReferentiel struct {
	Categories map[string]QSECategorie `json:"categories"`
}

type EchelonIfseMensuel struct {
	Groupes map[string]float64
	Annuel  map[string]float64
}

func (e *EchelonIfseMensuel) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	e.Groupes = make(map[string]float64)
	e.Annuel = make(map[string]float64)
	for k, v := range raw {
		if k == "annuel_note_2022_23" {
			_ = json.Unmarshal(v, &e.Annuel)
			continue
		}
		var val float64
		if err := json.Unmarshal(v, &val); err == nil {
			e.Groupes[k] = val
		}
	}
	return nil
}

func (e EchelonIfseMensuel) MarshalJSON() ([]byte, error) {
	out := make(map[string]interface{}, len(e.Groupes)+1)
	for k, v := range e.Groupes {
		out[k] = v
	}
	if len(e.Annuel) > 0 {
		out["annuel_note_2022_23"] = e.Annuel
	}
	return json.Marshal(out)
}

type RifseepGrade struct {
	Code               string                         `json:"code"`
	Libelle            string                         `json:"libelle"`
	NiveauCIA          string                         `json:"niveau_cia,omitempty"`
	EchelonsMensuel    map[string]EchelonIfseMensuel  `json:"echelons_mensuel,omitempty"`
	ComplementsMensuel map[string]float64             `json:"complements_mensuel,omitempty"`
	IfseAnnuel         map[string]map[string]*float64 `json:"ifse_annuel,omitempty"`
}

type CiaBaremePoste struct {
	Libelle  string    `json:"libelle"`
	Montants []float64 `json:"montants"`
}

type CiaServiceMontant struct {
	MontantEnveloppe float64 `json:"montant_enveloppe"`
	MontantNiveau3   float64 `json:"montant_niveau3"`
}

type CiaConfig struct {
	Mode         string                                  `json:"mode"`
	Paliers      []int                                   `json:"paliers,omitempty"`
	BaremeAnnuel map[string]CiaBaremePoste               `json:"bareme_annuel,omitempty"`
	Niveaux      map[string]map[string]CiaServiceMontant `json:"niveaux,omitempty"`
}

type RifseepCorps struct {
	Code               string                  `json:"code"`
	Libelle            string                  `json:"libelle"`
	Categorie          string                  `json:"categorie"`
	Source             string                  `json:"source"`
	ModeIfse           string                  `json:"mode_ifse"`
	Groupes            []string                `json:"groupes"`
	Services           []string                `json:"services,omitempty"`
	Grades             map[string]RifseepGrade `json:"grades"`
	ComplementsAnnuels map[string]interface{}  `json:"complements_annuels,omitempty"`
	Cia                CiaConfig               `json:"cia"`
}

type RifseepMeta struct {
	PaliersCIA202508 map[string]float64 `json:"paliers_cia_2025_08"`
}

type RifseepReferentiel struct {
	Meta  RifseepMeta             `json:"meta"`
	Corps map[string]RifseepCorps `json:"corps"`
}

type GradeMeta struct {
	Source       string `json:"source"`
	DateEffet    string `json:"date_effet"`
	Verifie100Pct bool  `json:"verifie_100pct"`
	Notes        string `json:"notes"`
}

type EchelonGrille struct {
	Echelon               int     `json:"echelon"`
	INM                   int     `json:"inm"`
	Chevron               string  `json:"chevron,omitempty"`
	TraitementAnnuelBrut  float64 `json:"traitement_annuel_brut,omitempty"`
}

type GradeGrille struct {
	Code     string          `json:"code"`
	Libelle  string          `json:"libelle"`
	Meta     GradeMeta       `json:"meta"`
	Echelons []EchelonGrille `json:"echelons"`
}

type CorpsGrille struct {
	Code    string                 `json:"code"`
	Libelle string                 `json:"libelle"`
	Grades  map[string]GradeGrille `json:"grades"`
}

type GrillesReferentiel struct {
	Corps map[string]CorpsGrille `json:"corps"`
}

var (
	refMu           sync.RWMutex
	qseRef          *QSEReferentiel
	rifseepRef      *RifseepReferentiel
	grillesRef      *GrillesReferentiel
	codesEnsapRef   *CodesENSAP
	codesEnsapOnce  sync.Once
	referentielsErr error
)

func GetCodesENSAP() *CodesENSAP {
	codesEnsapOnce.Do(func() {
		raw, err := readDataFileWithFallback("codes_ensap.json", embeddedCodesENSAP)
		if err != nil {
			codesEnsapRef = &CodesENSAP{Categories: map[string][]string{}}
			return
		}
		var cfg CodesENSAP
		if err := json.Unmarshal(raw, &cfg); err != nil {
			codesEnsapRef = &CodesENSAP{Categories: map[string][]string{}}
			return
		}
		if cfg.Categories == nil {
			cfg.Categories = map[string][]string{}
		}
		codesEnsapRef = &cfg
	})
	return codesEnsapRef
}

func readDataFileWithFallback(relName string, embedded []byte) ([]byte, error) {
	candidates := []string{
		filepath.Join("data", relName),
		filepath.Join("vGO", "data", relName),
		filepath.Join("..", "vGO", "data", relName),
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append([]string{filepath.Join(exeDir, "data", relName)}, candidates...)
	}
	for _, p := range candidates {
		if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
			return data, nil
		}
	}
	if len(embedded) > 0 {
		return embedded, nil
	}
	return nil, fmt.Errorf("référentiel %s introuvable (disque et embed)", relName)
}

func loadReferentiels() error {
	qseBytes, err := readDataFileWithFallback("qse_referentiel.json", embeddedQSEReferentiel)
	if err != nil {
		return err
	}
	rifBytes, err := readDataFileWithFallback("rifseep_ofb.json", embeddedRifseepOFB)
	if err != nil {
		return err
	}
	grdBytes, err := readDataFileWithFallback("grilles_indiciaires.json", embeddedGrillesIndiciaires)
	if err != nil {
		return err
	}

	var q QSEReferentiel
	if err := json.Unmarshal(qseBytes, &q); err != nil {
		return fmt.Errorf("erreur parsing qse_referentiel.json: %w", err)
	}
	var r RifseepReferentiel
	if err := json.Unmarshal(rifBytes, &r); err != nil {
		return fmt.Errorf("erreur parsing rifseep_ofb.json: %w", err)
	}
	var g GrillesReferentiel
	if err := json.Unmarshal(grdBytes, &g); err != nil {
		return fmt.Errorf("erreur parsing grilles_indiciaires.json: %w", err)
	}

	refMu.Lock()
	qseRef = &q
	rifseepRef = &r
	grillesRef = &g
	referentielsErr = nil
	refMu.Unlock()
	return nil
}

func ensureReferentielsLoaded() {
	refMu.RLock()
	loaded := qseRef != nil && rifseepRef != nil && grillesRef != nil
	refMu.RUnlock()
	if !loaded {
		if err := loadReferentiels(); err != nil {
			refMu.Lock()
			referentielsErr = err
			refMu.Unlock()
		}
	}
}

// NormalizeGroupeCible normalise les codes de groupe de fonctions ("1"->"G1", "2-1"->"G2-1", "G3"->"G3", etc.).
func NormalizeGroupeCible(val string) string {
	v := strings.ToUpper(strings.TrimSpace(val))
	if v == "" {
		return "G3"
	}
	v = strings.ReplaceAll(v, "_", "-")
	if !strings.HasPrefix(v, "G") {
		v = "G" + v
	}
	switch v {
	case "G1", "G2", "G2-1", "G2-2", "G3", "G3-1", "G3-2", "G4":
		return v
	default:
		return "G3"
	}
}

func groupeToJSONKey(groupe string) string {
	g := NormalizeGroupeCible(groupe)
	return strings.TrimPrefix(g, "G")
}

func groupeMajorInt(groupe string) int {
	key := groupeToJSONKey(groupe)
	if idx := strings.Index(key, "-"); idx > 0 {
		key = key[:idx]
	}
	n, err := strconv.Atoi(key)
	if err != nil || n < 1 || n > 4 {
		return 3
	}
	return n
}

func isGradeVerifie100Pct(corps, grade string) bool {
	ensureReferentielsLoaded()
	refMu.RLock()
	defer refMu.RUnlock()
	if grillesRef == nil {
		return false
	}
	c, ok := grillesRef.Corps[strings.ToUpper(strings.TrimSpace(corps))]
	if !ok {
		return false
	}
	g, ok := c.Grades[strings.ToUpper(strings.TrimSpace(grade))]
	if !ok {
		return false
	}
	return g.Meta.Verifie100Pct
}
