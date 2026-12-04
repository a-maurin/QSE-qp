# Tableau de bord des salaires (QSE-qp)

## Présentation générale

QSE-qp est un outil autonome d'analyse et de projection des bulletins de paie issus de l'espace ENSAP. Conçu à l'origine pour les agents sous Quasi-Statut de l'Environnement (QSE), la version **v0.2** s'adresse désormais à l'ensemble des agents contractuels de l'OFB :

- **Toutes les catégories du Quasi-Statut Environnement** (`C1`, `C2`, `B1`, `B2`, `A1`, `A2`, `A+1`, `A+2`), avec comparaison au choix parmi **9 corps titulaires** (30 grades vérifiés sur le référentiel de référence CISIRH juillet 2026) : `TE`, `ATE`, `TSDD`, `SACDD`, `IAE`, `ITPE`, `AAE`, `IPEF` et `AAAE/ATAE`.
- **Les contractuels de droit commun** (décret n° 86-83) et les **contrats de projet**, y compris en rémunération « tout indiciaire » sans ISR grâce au mode de comparaison manuel par **échelon cible**.
- **La prise en compte des temps partiels** avec auto-détection mensuelle de la quotité (`50 %` à `100 %`, `80 %` rémunéré `6/7e`, `90 %` rémunéré `32/35e`), application du **PMSS plein** (non proratisé, conforme à la paie DGFiP/ENSAP), maintien intégral du CIA dès 80 % et possibilité de forçage manuel dans le paramétrage.
- **La mutuelle obligatoire PSC / ALAN 2026** : prise en compte de la retenue salariale ALAN et option « Neutraliser la mutuelle obligatoire PSC/ALAN dans le comparatif » activée par défaut pour préserver l'équité face au titulaire, sans modifier le Net Payé réel.
- **Le parseur ENSAP v2** : réconciliation automatique de chaque bulletin contre `TOTAUX DU MOIS`, table de codes externalisée (`vGO/data/codes_ensap.json`), bandeau discret non bloquant pour signaler un éventuel nouveau code ENSAP sans donnée personnelle, et protection de l'INM titulaire lors des mois à retenue.

Le tableau de bord permet de suivre l'évolution des rémunérations nettes, de simuler l'écart face à un corps titulaire équivalent, d'estimer l'effet des projets de réforme QSE et de mesurer le pouvoir d'achat en euros constants à l'aide des indices d'inflation de l'INSEE.

**Aucune connaissance en informatique ou en programmation n'est nécessaire pour l'utiliser.** L'ensemble des traitements est exécuté 100 % localement et hors-ligne sur votre ordinateur : aucun appel réseau n'est émis avec vos données, et le cache local `v2` (`cache_extractions.json`) ne stocke plus aucun texte brut ni donnée personnelle (nom, NIR, adresse, IBAN).

---

## Installation pas à pas (Windows et Linux)

Si vous n'avez jamais utilisé GitHub, ignorez la liste de fichiers affichée au milieu de cette page et suivez simplement les 4 étapes ci-dessous.

### Étape 1 : Télécharger le logiciel

1. Sur la droite de cette page GitHub, repérez la rubrique **Releases** (ou *Versions*) et cliquez sur la dernière version disponible.
   *(Sur un petit écran, cette rubrique se trouve parfois tout en bas de la page.)*
2. En bas de la page qui s'ouvre, cliquez sur **Assets** pour dérouler la liste des fichiers si elle n'est pas déjà ouverte.
3. Cliquez sur **`QSE-qp_pack.zip`** pour lancer le téléchargement. Le fichier s'enregistre dans votre dossier **Téléchargements**.

### Étape 2 : Décompresser le fichier téléchargé

> **Important :** ne lancez jamais le logiciel directement depuis l'intérieur du fichier `.zip` (le dossier avec une fermeture éclair), sinon le programme ne pourra pas fonctionner correctement.

**Sous Windows :**
1. Ouvrez votre dossier **Téléchargements**.
2. Faites un **clic droit** sur le fichier `QSE-qp_pack.zip` (ou `QSE-qp_pack`).
3. Cliquez sur **Extraire tout...**
4. Choisissez un emplacement simple où ranger le logiciel (par exemple dans votre dossier **Documents**), puis cliquez sur **Extraire**.
5. Un nouveau dossier normal nommé `QSE-qp` est créé : c'est celui que vous utiliserez désormais.

**Sous Linux :**
1. Ouvrez votre dossier **Téléchargements**.
2. Faites un **clic droit** sur `QSE-qp_pack.zip` puis cliquez sur **Extraire ici** (ou déplacez le dossier extrait dans vos **Documents**).
3. Installez une seule fois le petit utilitaire de lecture PDF (`poppler-utils`) en ouvrant un terminal et en tapant :
   ```bash
   sudo apt install poppler-utils
   ```
   *(Commande valable pour Ubuntu, Linux Mint et Debian. Votre mot de passe de session vous sera demandé.)*

### Étape 3 : Récupérer vos bulletins de paie sur ENSAP

1. Connectez-vous à votre espace personnel sur [ensap.gouv.fr](https://ensap.gouv.fr), rubrique **Ma rémunération**.
2. Téléchargez vos bulletins de paie au format PDF **sans modifier leur nom d'origine**.
3. Laissez-les simplement dans votre dossier **Téléchargements**, ou copiez-les dans le sous-dossier **`fichiers_sources`** qui se trouve à l'intérieur du dossier `QSE-qp` que vous venez d'extraire.

### Étape 4 : Lancer le programme pour la première fois

**Sous Windows :**
1. Ouvrez le dossier `QSE-qp` que vous avez extrait à l'étape 2.
2. Double-cliquez sur le fichier **`Lancer_QSE-qp.bat`** *(si Windows masque les extensions, il s'affiche simplement sous le nom `Lancer_QSE-qp` avec une icône d'engrenages)*.
   *Alternative : vous pouvez aussi ouvrir le sous-dossier `vGO` et double-cliquer sur `QSE-qp.exe`.*
3. **Si un écran bleu « Windows a protégé votre ordinateur » apparaît :** c'est normal. Comme QSE-qp est un logiciel libre et gratuit développé de manière indépendante, il ne dispose pas d'une signature payante Microsoft. Cliquez sur **Informations complémentaires**, puis sur **Exécuter quand même**.
4. Une fenêtre noire apparaît quelques secondes le temps d'analyser vos PDF et de récupérer les derniers indices d'inflation de l'INSEE, puis **votre tableau de bord s'ouvre automatiquement dans votre navigateur internet**.

**Sous Linux :**
1. Ouvrez le dossier `QSE-qp` extrait.
2. Double-cliquez sur **`Lancer_QSE-qp.sh`** (et choisissez *Exécuter* si le système vous le demande), ou ouvrez un terminal dans ce dossier et tapez :
   ```bash
   chmod +x Lancer_QSE-qp.sh vGO/QSE-qp
   ./Lancer_QSE-qp.sh
   ```
3. Le logiciel analyse vos bulletins et **ouvre automatiquement le tableau de bord (`index.html`) dans votre navigateur**.

---

## Utilisation au quotidien

### Mettre à jour le tableau de bord chaque mois

Une fois l'installation effectuée, la mise à jour prend quelques secondes :
1. Téléchargez votre nouveau bulletin de paie PDF sur [ensap.gouv.fr](https://ensap.gouv.fr) sans le renommer.
2. Laissez-le dans votre dossier **Téléchargements** (ou déposez-le dans `fichiers_sources`).
3. Double-cliquez sur **`Lancer_QSE-qp.bat`** (Windows) ou **`Lancer_QSE-qp.sh`** (Linux). Le tableau de bord s'actualise automatiquement.

> **Astuce :** si vos bulletins sont rangés ailleurs sur votre ordinateur, vous pouvez aussi les sélectionner ensemble puis les **glisser-déposer** directement sur l'exécutable (`vGO\QSE-qp.exe` sous Windows ou `vGO/QSE-qp` sous Linux).

### Dépannage rapide

- **La fenêtre noire se ferme tout de suite ou un message d'erreur apparaît :** vérifiez que vous avez bien **extrait** le dossier (Étape 2) et que vous ne lancez pas le fichier depuis l'archive `.zip`.
- **Aucun bulletin n'est détecté :** vérifiez que vos fichiers sont bien au format PDF, qu'ils proviennent d'ENSAP sans avoir été renommés, et qu'ils se trouvent dans **Téléchargements** ou dans **`fichiers_sources`**.
- **Vous n'avez pas de connexion internet :** le logiciel fonctionne intégralement hors ligne (Chart.js et Marked.js sont embarqués localement, sans appel Google Fonts). Vos salaires, graphiques et l'aide intégrée s'affichent normalement ; seule l'actualisation en ligne des derniers indices d'inflation INSEE est mise en pause (le cache et la table embarquée prennent le relais).

---

## Choisir sa configuration selon son statut

Le profil actif se règle directement depuis le bouton **Paramétrage** du tableau de bord (ou dans `vGO/config.txt`, en vous inspirant de `vGO/config.txt.dist`) :

- **Agent QSE B1 comparé au corps TE (profil par défaut)** : statut `QSE`, catégorie `B1`, corps cible `TE` (`B1`, groupe `G3`, mode `INM`), réforme QSE réglée sur le cadrage actualisé `2026-11` (bascule possible sur les propositions initiales `2026-07`).
- **Agent QSE A1 comparé au corps IAE** : statut `QSE`, catégorie `A1`, corps cible `IAE` (`IAE`, service `TERRITORIAL` groupe `G4` ou `NATIONAL` groupe `G3-2`, mode `INM`). En catégorie A et A+, la prime de risque de 3 600 €/an étant déjà perçue dans le QSE actuel, la simulation n'ajoute pas de second scénario de prime de risque.
- **Contrat de projet (ou décret 86-83) rémunéré « tout indiciaire »** : statut `CONTRAT_PROJET` (ou `DECRET_86_83`), corps cible adapté (par exemple `AAE` ou `ITPE`), mode de comparaison `ECHELON` avec sélection de l'échelon cible. Les cartes et projections propres à la réforme QSE sont alors masquées automatiquement.

Les référentiels de barèmes (`grilles_indiciaires.json`, `rifseep_ofb.json`, `qse_referentiel.json` et `codes_ensap.json`) sont embarqués directement dans l'exécutable pour une autonomie totale. Ils sont également fournis dans `vGO/data/` : toute modification locale de ces fichiers est prise en compte au lancement sans avoir à recompiler le programme.

## Moteur de calcul et règles de paie

Les calculs s'appuient sur une historisation annuelle des barèmes statutaires et des taux de cotisations (millésimes 2024 à 2026) afin d'appliquer à chaque bulletin le régime social en vigueur à sa date d'émission. Le moteur intègre également le calcul natif du « Jour du dépassement salarial » face au corps titulaire sélectionné.

### Régime contractuel (QSE, décret 86-83 et contrats de projet)

- Traitement indiciaire brut (TIB) : produit de l'indice majoré par la valeur unitaire du point d'indice de la fonction publique, ajusté selon la quotité de temps de travail (`6/7e` à 80 %, `32/35e` à 90 %, prorata direct en dessous de 80 %).
- Brut global : somme du traitement indiciaire brut et des primes ou indemnités.
- CSG et CRDS : prélèvement de 9,70 % (dont 6,80 % de CSG déductible, 2,40 % de CSG non déductible et 0,50 % de CRDS) assis sur 98,25 % du brut global au titre de l'abattement pour frais professionnels.
- Sécurité sociale (URSSAF) : cotisation salariale de 6,90 % sur la part de rémunération plafonnée au plafond mensuel de la sécurité sociale (**PMSS plein**, non proratisé en cas de temps partiel conformément à la paie DGFiP/ENSAP), majorée de 0,40 % sur l'intégralité du traitement brut.
- Mutuelle obligatoire PSC / ALAN 2026 : prise en compte de la retenue salariale ALAN avec option de neutralisation activée par défaut dans le comparatif titulaire, sans altérer le Net Payé réel.
- Retraite complémentaire IRCANTEC : prélèvement historisé sur la tranche A (`2,80 %` en 2024–2025, `2,84 %` à compter du 1er janvier 2026 sur l'assiette inférieure ou égale au PMSS) et sur la tranche B (`6,95 %` en 2024–2025, `7,06 %` à compter du 1er janvier 2026 sur l'assiette excédant le PMSS).
- Projections de réforme QSE : deux millésimes sont sélectionnables pour les agents QSE (`2026-11` par défaut correspondant au cadrage actualisé de novembre 2026, et `2026-07` en option pour les propositions initiales de juillet 2026).

### Simulation titulaire (9 corps FPE)

La simulation reconstruit le bulletin de paie sous statut de fonctionnaire titulaire de l'État pour le corps et le grade cibles choisis (`TE`, `ATE`, `TSDD`, `SACDD`, `IAE`, `ITPE`, `AAE`, `IPEF`, `AAAE/ATAE`) :

- Brut global : traitement indiciaire brut (y compris chevrons hors-échelle `HEA` pour les grades concernés), primes (RIFSEEP) et nouvelle bonification indiciaire (NBI) éventuelle.
- Régimes RIFSEEP et CIA : application de la note de gestion `2022-23` pour les corps `TE` et `ATE` (IFSE mensuelle par grade, échelon et groupe, compléments RIFSEEP étendus et barème CIA par poste et performance) et de la note de gestion `2025-08` pour les autres corps (IFSE annuelle par grade, groupe et type de service `Territorial` ou `National`, compléments RIFSEEP étendus et CIA par niveau de corps). Le CIA est maintenu intégralement dès 80 % de quotité et proratisé uniquement en dessous de 80 %.
- CSG et CRDS : taux identique de 9,70 % appliqué sur 98,25 % du brut global.
- Pension civile : retenue pour pension civile de 11,10 % assise exclusivement sur le traitement indiciaire brut et la NBI. Les primes et indemnités ne sont pas assujetties à la pension civile.
- Retraite additionnelle de la fonction publique (RAFP) : cotisation salariale de 5,00 % prélevée sur le montant des primes, avec une assiette maximale plafonnée à 20 % du traitement indiciaire brut. Ce plafonnement de l'assiette indemnitaire constitue l'écart structurel de rémunération nette entre le régime contractuel et le régime titulaire à niveau de brut équivalent.

### Indicateurs de pouvoir d'achat et lissage

- Correction de l'inflation : rapprochement de chaque période de paie avec la série chronologique de l'indice des prix à la consommation (IPC hors tabac, ensemble des ménages) publiée par l'INSEE, permettant la conversion des montants nominaux en euros constants.
- Lissage sur 12 mois : afin de neutraliser la distorsion introduite par les versements indemnitaires non récurrents ou les régularisations de fin d'année, l'indicateur d'évolution du salaire net compare la moyenne glissante des 12 derniers mois à celle des 12 premiers mois observés.
- Jour du dépassement salarial : calcul natif en jours calendaires et en jours ouvrés (hors week-ends et jours fériés légaux français) de la date à partir de laquelle l'agent contractuel perçoit une rémunération cumulée inférieure à celle du fonctionnaire titulaire équivalent, sur la dernière année civile complète et sur les 12 derniers mois glissants réels (strictement isolés de la simulation prospective).

## Paramétrage et diagnostic

- Fichier de configuration : le fichier `vGO/config.txt` permet de personnaliser le profil agent, le comparateur titulaire, les primes additionnelles (`PRIME=`) et le dossier source de téléchargement (`DOWNLOADS_DIR=`). Les bulletins consolidés sont stockés dans `fichiers_sources/` et le serveur local écoute automatiquement sur un port éphémère libre de `127.0.0.1` (jamais exposé sur le réseau).
- Disponibilité réseau : l'actualisation de l'indice des prix depuis l'INSEE nécessite un accès à internet. En cas d'indisponibilité du réseau, le tableau de bord reste 100 % fonctionnel grâce aux bibliothèques embarquées et au cache IPC local.
- Journal d'exécution et cache local : les étapes d'analyse des fichiers PDF et les anomalies éventuelles sont enregistrées dans `vGO/qse-qp_debug.log` (sans montants de salaire ni chemins nominatifs). Le cache local `v2` (`vGO/cache_extractions.json`) ne conserve aucun texte brut ni donnée personnelle, et un bandeau discret signale dans l'interface toute rubrique ENSAP inconnue détectée.

### Limites connues

- L'indemnité de résidence (zones 1 et 2) n'est pas modélisée dans le comparateur titulaire.
- Les primes ou indemnités spécifiques absentes des rubriques ENSAP reconnues par défaut doivent être déclarées dans `vGO/config.txt` via des directives `PRIME=code;libellé;taux_net;exceptionnelle`.
- Le cadrage de réforme QSE `2026-11` repose sur les montants OFB publiés ; pour les agents PNx/Conservatoire, le millésime `2026-07` reste sélectionnable.

## Développement et architecture technique

### Environnement requis

- Go version 1.22.2 ou supérieure.
- Sous Linux : paquet `poppler-utils`.
- Pour compiler l'exécutable Windows (`QSE-qp.exe`) depuis les sources : placer préalablement les binaires Poppler Windows (`poppler-24.02.0`) dans `vGO/utils/` (dossier ignoré par Git et embarqué via `//go:embed utils/*`).

### Organisation du code source dans le répertoire vGO

- `payroll.go` : fonctions de calcul des cotisations salariales contractuelles (barèmes sociaux et IRCANTEC A/B historisés), solveur unifié multi-corps FPE, gestion des temps partiels et application des barèmes de réforme QSE.
- `referentiel.go` et `data/*.json` : chargement des quatre référentiels JSON (`grilles_indiciaires.json`, `rifseep_ofb.json`, `qse_referentiel.json`, `codes_ensap.json`) embarqués dans le binaire et surchargeables localement.
- `assets/payroll.js` : miroir JavaScript du moteur de paie Go pour les simulations instantanées et le fonctionnement 100 % hors-ligne du tableau de bord.
- `depassement.go` : calcul natif du « Jour du dépassement salarial » (jours fériés légaux français, jours ouvrés, dates calendaires et ouvrées sur l'année civile complète et les 12 mois glissants réels).
- `pdf.go` : parseur ENSAP v2 avec extraction des rubriques, réconciliation automatique contre `TOTAUX DU MOIS`, normalisation des périodes et cache v2 sans texte brut ni PII.
- `server.go` : serveur HTTP local, routage des requêtes de l'interface et injection des données et référentiels JSON dans `template.html`.
- `config.go` : lecture et écriture des paramètres du fichier `config.txt`.
- `types.go` : définition des structures de données (bulletins, indices INSEE, paramètres de simulation).

### Commandes de test et de compilation

- Lancement de la suite de tests unitaires et du détecteur de courses :
  ```bash
  cd vGO && go vet ./... && go test -race -cover ./...
  ```
- Contrôle de parité Go ↔ JS (18 profils) et recette export PDF monopage A4 paysage (7 et 8 cartes) :
  ```bash
  ./scripts/test_parity.sh
  python3 scripts/check_print_pdf.py
  ```
- Exécution directe en mode développement :
  ```bash
  cd vGO && go run .
  ```
- Empaquetage universel de distribution :
  - Sous Windows : exécuter `create_pack.bat`.
  - Sous Linux : exécuter `./create_pack.sh`.
  Ces scripts compilent les deux exécutables Windows et Linux sans symboles de débogage (`-ldflags "-s -w"`), assemblent les ressources (`LICENSE`, `THIRD_PARTY_NOTICES.txt`, `grille_te.csv`, `data/*.json`, scripts de lancement) et génèrent l'archive autonome `QSE-qp_pack.zip`.
- Maintenance des grilles indiciaires (réservé aux développeurs, non inclus dans le pack) : le script `scripts/sync_cisirh.py` permet de resynchroniser à la demande `vGO/data/grilles_indiciaires.json` depuis l'open data CISIRH publié sur `data.gouv.fr` (`python3 scripts/sync_cisirh.py --dry-run` pour contrôler les écarts sans écrire).

## Licence et mentions légales

Ce programme est un logiciel libre distribué sous les termes de la Licence Publique Générale GNU (GNU General Public License v3 ou version ultérieure).

Conformément au paragraphe 7b de la licence GNU GPL v3, toute copie, redistribution ou modification de ce logiciel doit impérativement préserver la mention légale suivante dans les fichiers sources et dans l'interface utilisateur :

> QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

- Auteur : Aguirre MAURIN
- Courriel : aguirre.maurin@murena.io
- Texte intégral : consulter le fichier [LICENSE](LICENSE) et les notices tierces dans [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt).
