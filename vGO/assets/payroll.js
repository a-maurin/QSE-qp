/*
  Copyright (C) 2026 Maurin Aguirre
  This program is free software: you can redistribute it and/or modify
  it under the terms of the GNU General Public License as published by
  the Free Software Foundation, either version 3 of the License, or
  (at your option) any later version.

  Section 7b Additional Requirement:
  Preservation of Author Attribution and Legal Notices:
  QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3
*/
(function (root, factory) {
    'use strict';
    var api = factory(root);
    if (typeof module === 'object' && module && module.exports) {
        module.exports = api;
    }
    if (root && typeof root === 'object') {
        var keys = Object.keys(api);
        for (var i = 0; i < keys.length; i++) {
            root[keys[i]] = api[keys[i]];
        }
    }
}(typeof globalThis !== 'undefined' ? globalThis : (typeof window !== 'undefined' ? window : this), function (root) {
    'use strict';

    function parseNumOr(raw, fallback) {
        var v = parseFloat(raw);
        return Number.isFinite(v) ? v : fallback;
    }

    function tauxRemunerationQuotite_JS(quotite) {
        var q = parseFloat(quotite);
        if (!q || q <= 0 || q >= 100) return 1.0;
        if (Math.abs(q - 80.0) < 0.01) return 6.0 / 7.0;
        if (Math.abs(q - 90.0) < 0.01) return 32.0 / 35.0;
        return q / 100.0;
    }

    function getPointIndice_JS(annee) {
        var y = parseInt(annee, 10) || 2026;
        if (y <= 2021) return 4.68602;
        if (y === 2022) return 4.85003;
        return 4.92278;
    }

    function getBaremeSocial_JS(annee) {
        var y = parseInt(annee, 10) || 2026;
        if (y <= 2024) {
            return {
                pmss: 3864.00,
                abattement: 0.9825,
                csgD: 0.0680,
                csgND: 0.0240,
                crds: 0.0050,
                urssafPlaf: 0.0690,
                urssafDeplaf: 0.0040,
                ircantecA: 0.0280,
                ircantecB: 0.0695
            };
        }
        if (y === 2025) {
            return {
                pmss: 3925.00,
                abattement: 0.9825,
                csgD: 0.0680,
                csgND: 0.0240,
                crds: 0.0050,
                urssafPlaf: 0.0690,
                urssafDeplaf: 0.0040,
                ircantecA: 0.0280,
                ircantecB: 0.0695
            };
        }
        return {
            pmss: 4005.00,
            abattement: 0.9825,
            csgD: 0.0680,
            csgND: 0.0240,
            crds: 0.0050,
            urssafPlaf: 0.0690,
            urssafDeplaf: 0.0040,
            ircantecA: 0.0284,
            ircantecB: 0.0706
        };
    }

    function calculerSFT_JS(nbEnfants, tibTempsPlein, pointIndice) {
        var n = parseInt(nbEnfants, 10) || 0;
        if (n <= 0) return 0.0;
        if (n === 1) return 2.29;
        var pt = (pointIndice && pointIndice > 0) ? pointIndice : 4.92278;
        var minTIB = 449.0 * pt;
        var maxTIB = 717.0 * pt;
        var base = Math.max(minTIB, Math.min(maxTIB, parseFloat(tibTempsPlein) || 0));
        if (n === 2) return Math.round((10.67 + 0.03 * base) * 100) / 100;
        if (n === 3) return Math.round((15.24 + 0.08 * base) * 100) / 100;
        return Math.round((15.24 + (n - 3) * 4.57 + (0.08 + (n - 3) * 0.06) * base) * 100) / 100;
    }

    function normalizeGroupeCible_JS(val) {
        var v = String(val || '').trim().toUpperCase().replace(/_/g, '-');
        if (!v) return 'G3';
        if (v.indexOf('G') !== 0) v = 'G' + v;
        var valid = ['G1', 'G2', 'G2-1', 'G2-2', 'G3', 'G3-1', 'G3-2', 'G4'];
        return valid.indexOf(v) !== -1 ? v : 'G3';
    }

    function groupeToJSONKey_JS(val) {
        return normalizeGroupeCible_JS(val).replace(/^G/, '');
    }

    function calculerReformeHausses_JS(cfg, qseReferentiel) {
        var refSource = qseReferentiel || (root ? root.QSE_REFERENTIEL : null);
        var catCode = (cfg.CATEGORIE_QSE || 'B1').toUpperCase();
        var cats = refSource && refSource.categories ? refSource.categories : null;
        var cat = (cats && (cats[catCode] || cats['B1'])) || null;
        if (!cat) {
            return {
                socle: 0,
                variable: 0,
                gainRisque: 0,
                primeRisqueActuelle: 0,
                primeRisqueReforme: 0,
                modulation: cfg.REFORME_MODULATION || 0
            };
        }
        var isPnx = cfg.ETABLISSEMENT === 'PNX_CONSERVATOIRE' || cfg.ETABLISSEMENT === 'PNX' || cfg.ETABLISSEMENT === 'CONSERVATOIRE';
        var millesime = cfg.REFORME_MILLESIME || '2026-11';
        var mod = parseFloat(cfg.REFORME_MODULATION) || 0;
        if (millesime === '2026-07' && cat.reforme_2026_07) {
            var r07 = cat.reforme_2026_07;
            return {
                socle: isPnx ? r07.hausse_socle_pnx : r07.hausse_socle_ofb,
                variable: r07.hausse_part_variable,
                gainRisque: cfg.REFORME_PRIME_RISQUE ? r07.gain_prime_risque : 0,
                primeRisqueActuelle: r07.prime_risque_actuelle || 0,
                primeRisqueReforme: r07.prime_risque_reforme || 0,
                gainRisquePotentiel: r07.gain_prime_risque || 0,
                modulation: mod
            };
        }
        var r11 = cat.reforme_2026_11 || cat.reforme_2026_07;
        var socle11 = (isPnx && r11.hausse_socle_pnx > 0) ? r11.hausse_socle_pnx : (r11.hausse_socle_ofb || 0);
        return {
            socle: socle11,
            variable: r11.hausse_part_variable || 0,
            gainRisque: cfg.REFORME_PRIME_RISQUE ? (r11.gain_prime_risque || 0) : 0,
            primeRisqueActuelle: r11.prime_risque_actuelle || 0,
            primeRisqueReforme: r11.prime_risque_reforme || 0,
            gainRisquePotentiel: r11.gain_prime_risque || 0,
            modulation: mod,
            pnxFallbackOfb: isPnx && millesime === '2026-11' && !(r11.hausse_socle_pnx > 0)
        };
    }

    function proratiserHaussesReforme_JS(ref, quotite) {
        var q = parseNumOr(quotite, 100.0);
        var tauxRem = tauxRemunerationQuotite_JS(q);
        var varProrata = (q > 0 && q < 80.0) ? ref.variable * (q / 100.0) : ref.variable;
        return Object.assign({}, ref, {
            socle: ref.socle * tauxRem,
            variable: varProrata,
            gainRisque: ref.gainRisque * tauxRem,
            modulation: ref.modulation * tauxRem
        });
    }

    function calculerCiaProfil_JS(cfg, rifseepOfb) {
        var mode = (cfg.TE_CIA_MODE || 'BAREME').toUpperCase();
        if (mode === 'CUSTOM') return parseFloat(cfg.TE_CIA_ANNUEL) || 0;
        var corps = (cfg.CORPS_CIBLE || 'TE').toUpperCase();
        var grade = (cfg.GRADE_CIBLE || 'B1').toUpperCase();
        var perf = Math.max(1, Math.min(5, parseInt(cfg.TE_CIA_NIVEAU_PERF, 10) || 3));
        var rifSource = rifseepOfb || (root ? root.RIFSEEP_OFB : null);
        var rCorps = rifSource && rifSource.corps ? rifSource.corps[corps] : null;
        var ciaAnnuel = 0;

        if (corps === 'TE' || corps === 'ATE') {
            var poste = (cfg.TE_CIA_NIVEAU_POSTE || 'D').toUpperCase();
            var montants = rCorps && rCorps.cia && rCorps.cia.bareme_annuel && rCorps.cia.bareme_annuel[poste]
                ? rCorps.cia.bareme_annuel[poste].montants
                : null;
            if (Array.isArray(montants) && montants.length >= perf) {
                ciaAnnuel = montants[perf - 1];
            }
        } else if (rCorps && rCorps.cia && rCorps.cia.niveaux) {
            var rGrade = rCorps.grades ? rCorps.grades[grade] : null;
            var nivKey = (rGrade && rGrade.niveau_cia) ? rGrade.niveau_cia : 'ensemble_grades';
            var srvKey = (cfg.TYPE_SERVICE || 'TERRITORIAL').toUpperCase();
            var nivObj = rCorps.cia.niveaux[nivKey];
            var niv3 = (nivObj && nivObj[srvKey] && nivObj[srvKey].montant_niveau3) ? nivObj[srvKey].montant_niveau3 : 0;
            var paliers = [0.0, 0.5, 1.0, 1.25, 1.5];
            ciaAnnuel = niv3 * paliers[perf - 1];
        }

        var q = parseFloat(cfg.QUOTITE) || 100.0;
        if (q > 0 && q < 80.0) {
            ciaAnnuel = ciaAnnuel * (q / 100.0);
        }
        return ciaAnnuel;
    }

    function resolveIfseServiceTable_JS(ifseAnnuel, groupeKey, service) {
        if (!ifseAnnuel) return 0;
        var candidates = [groupeKey];
        if (groupeKey === '2') candidates.push('2-1', '2-2');
        else if (groupeKey === '3') candidates.push('3-1', '3-2');
        else if (groupeKey === '2-1') candidates.push('2', '2-2');
        else if (groupeKey === '2-2') candidates.push('2', '2-1');
        else if (groupeKey === '3-1') candidates.push('3', '3-2');
        else if (groupeKey === '3-2') candidates.push('3', '3-1');
        else if (groupeKey === '4') candidates.push('3-2', '3-1', '3');
        candidates.push('3', '3-2', '3-1', '2', '2-2', '2-1', '1');
        var otherService = service === 'NATIONAL' ? 'TERRITORIAL' : 'NATIONAL';
        for (var i = 0; i < candidates.length; i++) {
            var k = candidates[i];
            var m = ifseAnnuel[k];
            if (m) {
                if (m[service] !== null && m[service] !== undefined) return m[service] / 12.0;
                if (m[otherService] !== null && m[otherService] !== undefined) return m[otherService] / 12.0;
            }
        }
        return 0;
    }

    function resoudreProfilTitulaire_JS(cfg, inmAgent, pointIndice, grillesIndiciaires, rifseepOfb) {
        var corps = (cfg.CORPS_CIBLE || 'TE').toUpperCase();
        var grade = (cfg.GRADE_CIBLE || 'B1').toUpperCase();
        var groupe = normalizeGroupeCible_JS(cfg.GROUPE_CIBLE || 'G3');
        var groupeKey = groupeToJSONKey_JS(groupe);
        var service = (cfg.TYPE_SERVICE || 'TERRITORIAL').toUpperCase();
        var modeComp = (cfg.MODE_COMPARAISON || 'INM').toUpperCase();
        var quotite = parseFloat(cfg.QUOTITE) || 100.0;
        var tauxRem = tauxRemunerationQuotite_JS(quotite);

        var grillesSource = grillesIndiciaires || (root ? root.GRILLES_INDICIAIRES : null);
        var rifSource = rifseepOfb || (root ? root.RIFSEEP_OFB : null);

        var gCorps = grillesSource && grillesSource.corps ? grillesSource.corps[corps] : null;
        var gGrade = gCorps && gCorps.grades ? gCorps.grades[grade] : null;
        if (!gGrade || !Array.isArray(gGrade.echelons) || gGrade.echelons.length === 0) {
            return null;
        }

        var selected = gGrade.echelons[gGrade.echelons.length - 1];
        if (modeComp === 'ECHELON') {
            var idx = Math.max(0, Math.min(gGrade.echelons.length - 1, (parseInt(cfg.ECHELON_CIBLE, 10) || 1) - 1));
            selected = gGrade.echelons[idx];
        } else {
            for (var i = 0; i < gGrade.echelons.length; i++) {
                var ech = gGrade.echelons[i];
                if (ech.inm >= inmAgent) {
                    selected = ech;
                    break;
                }
            }
        }

        var tibTP = (selected.traitement_annuel_brut && selected.traitement_annuel_brut > 0)
            ? ((selected.traitement_annuel_brut / 12.0) * (pointIndice > 0 && pointIndice < 4.92278 ? (pointIndice / 4.92278) : 1.0))
            : (selected.inm * pointIndice);
        if (!(selected.traitement_annuel_brut > 0) && pointIndice >= 4.92 && selected.inm > 0 && selected.inm <= 370 && tibTP < 1823.03) {
            tibTP = 1823.03;
        }

        var ifseTP = 0;
        var complTP = 0;
        var rCorps = rifSource && rifSource.corps ? rifSource.corps[corps] : null;
        var rGrade = rCorps && rCorps.grades ? rCorps.grades[grade] : null;
        if (rCorps && rGrade) {
            if (rCorps.mode_ifse === 'par_grade_echelon_groupe') {
                var echRow = rGrade.echelons_mensuel ? rGrade.echelons_mensuel[String(selected.echelon)] : null;
                if (echRow) {
                    var baseKey = groupeKey.split('-')[0];
                    var keys = [baseKey, '3', '2', '1'];
                    for (var j = 0; j < keys.length; j++) {
                        if (echRow[keys[j]] !== undefined) {
                            ifseTP = echRow[keys[j]];
                            break;
                        }
                    }
                }
            } else {
                ifseTP = resolveIfseServiceTable_JS(rGrade.ifse_annuel, groupeKey, service);
            }
            var comp = (cfg.TE_COMPLEMENT || 'NONE').toUpperCase();
            if (comp !== 'NONE') {
                if (rGrade.complements_mensuel && rGrade.complements_mensuel[comp] !== undefined) {
                    complTP = rGrade.complements_mensuel[comp];
                } else if (rCorps.complements_annuels) {
                    var ca = rCorps.complements_annuels;
                    var flatVal = ca[comp.toLowerCase()];
                    if (typeof flatVal === 'number') {
                        complTP = flatVal / 12.0;
                    } else if (comp === 'IDF_TRANSITOIRE_AVANT_2021' && ca.idf_transitoire_avant_2021 && typeof ca.idf_transitoire_avant_2021[grade] === 'number') {
                        complTP = ca.idf_transitoire_avant_2021[grade] / 12.0;
                    } else if (comp.indexOf(':') !== -1) {
                        var parts = comp.split(':', 2);
                        var prefix = parts[0];
                        var subKey = parts[1];
                        var subObj = ca[prefix.toLowerCase()];
                        if (subObj && typeof subObj[subKey.toLowerCase()] === 'number') {
                            complTP = subObj[subKey.toLowerCase()] / 12.0;
                        }
                    }
                }
            }
        }

        var ciaAnnuel = calculerCiaProfil_JS(cfg, rifSource);
        return {
            corps: corps,
            grade: grade,
            groupe: groupe,
            service: service,
            echelon: selected.echelon,
            inm: selected.inm,
            tib: tibTP * tauxRem,
            ifseBase: ifseTP * tauxRem,
            complement: complTP * tauxRem,
            ciaAnnuel: ciaAnnuel,
            ciaMensuel: ciaAnnuel / 12.0,
            grilleNonVerifiee: !(gGrade.meta && gGrade.meta.verifie_100pct)
        };
    }

    function calculerNetTE_JS(tib, primes, sft, nbi, customRates) {
        var rates = customRates || {
            abattement: 0.9825,
            csgD: 0.0680,
            csgND: 0.0240,
            crds: 0.0050,
            pensionCivile: 0.1110,
            rafp: 0.0500
        };
        var brutGlobal = tib + primes + sft + nbi;
        var assietteCSG = brutGlobal * rates.abattement;
        var assiettePension = tib + nbi;
        var plafondRAFP = tib * 0.20;
        var assietteRAFP = Math.min(primes + sft, plafondRAFP);

        var csgD = assietteCSG * rates.csgD;
        var csgND = assietteCSG * rates.csgND;
        var crds = assietteCSG * rates.crds;
        var pensionCivile = assiettePension * rates.pensionCivile;
        var rafp = assietteRAFP * rates.rafp;

        var totalRetenues = csgD + csgND + crds + pensionCivile + rafp;
        return {
            brutGlobal: brutGlobal,
            totalRetenues: totalRetenues,
            netAPayer: brutGlobal - totalRetenues
        };
    }

    function calculerNetQSE_JS(tib, primes, sft, customRates, quotite, annee) {
        var rates = customRates || getBaremeSocial_JS(annee || 2026);
        void quotite;
        // Constat empirique ENSAP (QSE_A_TP50) : PMSS plein quel que soit le temps partiel.
        var pmss = rates.pmss;
        var brutHorsSft = tib + primes;
        var brutGlobal = brutHorsSft + sft;
        var assietteCSG = brutGlobal * rates.abattement;
        var partPlafonnee = Math.min(brutHorsSft, pmss);
        var partTrancheB = Math.min(Math.max(0, brutHorsSft - pmss), 7.0 * pmss);

        var csgD = assietteCSG * rates.csgD;
        var csgND = assietteCSG * rates.csgND;
        var crds = assietteCSG * rates.crds;
        var urssafPlaf = partPlafonnee * rates.urssafPlaf;
        var urssafDeplaf = brutHorsSft * rates.urssafDeplaf;
        var ircantecA = partPlafonnee * rates.ircantecA;
        var ircantecB = partTrancheB * rates.ircantecB;

        var totalRetenues = csgD + csgND + crds + urssafPlaf + urssafDeplaf + ircantecA + ircantecB;
        return {
            brutGlobal: brutGlobal,
            totalRetenues: totalRetenues,
            netAPayer: brutGlobal - totalRetenues
        };
    }

    function resolveQuotiteMois_JS(d, quotiteAuto, quotiteManuelle) {
        if (quotiteAuto && d && d.quotite_detectee > 0 && d.quotite_detectee <= 100.0) {
            return d.quotite_detectee;
        }
        var q = parseFloat(quotiteManuelle);
        if (Number.isFinite(q) && q > 0 && q <= 100.0) {
            return q;
        }
        return 100.0;
    }

    return {
        parseNumOr: parseNumOr,
        tauxRemunerationQuotite_JS: tauxRemunerationQuotite_JS,
        getTauxRemunerationQuotite_JS: tauxRemunerationQuotite_JS,
        getPointIndice_JS: getPointIndice_JS,
        getBaremeSocial_JS: getBaremeSocial_JS,
        getBaremeSocialAnnee_JS: getBaremeSocial_JS,
        calculerSFT_JS: calculerSFT_JS,
        normalizeGroupeCible_JS: normalizeGroupeCible_JS,
        groupeToJSONKey_JS: groupeToJSONKey_JS,
        calculerReformeHausses_JS: calculerReformeHausses_JS,
        proratiserHaussesReforme_JS: proratiserHaussesReforme_JS,
        calculerCiaProfil_JS: calculerCiaProfil_JS,
        resolveIfseServiceTable_JS: resolveIfseServiceTable_JS,
        resoudreProfilTitulaire_JS: resoudreProfilTitulaire_JS,
        calculerNetTE_JS: calculerNetTE_JS,
        calculerNetQSE_JS: calculerNetQSE_JS,
        resolveQuotiteMois_JS: resolveQuotiteMois_JS
    };
}));
