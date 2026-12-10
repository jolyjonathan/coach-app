# 001 — Plan de réalisation

| | |
|---|---|
| Statut | Validé le 10/12/2026 |
| Spec | `spec.md` (validée le 10/12/2026) |
| Décisions | `docs/DECISIONS.md` (D-14 à D-20 pour la clarification) |

## Résultats de la clarification (vérifiés le 10/12/2026)

| Point | Résultat | Source |
|---|---|---|
| H1 — Health Auto Export | Exporte les mesures une par une si l'option « Summarize Data » est désactivée. Le JSON v2 contient `blood_glucose` avec `units` (mg/dL dans l'exemple de la doc) et des points `{date, qty, source}`. Pas de fréquence minimale documentée, iPhone déverrouillé obligatoire, appli ouverte selon la doc. L'export REST relève de Premium (certitude moyenne-haute) : 7,99 €/an ou 29,99 € à vie (App Store France) | help.healthyapps.dev (pages REST API, Automations, Export format) ; App Store FR id1115567069 |
| Retard G7 → Apple Santé | 3 h confirmées par Dexcom | dexcom.com, FAQ Apple Health |
| PKCE chez Strava | Non documenté : l'échange du code reste côté serveur avec le secret client (c'est déjà le cas) | developers.strava.com/docs/authentication |
| Formules d'e1RM | Epley : w·(1 + r/30) ; Mayhew 1992 : 100·w / (52,2 + 41,9·e^(−0,055·r)) ; Lombardi : w·r^0,10, non étayée (Reynolds 2006). LeSuer 1997 : Mayhew correcte au développé couché, toutes sous-estiment au soulevé de terre | LeSuer et al., JSCR 11(4), 1997 ; Eston & Evans 2009 |
| Seuil de 25 à 30 séries | Aucune étude ne fixe ce plafond. Pelland 2026 : rendements décroissants sans plateau pour l'hypertrophie ; Baz-Valle 2022 : 12 à 20 séries optimales ; préprint Remmert 2025 : aucune supériorité au-delà d'environ 31 séries fractionnaires | Sports Med 56(2), 2026 ; J Hum Kinet 81, 2022 ; SportRxiv 537 |
| Ciqual 2025 | Licence Etalab 2.0, fichiers XML et xlsx, pas de CSV | Recherche Data Gouv, doi:10.57745/RDMHWY |
| Open Food Facts | Base sous ODbL ; export complet d'environ 9 Go décompressé | world.openfoodfacts.org/data |

Arbitrages de Jonathan du 10/12/2026 : ancien historique archivé et base neuve ; modules non repris désactivés mais code gardé ; validation sur staging puis prod.

## Choix techniques

| Sujet | Choix | Option écartée et raison |
|---|---|---|
| Pile | Garder Go (net/http) + PWA sans framework + MariaDB, tels qu'en prod avant la veille | Réécriture en React : 16 000 lignes de JS et 7 500 de Go qui fonctionnent, aucun gain pour un seul utilisateur |
| Données de séance | Rester dans le blob par utilisateur (`workouts`), enrichi : chaque série porte `rir`, et les exercices portent leurs muscles avec coefficient | Tables normalisées `sets` : la forme vit côté client, le coût est surtout dans le front ; la base neuve ne demande de toute façon aucune migration |
| Glucose | Table dédiée `glucose_samples (user_id, ts, value_enc, source)`, clé primaire `(user_id, ts)` pour un import idempotent ; valeur stockée en mg/dL, conversion depuis mmol/L (× 18,016) | Dans le blob : 288 points par jour, soit plus de 100 000 par an, ce qui alourdirait chaque sauvegarde |
| Chiffrement au repos | AES-GCM applicatif (fonctions déjà présentes dans `helpers.go`) sur le blob `workouts` et sur `value_enc` ; horodatages en clair pour les requêtes par période ; clé dans un Secret k3s et dans le séquestre hors domicile | Chiffrement InnoDB de MariaDB : gestion de clés en plus, ne protège pas un dump |
| Calculs glucose | Côté Go : `GET /api/glucose?from&to` et `GET /api/glucose/summary` (temps sous et au-dessus des seuils, trous de plus de 30 min), testés en Go | En JS : moins testable, plus de données envoyées au navigateur |
| Ingestion | Extension du webhook existant (`handlePhysioWebhook`, jeton rotatif) pour `blood_glucose` ; payloads jusqu'à quelques Mo (plafond `maxBody` relevé sur cette seule route) | Nouvel endpoint : doublon du mécanisme de jeton qui existe déjà |
| Seuils de volume | Plage par défaut 10 à 20 séries ; alerte par défaut à 30, réglable, présentée comme un garde-fou de conception et non comme une limite scientifique | Seuil à 25 présenté comme établi : aucune source ne le fixe |
| e1RM | Mayhew par défaut (le mieux validé au développé couché), Epley en repli, Lombardi retirée ; séries de plus de 10 répétitions effectives exclues ; Kalman avec variance de mesure selon répétitions et RIR | Moyenne des trois formules : Lombardi n'est pas étayée |
| Modules non repris | Drapeaux de configuration côté serveur (routes coupées) et côté interface (onglets masqués) : snacks, gamification, Oura, périodisation Issurin automatique, comptes coach et inscription publique. Test de temps de réaction supprimé | Suppression du code : refusée par Jonathan (D-16) |
| Nutrition | Ciqual 2025 importée depuis le xlsx dans une table `foods` (script de conversion versionné) ; Open Food Facts interrogé à la demande, chaque produit trouvé mis en cache dans `foods` ; aucun export de la base enrichie (ODbL) | Export complet d'OFF : 9 Go pour un usage d'une personne |
| Strava | Cardio seulement ; échange OAuth côté serveur avec le secret, PKCE non disponible | — |

## Données et retour arrière

- Avant tout réveil : dump MariaDB de prod daté (`AAAA_MM_JJ_coach-db-prod.sql.gz`), vérifié (taille, restauration à blanc), rangé hors du cluster. Il est ensuite archivé et la base est vidée (D-14).
- Staging et prod partent d'une base neuve ; schéma créé au démarrage comme aujourd'hui, plus les tables `glucose_samples` et `foods`.
- Retour arrière : image précédente épinglée par digest dans l'overlay, dump restaurable. Ne jamais retirer coach de `apps/kustomization.yaml`.
- Jeux de test : uniquement synthétiques, générés par script ; aucune donnée réelle dans le dépôt.

## Phases

Estimation (règle « code mature ») : à noter avec l'heure de début de chaque phase, puis le temps réel en fin de phase, pour comparaison.

### Phase 0 — Sécurité et réveil sur staging
- Relevé des exécutions de workflows autour du 19/03/2026 ; épinglage de toutes les actions par SHA (dont `trivy-action`) ; govulncheck épinglé ; Go et `x/crypto` à jour ; revue du jeton `INFRA_REPO_TOKEN` (rotation si exécution suspecte).
- Dump et archivage de la base de prod, puis base neuve.
- Drapeaux de désactivation des modules ; suppression du test de temps de réaction ; inscription publique fermée, compte unique.
- Réveil sur staging (replica à 1), TLS, TOTP.
- **Jalon** : staging en ligne, vide, sécurisé. **Critères** : CA1, CA2, CA7 (partie temps de réaction). **Estimation** : une demi-journée de session.
- **Validation** : `/code-review`, puis arrêt pour validation de Jonathan.

### Phase 1 — Séances selon E6
- Série comme unité, muscles et coefficients (table construite à la main pour les exercices du catalogue), volume par muscle et par semaine, alerte réglable.
- Double progression, repos de 90 s, RIR cible, substitution sur douleur conservée.
- e1RM (Mayhew, Epley) borné ; Kalman corrigé avec IC ; plateau.
- Banister ramené à un graphique sRPE 7 j / 28 j sans décision ; périodisation automatique désactivée ; deload mixte.
- Message de prudence après une nuit courte ou une FC de repos haute (données quotidiennes déjà importées).
- **Jalon** : une séance complète saisie sur iPhone en staging. **Critères** : CA3 à CA7, CA15. **Estimation** : deux journées de session.
- **Validation** : `/code-review`, essai réel à la salle sur staging, puis arrêt pour validation.

### Phase 2 — Glucose en contexte
- Prérequis côté Jonathan : Health Auto Export Premium (décision d'achat à prendre, D-20) et automatisation REST vers staging, « Summarize Data » désactivé.
- Table `glucose_samples`, analyse de `blood_glucose`, conversion d'unités, import idempotent, chiffrement.
- API de période et de bilan ; courbe sur la séance, les 24 h suivantes et la nuit ; trous signalés.
- Check-list avant séance rédigée par l'utilisateur ; réglage des seuils (vides par défaut) ; bilan a posteriori avec la mention « ceci n'est pas un avis médical ».
- Export RGPD complet (glucose inclus) et suppression totale ; vérification qu'aucune requête sortante ne contient de données de santé.
- **Jalon** : une séance réelle lue avec sa courbe de glucose sur staging. **Critères** : CA8 à CA12. **Estimation** : deux journées de session.
- **Validation** : `/code-review` et revue de sécurité de l'ingestion publique (risque R1), puis arrêt pour validation.

### Phase 3 — Nutrition et corps
- Import Ciqual, recherche d'aliment, cache Open Food Facts ; journal par repas (protéines, glucides, méthode de saisie).
- Glucides proches d'une séance sur la courbe.
- Tendance du poids (lissage exponentiel et moyenne sur 7 jours) depuis Apple Santé ; tour de taille saisi à la main.
- **Jalon** : une journée de repas saisie et lue. **Critères** : CA13, CA14, CA16. **Estimation** : une journée et demie de session.
- **Validation** : `/code-review`, puis arrêt pour validation.

### Phase 4 — Passage en prod
- Mêmes manifestes en overlay prod, base neuve, clé de chiffrement prod distincte placée dans le séquestre, sauvegarde CronJob vérifiée par une restauration à blanc ; Health Auto Export pointé vers la prod.
- **Jalon** : coach.jjoly.eu en service, staging remis à 0 instance. **Critères** : tous les CA rejoués en prod sur données réelles (lecture seule pour CA12). **Validation** : Jonathan.

Les Could (E19 à E22) restent hors de ces phases et feront l'objet d'une évolution suivante.

## Vérification

| Critères | Preuve |
|---|---|
| CA1 | Relevé des exécutions consigné ; `grep uses:` sans tag ; sortie govulncheck |
| CA2, CA7 | Tests Go de routes (TOTP, jeton, drapeaux) ; contrôle manuel sur staging ; `kustomization.yaml` relu |
| CA3 à CA6, CA15 | Tests JS unitaires (`public/tests`) sur volume, progression, e1RM, Kalman ; test e2e Playwright d'une séance |
| CA8 à CA11 | Tests Go sur des payloads HAE synthétiques (mg/dL, mmol/L, doublons, trous) ; test e2e de la courbe et du bilan |
| CA12 | Test Go : base lue sans clé = illisible ; export et suppression ; capture réseau sur staging |
| CA13, CA14, CA16 | Tests Go de l'import Ciqual ; tests JS du lissage ; e2e d'un repas |

## Ce que Jonathan devra faire lui-même

- Décider de l'achat de Health Auto Export Premium et le faire sur son iPhone (phase 2).
- Lancer les commandes qui sortent du bac à sable de la session (`gh` vers l'API GitHub, `kubectl` sur le cluster, push vers `jjoly-infra`) : elles seront données complètes, une par bloc.
- Placer les nouvelles clés dans le séquestre.
