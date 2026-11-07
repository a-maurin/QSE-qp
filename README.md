# Tableau de Bord des Salaires (QSE-qp)

Bienvenue sur votre tableau de bord ! Ce document explique le fonctionnement de cet outil interactif et la marche à suivre pour le mettre à jour lors de vos prochaines paies.

**Confidentialité garantie :** Ce programme fonctionne entièrement localement sur votre ordinateur. Absolument aucune donnée issue de vos fiches de paie ne quitte votre ordinateur ni n'est envoyée sur internet.

## 🔄 Comment mettre à jour ce tableau de bord (le mois prochain)

Pour ajouter une nouvelle fiche de paie à ce tableau de bord, suivez ces étapes :

1. Connectez-vous à votre espace [ENSAP](https://ensap.gouv.fr).
2. Téléchargez vos nouvelles fiches de paie (ne modifiez pas leur nom).
3. Laissez les fichiers PDF dans votre dossier **Téléchargements**.
4. Ouvrez le dossier principal du programme et double-cliquez sur **`Lancer_QSE-qp.bat`**.

Le programme va aspirer automatiquement vos nouvelles fiches, recalculer les montants et l'inflation, puis rafraîchir cette page.

**Cas particulier :** Si vous rangez vos fiches ailleurs que dans les Téléchargements, sélectionnez-les avec la souris et glissez-les directement sur le fichier `vGO\QSE-qp.exe`.

## ⚙️ Comment ça marche ?

Le programme `QSE-qp` réalise les opérations suivantes :
- **Analyse des PDF** : Extraction sécurisée et locale des données de vos fiches de paie.
- **Calcul de l'inflation** : Récupération des indices officiels de l'INSEE pour vous fournir une évolution de votre pouvoir d'achat (en euros constants).
- **Génération Web** : Création de cette page interactive (`index.html`) sans nécessiter d'installation complexe ou de serveur.

### 🧮 Logiques de calculs et projections

Afin de garantir des projections fiables, l'outil intègre un moteur de calcul de paie complet basé sur les taux légaux 2026.

**1. Calcul de la paie actuelle QSE (Contractuel) :**
- **Brut Global** : Traitement Indiciaire Brut (TIB) + Primes.
- **Cotisations appliquées** :
  - **CSG/CRDS** : 9,70% (dont 6,80% déductible, 2,40% non déductible et 0,50% de CRDS) appliqués sur 98,25% du Brut Global (abattement pour frais professionnels).
  - **Sécurité Sociale (URSSAF)** : 6,90% sur la part sous le PMSS (Plafond Mensuel de la Sécurité Sociale, ex: 4005€) + 0,40% déplafonné.
  - **Retraite Complémentaire (IRCANTEC)** : 2,84% sur la Tranche A (sous PMSS) et 7,06% sur la Tranche B (au-delà).

**2. Simulation de la paie projetée TE (Titulaire Fonction Publique) :**
Pour simuler le salaire net équivalent d'un agent QSE qui deviendrait TE, l'outil reconstruit la fiche de paie selon le statut de fonctionnaire de l'État :
- **Brut Global** : Traitement Indiciaire Brut + Primes + NBI (Nouvelle Bonification Indiciaire) éventuelle.
- **Cotisations spécifiques appliquées** :
  - **CSG/CRDS** : Identique au QSE (9,70% sur 98,25% du Brut).
  - **Pension Civile** : 11,10% calculés strictement sur le TIB (et la NBI). Les primes ne sont pas soumises à la Pension Civile.
  - **RAFP (Retraite Additionnelle de la Fonction Publique)** : 5,00% appliqués uniquement sur les primes, avec une **assiette plafonnée à 20% du TIB**. C'est cette différence de traitement des primes qui explique principalement l'écart de net à payer entre QSE et TE à brut équivalent.

**3. Lissage des indicateurs clés (kpi) :**
Afin d'éviter que l'indicateur clé d'évolution du salaire net ne soit faussé par des versements exceptionnels (comme une prime de fin d'année versée le dernier mois affiché), un mécanisme de lissage est appliqué :
- **Évolution du salaire net :** la comparaison n'est pas réalisée de manière "point à point" (premier mois vs dernier mois). Le programme compare la **moyenne des 12 derniers mois** à la **moyenne des 12 premiers mois** de la période sélectionnée. Cela donne une véritable tendance d'évolution du pouvoir d'achat, décorrélée des anomalies ponctuelles.

## 🛠️ Dépannage

Si une mise à jour échoue ou si des données semblent manquer :

- **Le programme ne trouve pas vos fiches ?** Vérifiez que vous n'avez pas modifié leur nom. Si vos téléchargements vont dans un autre dossier, ouvrez le fichier `vGO\config.txt` et indiquez-y le bon chemin.
- **Vérifiez la connexion internet** : La récupération des données de l'INSEE nécessite internet. Sans connexion, l'inflation ne se mettra pas à jour (mais les salaires bruts/nets seront bien traités).
- **Consultez les logs** : Dans le dossier `vGO`, le fichier `qse-qp_debug.log` liste les actions du programme et les éventuelles erreurs rencontrées.

---

**Programme créé par :** Aguirre MAURIN  
**Contact :** aguirre.maurin@murena.io

---

## 📜 Licence & Droits d'Auteur

Ce programme est un logiciel libre ; vous pouvez le redistribuer et/ou le modifier au titre des clauses de la Licence Publique Générale GNU (GNU General Public License) telle que publiée par la Free Software Foundation ; soit la version 3 de la Licence, soit (à votre convenance) toute version ultérieure.

**Obligation du paragraphe 7b :**  
Conformément au paragraphe 7b de la licence GNU GPL v3, toute copie, redistribution ou modification de ce logiciel doit obligatoirement préserver la mention légale et l'attribution d'auteur suivante dans les fichiers sources et dans l'interface utilisateur :
> **QSE-qp — Auteur : Aguirre MAURIN — licence GNU gpl v3**

Consultez le fichier [LICENSE](file:///c:/Users/aguirre.maurin/Documents/repertoire_personnel/salaire_qse/LICENSE) pour plus de détails.

