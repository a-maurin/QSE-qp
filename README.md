# Tableau de bord des salaires (QSE-qp)

## Présentation générale

QSE-qp est un outil autonome d'analyse et de projection des bulletins de paie issus de l'espace ENSAP. Il est destiné aux agents sous Quasi-Statut de l'Environnement (QSE) et permet d'évaluer l'évolution des rémunérations nettes, de simuler l'impact d'une titularisation dans le corps des Techniciens de l'Environnement (TE) de la fonction publique d'État, et de mesurer le pouvoir d'achat en euros constants à l'aide des indices d'inflation de l'INSEE.

L'ensemble des traitements est exécuté localement sur la machine de l'utilisateur. Aucune donnée personnelle issue des bulletins de paie n'est transmise vers l'extérieur.

## Utilisation

Le programme fonctionne sous Windows et Linux.

### Procédure de mise à jour des bulletins

1. Télécharger les nouveaux bulletins de paie au format PDF depuis le portail ENSAP (https://ensap.gouv.fr) sans modifier leur nom d'origine.
2. Laisser les fichiers dans le répertoire des téléchargements par défaut ou les déposer dans le dossier `fichiers_sources`.
3. Lancer l'exécution du programme :
   - Sous Windows : exécuter `Lancer_QSE-qp.bat` ou double-cliquer sur `vGO\QSE-qp.exe`.
   - Sous Linux : exécuter `./Lancer_QSE-qp.sh` ou lancer le binaire `./vGO/QSE-qp` (le paquet système `poppler-utils` fournissant la commande `pdftotext` doit être installé).
4. Le logiciel analyse les fichiers PDF, télécharge les derniers indices mensuels de l'INSEE, génère la page `index.html` et ouvre automatiquement le tableau de bord dans le navigateur.

Il est également possible de glisser-déposer un ensemble de bulletins PDF directement sur l'exécutable pour traiter des fichiers situés dans un dossier spécifique.

## Moteur de calcul et règles de paie

Les calculs s'appuient sur les barèmes statutaires et les taux de cotisations applicables au 1er janvier 2026.

### Régime contractuel QSE

- Traitement indiciaire brut (TIB) : produit de l'indice majoré par la valeur unitaire du point d'indice de la fonction publique.
- Brut global : somme du traitement indiciaire brut et des primes ou indemnités.
- CSG et CRDS : prélèvement de 9,70 % (dont 6,80 % de CSG déductible, 2,40 % de CSG non déductible et 0,50 % de CRDS) assis sur 98,25 % du brut global au titre de l'abattement pour frais professionnels.
- Sécurité sociale (URSSAF) : cotisation salariale de 6,90 % sur la part de rémunération plafonnée au plafond mensuel de la sécurité sociale (PMSS), majorée de 0,40 % sur l'intégralité du traitement brut.
- Retraite complémentaire IRCANTEC : prélèvement de 2,84 % sur la tranche A (assiette inférieure ou égale au PMSS) et de 7,06 % sur la tranche B (assiette excédant le PMSS).

### Simulation titulaire TE

La simulation reconstruit le bulletin de paie sous statut de fonctionnaire titulaire de l'État :

- Brut global : traitement indiciaire brut, primes (RIFSEEP) et nouvelle bonification indiciaire (NBI) éventuelle.
- CSG et CRDS : taux identique de 9,70 % appliqué sur 98,25 % du brut global.
- Pension civile : retenue pour pension civile de 11,10 % assise exclusivement sur le traitement indiciaire brut et la NBI. Les primes et indemnités ne sont pas assujetties à la pension civile.
- Retraite additionnelle de la fonction publique (RAFP) : cotisation salariale de 5,00 % prélevée sur le montant des primes, avec une assiette maximale plafonnée à 20 % du traitement indiciaire brut. Ce plafonnement de l'assiette indemnitaire constitue l'écart structurel de rémunération nette entre le régime contractuel QSE et le régime titulaire TE à niveau de brut équivalent.

### Indicateurs de pouvoir d'achat et lissage

- Correction de l'inflation : rapprochement de chaque période de paie avec la série chronologique de l'indice des prix à la consommation (IPC hors tabac, ensemble des ménages) publiée par l'INSEE, permettant la conversion des montants nominaux en euros constants.
- Lissage sur 12 mois : afin de neutraliser la distorsion introduite par les versements indemnitaires non récurrents ou les régularisations de fin d'année, l'indicateur d'évolution du salaire net compare la moyenne glissante des 12 derniers mois à celle des 12 premiers mois observés.

## Paramétrage et diagnostic

- Fichier de configuration : le fichier `vGO/config.txt` permet de redéfinir le chemin d'accès au répertoire contenant les bulletins de paie et de modifier le port d'écoute du serveur local.
- Disponibilité réseau : l'actualisation de l'indice des prix nécessite un accès à internet. En cas d'indisponibilité du réseau, les salaires bruts et nets restent calculés et affichés sans mise à jour du coefficient d'inflation.
- Journal d'exécution : les étapes d'analyse des fichiers PDF et les anomalies éventuelles sont enregistrées dans le fichier `vGO/qse-qp_debug.log`.

## Développement et architecture technique

### Environnement requis

- Go version 1.22.2 ou supérieure.
- Sous Linux : paquet `poppler-utils`.

### Organisation du code source dans le répertoire vGO

- `payroll.go` : fonctions de calcul des cotisations salariales QSE, simulation indiciaire du corps TE et application des barèmes d'avancement.
- `pdf.go` : extraction de texte à partir des fichiers PDF, détection des rubriques de paie et normalisation des périodes.
- `server.go` : serveur HTTP local, routage des requêtes de l'interface et intégration des données dans `template.html`.
- `config.go` : lecture et écriture des paramètres du fichier `config.txt`.
- `types.go` : définition des structures de données (bulletins, indices INSEE, paramètres de simulation).

### Commandes de test et de compilation

- Lancement de la suite de tests unitaires :
  ```bash
  cd vGO && go test -v
  ```
- Exécution directe en mode développement :
  ```bash
  cd vGO && go run .
  ```
- Empaquetage universel de distribution :
  - Sous Windows : exécuter `create_pack.bat`.
  - Sous Linux : exécuter `./create_pack.sh`.
  Ces scripts compilent les deux exécutables Windows et Linux sans symboles de débogage (`-ldflags "-s -w"`), assemblent les ressources (`template.html`, `grille_te.csv`, scripts de lancement) et génèrent l'archive autonome `QSE-qp_pack.zip`.

## Licence et mentions légales

Ce programme est un logiciel libre distribué sous les termes de la Licence Publique Générale GNU (GNU General Public License v3 ou version ultérieure).

Conformément au paragraphe 7b de la licence GNU GPL v3, toute copie, redistribution ou modification de ce logiciel doit impérativement préserver la mention légale suivante dans les fichiers sources et dans l'interface utilisateur :

> QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3

- Auteur : Aguirre MAURIN
- Courriel : aguirre.maurin@murena.io
- Texte intégral : consulter le fichier [LICENSE](file:///media/e357/Windows/Users/aguirre.maurin/Documents/personnel/projets/salaire_qse/LICENSE).
