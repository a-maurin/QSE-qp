# Tableau de bord des salaires (QSE-qp)

## Présentation générale

QSE-qp est un outil autonome d'analyse et de projection des bulletins de paie issus de l'espace ENSAP. Il est destiné aux agents sous Quasi-Statut de l'Environnement (QSE) et permet d'évaluer l'évolution des rémunérations nettes, de simuler l'impact d'une titularisation dans le corps des Techniciens de l'Environnement (TE) de la fonction publique d'État, et de mesurer le pouvoir d'achat en euros constants à l'aide des indices d'inflation de l'INSEE.

**Aucune connaissance en informatique ou en programmation n'est nécessaire pour l'utiliser.** L'ensemble des traitements est exécuté localement sur votre ordinateur : aucune donnée personnelle issue de vos bulletins de paie n'est envoyée sur internet.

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
- **Vous n'avez pas de connexion internet :** le logiciel fonctionne quand même. Vos salaires bruts et nets s'afficheront normalement, seule la mise à jour des derniers indices d'inflation INSEE sera mise en pause.

---

## Moteur de calcul et règles de paie

Les calculs s'appuient sur une historisation annuelle des barèmes statutaires et des taux de cotisations (millésimes 2024 à 2026) afin d'appliquer à chaque bulletin le régime social en vigueur à sa date d'émission. Le moteur intègre également le calcul natif du « Jour du dépassement salarial » face au comparateur titulaire TE.

### Régime contractuel QSE

- Traitement indiciaire brut (TIB) : produit de l'indice majoré par la valeur unitaire du point d'indice de la fonction publique.
- Brut global : somme du traitement indiciaire brut et des primes ou indemnités.
- CSG et CRDS : prélèvement de 9,70 % (dont 6,80 % de CSG déductible, 2,40 % de CSG non déductible et 0,50 % de CRDS) assis sur 98,25 % du brut global au titre de l'abattement pour frais professionnels.
- Sécurité sociale (URSSAF) : cotisation salariale de 6,90 % sur la part de rémunération plafonnée au plafond mensuel de la sécurité sociale (PMSS annuel), majorée de 0,40 % sur l'intégralité du traitement brut.
- Retraite complémentaire IRCANTEC : prélèvement historisé sur la tranche A (2,80 % jusqu'en 2025, 2,84 % à compter du 1er janvier 2026 sur l'assiette inférieure ou égale au PMSS) et de 7,06 % sur la tranche B (assiette excédant le PMSS).

### Simulation titulaire TE

La simulation reconstruit le bulletin de paie sous statut de fonctionnaire titulaire de l'État :

- Brut global : traitement indiciaire brut, primes (RIFSEEP) et nouvelle bonification indiciaire (NBI) éventuelle.
- CSG et CRDS : taux identique de 9,70 % appliqué sur 98,25 % du brut global.
- Pension civile : retenue pour pension civile de 11,10 % assise exclusivement sur le traitement indiciaire brut et la NBI. Les primes et indemnités ne sont pas assujetties à la pension civile.
- Retraite additionnelle de la fonction publique (RAFP) : cotisation salariale de 5,00 % prélevée sur le montant des primes, avec une assiette maximale plafonnée à 20 % du traitement indiciaire brut. Ce plafonnement de l'assiette indemnitaire constitue l'écart structurel de rémunération nette entre le régime contractuel QSE et le régime titulaire TE à niveau de brut équivalent.

### Indicateurs de pouvoir d'achat et lissage

- Correction de l'inflation : rapprochement de chaque période de paie avec la série chronologique de l'indice des prix à la consommation (IPC hors tabac, ensemble des ménages) publiée par l'INSEE, permettant la conversion des montants nominaux en euros constants.
- Lissage sur 12 mois : afin de neutraliser la distorsion introduite par les versements indemnitaires non récurrents ou les régularisations de fin d'année, l'indicateur d'évolution du salaire net compare la moyenne glissante des 12 derniers mois à celle des 12 premiers mois observés.
- Jour du dépassement salarial : calcul natif en jours calendaires et en jours ouvrés (hors week-ends et jours fériés légaux français) de la date à partir de laquelle l'agent contractuel QSE perçoit une rémunération cumulée inférieure à celle d'un titulaire TE à indice équivalent, sur la dernière année civile complète et sur les 12 derniers mois glissants réels (strictement isolés de la simulation prospective).

## Paramétrage et diagnostic

- Fichier de configuration : le fichier `vGO/config.txt` permet de redéfinir le chemin d'accès au répertoire contenant les bulletins de paie et de modifier le port d'écoute du serveur local.
- Disponibilité réseau : l'actualisation de l'indice des prix nécessite un accès à internet. En cas d'indisponibilité du réseau, les salaires bruts et nets restent calculés et affichés sans mise à jour du coefficient d'inflation.
- Journal d'exécution : les étapes d'analyse des fichiers PDF et les anomalies éventuelles sont enregistrées dans le fichier `vGO/qse-qp_debug.log`.

## Développement et architecture technique

### Environnement requis

- Go version 1.22.2 ou supérieure.
- Sous Linux : paquet `poppler-utils`.

### Organisation du code source dans le répertoire vGO

- `payroll.go` : fonctions de calcul des cotisations salariales QSE (barèmes sociaux historisés), simulation indiciaire du corps TE et application des barèmes d'avancement.
- `depassement.go` : calcul natif du « Jour du dépassement salarial » (jours fériés légaux français, jours ouvrés, dates calendaires et ouvrées sur l'année civile complète et les 12 mois glissants réels).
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
- Texte intégral : consulter le fichier [LICENSE](LICENSE).
