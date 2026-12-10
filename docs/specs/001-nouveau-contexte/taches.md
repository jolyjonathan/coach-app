# 001 — Tâches

`[P]` : parallélisable (fichiers disjoints). `[J]` : action de Jonathan.

| # | Tâche | Phase | Exigences / CA | Fichiers ou livrable | Dépend de | État |
|---|---|---|---|---|---|---|
| T1 | Relevé des exécutions de workflows du 01/03 au 31/03/2026 et des usages de `INFRA_REPO_TOKEN` `[J]` (commande `gh` fournie) | P0 | E1, CA1 | `docs/2026_12_10_releve-ci-trivy.md` | — | fait : aucune exécution en mars, dépôt créé le 07/05/2026 |
| T2 | Épingler toutes les actions par SHA, govulncheck épinglé | P0 | E1, CA1 | `.github/workflows/*.yml` | — | fait (94837c7) ; trivy-action v0.36.0 du 22/04/2026, postérieure à la compromission |
| T3 `[P]` | Go 1.26.x et `x/crypto` à jour, `go test ./...` vert | P0 | E1, CA1 | `go.mod`, `go.sum`, `Dockerfile` | — | fait : Go 1.27.4, x/crypto v0.59.0, govulncheck sans vulnérabilité |
| T4 | Dump daté de la base de prod, restauration à blanc, archivage hors cluster `[J]` | P0 | E2, CA2 | `_sauvegardes/` (hors dépôt) | — | fait de fait : l'ancienne prod n'a pas été restaurée lors de la migration vers S2 (27/11/2026) ; volumes coach (datadir MariaDB, dumps, data) archivés dans `~/.sauvegardes-infra/migration-2026-11-27/storage-complet.tgz` |
| T5 `[P]` | Drapeaux de modules (serveur + interface), inscription publique fermée, compte unique | P0 | E2, R8 | `main.go`, `auth.go`, `public/app.js`, `public/index.html` | — | fait : inscription déjà fermée par défaut, Oura derrière COACH_ENABLE_OURA, FEATURES côté interface (fb906e8, 546e3d3) |
| T6 `[P]` | Supprimer le test de temps de réaction | P0 | E7, CA7 | `public/app.js`, `public/gamification.js`, `public/science.js` | — | fait : test après chaque série et PVT hebdo coupés (546e3d3, 8ebaff6) ; code mort runReactTest/runTapTest à nettoyer en P1 |
| T7 | Chiffrement AES-GCM du blob `workouts` + test « illisible sans clé » | P0 | E12, CA12 | `sqlstore.go`, `helpers.go`, tests | T3 | fait (49ad18f, 8ebaff6) ; tests à jouer avec MariaDB (CI ou local) |
| T8 | Réveil de staging (replica 1, base neuve, Secret de clé) `[J]` pour le push d'infra | P0 | E2, CA2 | `jjoly-infra/apps/coach/staging/` | T2, T4, T7 | fait le 10/12/2026 : staging en ligne sur S2 (`healthz` 200, image `sha-40d0702`), base neuve, compte admin créé par bootstrap SOPS ; Flux débloqué (commits non signés), release signée (40d0702) |
| T9 | Revue `/code-review` de la phase 0, validation | P0 | — | — | T1 à T8 | fait : revue (7 constats, 6 corrigés, 1 reporté en P1), recette staging (CA12 `ENC:v1:`), validée par Jonathan le 10/12/2026 (« Validé, lancer P1 ») |
| T10 | Modèle de série : `rir`, muscles et coefficients du catalogue | P1 | E3, CA3 | `public/exercises-data.js`, `public/core.js` | T9 | fait : `rir` et horodatage par série, table muscles (direct 1, indirect 0,5) dans `public/hypertrophy.js`, 61 exercices |
| T11 | Volume par muscle et par semaine, alerte réglable (30) | P1 | E4, CA3, CA4 | `public/programming.js`, tests | T10 | fait : séries dures par muscle sur 7 j glissants, alerte réglable (défaut 30) |
| T12 | Double progression, repos 90 s, RIR cible | P1 | E5, CA5 | `public/programming.js`, `public/app.js` | T10 | fait : double progression (+2,5 % arrondi au matériel), repos 90 s, chips RIR |
| T13 `[P]` | e1RM Mayhew/Epley bornés, Kalman corrigé, IC, plateau | P1 | E6, CA6 | `public/bayesian.js`, tests | T10 | fait : Mayhew sur reps + RIR, exclu au-delà de 10 reps effectives ; Kalman une observation par jour, sans TSB ; plateau sur 21 à 28 j |
| T14 `[P]` | Banister en graphique sRPE 7/28 j, périodisation auto coupée, deload mixte | P1 | E7, E17, CA7 | `public/banister.js`, `public/cycle.js` | T9 | fait : graphique sRPE 7/28 j en lecture seule, carte de périodisation masquée, deload au calendrier ou sur signaux, bouton « J'ai fait mon deload » |
| T15 | Message de prudence nuit courte / FC de repos haute | P1 | E15, CA15 | `public/app.js` | T9 | fait : bandeau de prudence, séance inchangée (test CA15) |
| T16 | e2e Playwright d'une séance, `/code-review`, essai réel sur staging, validation | P1 | CA3 à CA7, CA15 | `e2e/` | T10 à T15 | fait : revue (7 constats, 6 corrigés, 1 reporté : purge Strava), 143 tests JS, déployé sur staging (`sha-41eac89`), essai réel fait, validée par Jonathan le 10/12/2026 |
| T17 | Health Auto Export Premium et automatisation REST vers staging `[J]` | P2 | E8 | iPhone | T16, D-20 | faite (10/12/2026) |
| T18 | Table `glucose_samples`, analyse `blood_glucose`, unités, import idempotent, chiffrement | P2 | E8, E12, CA8 | `physio.go`, `sqlstore.go`, tests | T16 | fait : table `glucose_samples` (clé utilisateur + horodatage, valeur chiffrée par ligne), `blood_glucose` en mg/dL ou mmol/L, envoi idempotent ; tests Go verts en CI (CA8, CA12) |
| T19 | API de période et de bilan (seuils, trous) | P2 | E9, E11, CA9, CA11 | `glucose.go`, tests | T18 | fait : `GET /api/glucose` (8 jours au plus, consentement exigé), trous de plus de 30 min, bilan pondéré si seuils |
| T20 | Courbe séance + 24 h + nuit, check-list, réglage des seuils, bilan | P2 | E9, E10, E11, CA9 à CA11 | `public/app.js`, nouveau `public/glucose.js` | T19 | fait : `public/glucose.js`, courbe sur une séance passée (Historique), check-list avant séance, seuils vides par défaut, bilan avec la mention « pas un avis médical » |
| T21 | Export RGPD complet, suppression totale, contrôle des requêtes sortantes | P2 | E12, CA12 | `data.go`, tests | T18 | fait : glucose dans l'export, effacé avec le compte (erreur remontée) ; seul envoi sortant porteur de données = frigo, sans glucose (test) |
| T22b | Carte connecteurs réduite à Health Auto Export, dernière réception visible (D-31) | P2 | glucose | serveur physio et glucose, interface | T17 | faite (10/12/2026) |
| T22 | `/code-review` + revue de sécurité de l'ingestion, validation | P2 | CA8 à CA12 | — | T17 à T21 | en cours : revue faite (6 constats, 5 corrigés, 1 à arbitrer : politique de confidentialité) ; reste T17 et le jalon sur staging |
| T23 | Script d'import Ciqual (xlsx), table `foods`, cache Open Food Facts | P3 | E13, CA13 | `scripts/`, `foods.go`, tests | T22 | fait (10/12/2026) : Ciqual 2025 embarquée en lecture seule, Open Food Facts par code-barres avec cache `foods_off` (D-36) ; tests Go exécutés en CI |
| T24 | Journal par repas, glucides sur la courbe | P3 | E13, E14, CA13, CA14 | `public/` | T23 | fait (10/12/2026) : carte Repas (Coach), totaux par repas et par jour à part du frigo, traits de repas avec glucides sur la courbe, repas à la limite de la fenêtre testé ; à vérifier sur staging |
| T25 `[P]` | Tendance du poids, tour de taille | P3 | E16, CA16 | `public/` | T22 | fait (10/12/2026) : poids Apple Santé fusionné (D-35), lissage exponentiel et moyenne sur 7 jours ; tour de taille déjà saisissable ; à vérifier sur données réelles |
| T26 | `/code-review`, validation | P3 | CA13, CA14, CA16 | — | T23 à T25 | fait : revue (5 constats, 4 corrigés, 1 laissé), validée le 10/12/2026 (D-37) |
| T27 | Passage en prod, clé prod au séquestre `[J]`, restauration à blanc, staging à 0 | P4 | E2, tous les CA | `jjoly-infra/apps/coach/prod/` | T26 | abandonnée le 10/12/2026 (D-40) : prod réveillée puis remise à 0, projet archivé |
| T28 | Strava cardio seulement, échange côté serveur vérifié | P1 | E18 | `strava.go` | T9 | fait : WeightTraining et Crossfit exclus (test Go, exécuté en CI faute de MariaDB locale) ; musculation déjà importée non purgée |

## Vérification de cohérence (10/12/2026)

| Contrôle | Résultat |
|---|---|
| Chaque Must a une tâche et un CA | Oui : E1 (T1-T3, CA1), E2 (T4, T5, T8, CA2), E3-E7 (T10-T14, CA3-CA7), E8-E12 (T7, T18-T21, CA8-CA12) |
| Chaque Should a une tâche | Oui : E13 (T23, T24), E14 (T24), E15 (T15), E16 (T25), E17 (T14), E18 (T28) |
| Tâche orpheline | Aucune |
| Could E19 à E22 | Hors de ces phases, comme prévu par le plan |
| Marqueurs `[À CLARIFIER]` | Aucun |
| Contradictions spec / plan | Aucune après les amendements D-17 à D-19 |
| Constitution (règles globales) | Données de santé auto-hébergées, mono-utilisateur, sans finalité médicale ; aucun secret ni donnée réelle dans le dépôt |

## Suivi du temps (règle « code mature »)

| Phase | Estimation | Début | Fin | Temps réel | Écart |
|---|---|---|---|---|---|
| P0 | ½ journée (≈ 4 h) | 10/12/2026 08:17 | 10/12/2026 09:13 | ≈ 1 h (temps machine) ; hors session, temps de Jonathan non mesuré | ≈ −3 h ; la moitié du temps est passée sur des pannes hors code (Flux, signature, iCloud) |
| P1 | 2 journées de session | 10/12/2026 09:20 | 10/12/2026 09:56 | ≈ 36 min d'horloge système (contexte compacté au milieu, chiffre à prendre avec réserve) | très en dessous de l'estimation ; un tiers du temps sur la clé de signature et le runner e2e |
| P2 | 2 journées de session | 10/12/2026 09:58 | code fini le 10/12/2026 à 10:25 ; jalon en attente de T17 | ≈ 27 min d'horloge pour le code et la revue | très en dessous de l'estimation ; reste le jalon réel |
| P3 | 1,5 journée de session | 10/12/2026 12:27 | 10/12/2026 14:17 | 1 h 50 | démarrée avant le jalon de P2 (D-34) ; codée et relue à 12:47, validée (D-37) |
| P4 | — | 10/12/2026 14:20 | — | — | lancée (D-38), abandonnée le 10/12/2026 : arrêt et archivage du projet (D-40) |
