# Journal des décisions — coach-app

| # | Date | Décision | Origine |
|---|---|---|---|
| D-01 | 10/12/2026 | Reprise de coach-app pour l'adapter au nouveau contexte, menée par la skill `spec` (cadrage, note validée, plan, phases avec `/code-review`) | Demande de Jonathan |
| D-02 | 10/12/2026 | Le nouveau contexte recouvre : glycémie par capteur continu, nouveau lieu et matériel, Apple Watch et Apple Santé, application des études E6 et E8 | Cadrage, lot 1 |
| D-03 | 10/12/2026 | Entraînement en salle commerciale, objectif hypertrophie | Cadrage, lot 1 |
| D-04 | 10/12/2026 | Usage strictement personnel, un seul utilisateur | Cadrage, lot 1 |
| D-05 | 10/12/2026 | Glycémie = contexte + rappels neutres fondés sur les seuils de l'utilisateur ; la séance n'est jamais modifiée par la glycémie | Cadrage, lot 2 |
| D-06 | 10/12/2026 | Glycémie importée d'Apple Santé par Health Auto Export (retard d'environ 3 h accepté) | Cadrage, lot 2 |
| D-07 | 10/12/2026 | Montre : Apple Watch | Cadrage, lot 2 |
| D-08 | 10/12/2026 | Séries saisies dans la PWA sur iPhone, source de vérité | Cadrage, lot 2 |
| D-09 | 10/12/2026 | Rappels : check-list neutre avant séance + bilan a posteriori (séance et nuit suivante) | Cadrage, lot 3 |
| D-10 | 10/12/2026 | Nutrition : journal léger, protéines par repas et glucides | Cadrage, lot 3 |
| D-11 | 10/12/2026 | Hébergement sur le cluster k3s, exposé en public avec TLS et jeton (recommandation VPN de l'étude E6 écartée ; risque R1 de la spec) | Cadrage, lot 3 |
| D-12 | 10/12/2026 | Ordre : séances E6 d'abord, glycémie ensuite | Cadrage, lot 3 |
| D-13 | 10/12/2026 | Note de cadrage `docs/specs/001-nouveau-contexte/spec.md` validée telle quelle | Jonathan |
| D-14 | 10/12/2026 | Ancien historique de prod : dump daté archivé hors du cluster, puis base neuve | Clarification |
| D-15 | 10/12/2026 | Chaque phase est validée sur staging.coach.jjoly.eu avant la prod | Clarification |
| D-16 | 10/12/2026 | Modules non repris (snacks, gamification, Oura, périodisation Issurin automatique, comptes coach) désactivés, code gardé ; test de temps de réaction supprimé | Clarification |
| D-17 | 10/12/2026 | Alerte de volume par défaut à 30 séries, réglable, présentée comme garde-fou (aucune étude ne fixe ce plafond) | Vérification web |
| D-18 | 10/12/2026 | Strava : PKCE non documenté, échange OAuth maintenu côté serveur | Vérification web |
| D-19 | 10/12/2026 | e1RM : Mayhew par défaut, Epley en repli, Lombardi retirée | Vérification web (LeSuer 1997) |
| D-20 | 10/12/2026 | Health Auto Export Premium nécessaire pour l'export REST : achat à décider par Jonathan avant la phase 2 | Vérification web |
| D-21 | 10/12/2026 | Plan validé, phase 0 lancée | Jonathan |
| D-22 | 10/12/2026 | L'archive de migration du 27/11/2026 (volumes coach de l'ancienne prod) tient lieu de dump archivé (D-14) : la base coach sur S2 part vide | Constat, migration S2 |
| D-23 | 10/12/2026 | La release de coach-app signe ses commits de déploiement dans jjoly-infra (secret `INFRA_SIGNING_KEY`), comme le site : Flux refuse tout commit non signé | Incident du réveil de staging |
| D-24 | 10/12/2026 | Compte admin de staging créé par `COACH_ADMIN_EMAIL` et `COACH_ADMIN_PASSWORD` dans le secret SOPS de staging ; l'ancien mot de passe était perdu et la base est neuve | Jonathan |
| D-25 | 10/12/2026 | Phase 0 validée, lancement de la phase 1 | Jonathan : « Validé, lancer P1 » |
| D-26 | 10/12/2026 | Clé SSH dédiée `ci-bot-coach` pour signer les déploiements (privée dans `INFRA_SIGNING_KEY`, publique dans `cles-git-confiance` côté Flux) ; job e2e épinglé sur Ubuntu 24.04 | Le secret contenait une clé inutilisable ; Playwright sans Chromium sur 26.04 |
| D-27 | 10/12/2026 | Phase 1 validée après essai sur staging | Jonathan : « Phase 1 validée » |
| D-28 | 10/12/2026 | Lancement de la phase 2 (glucose en contexte) ; le code avance sur données synthétiques (CA8) en attendant l'achat de Health Auto Export (T17, D-20) | Jonathan : « lance P2 » |
| D-29 | 10/12/2026 | Le glucose est ajouté à la politique de confidentialité sans changer de version : pas de nouveau consentement demandé | Jonathan : « Oui, sans nouvelle version » |
| D-30 | 10/12/2026 | Health Auto Export Premium acheté (29,99 € une fois) ; envoi vers coach par l'automatisation REST de l'app iPhone. La synchronisation vers Mac (dossier iCloud Drive) n'est pas utilisée : elle recopierait les données de santé hors de l'instance | Jonathan : « j'ai pris premium » |
| D-31 | 10/12/2026 | Carte « Wearables & santé » réduite à Health Auto Export : génération, copie et révocation de l'URL, dernière réception (date, mesures de glucose sur 24 h et au total), rappel des réglages HAE. Oura et le mode d'emploi du webhook générique disparaissent de l'interface ; le code serveur reste. Saisie manuelle « Physio » et import CSV conservés en secours | Jonathan : « faudra modifier l'interface des connecteurs pour ne laisser plus que ce mode de connexion » ; choix : retrait de l'interface seulement, saisie et CSV gardés |
| D-32 | 10/12/2026 | La courbe de glycémie d'une séance montre aussi l'heure qui la précède (bande grise), pour voir la tendance au départ ; le bilan chiffré reste calculé sur la séance, les 24 h suivantes et la nuit | Jonathan : « ok pour l'amélioration » |
| D-33 | 10/12/2026 | Health Auto Export : plage de dates glissante d'au moins 2 jours au lieu de « Depuis la dernière synchronisation ». Le capteur écrit dans Santé avec environ 3 h de retard, et le mode « depuis la dernière synchro » ignore les mesures datées d'avant le dernier envoi (constaté : dernière mesure reçue 08:06 pour un envoi à 11:06). Coach dédoublonne, renvoyer plusieurs jours est sans effet. Rappel corrigé dans la carte | Diagnostic du 10/12/2026 |
| D-34 | 10/12/2026 | La phase 3 démarre alors que la phase 2 attend son jalon réel (une vraie séance relue au moins 3 h après) ; T22 reste ouverte. Les ajouts de la phase 2 faits après sa première revue ont été relus (5 constats, 4 corrigés, 1 laissé : code mort gardé au titre de D-16) | Jonathan : « en attendant on passe à la suite ? » |
| D-35 | 10/12/2026 | Poids : Apple Santé (via Health Auto Export) fait foi ; le poids envoyé par le frigo ne sert que les jours sans pesée Apple Santé. Ciqual 2025 : Jonathan télécharge le xlsx (Recherche Data Gouv bloque les robots), un script le convertit en un fichier compact versionné avec la mention de la source (Etalab 2.0) | Jonathan, réponses du 10/12/2026 |
| D-36 | 10/12/2026 | Aliments : Ciqual 2025 embarquée dans le binaire en lecture seule (3 484 aliments, recherche en mémoire, accents ignorés) au lieu d'une table `foods` ; Open Food Facts interrogé par code-barres seulement (aucune recherche par nom envoyée à un tiers), réponse mise en cache dans la table `foods_off` et retrouvable ensuite par nom. Journal des repas dans `body.meals` (protéines, glucides, méthode pesé ou estimé) ; les apports du frigo restent affichés à part et ne sont jamais additionnés. Politique de confidentialité complétée sans nouvelle version (même voie que D-29) : seul le code-barres part vers Open Food Facts. Option écartée : Ciqual en table, migration et import sans gain pour un fichier figé | Hypothèses annoncées, à confirmer à la validation de la phase 3 |
| D-37 | 10/12/2026 | Phase 3 validée après essai sur staging (recherche Ciqual, code-barres Open Food Facts, repas sur la courbe). Les hypothèses de D-36 sont confirmées par cette validation | Jonathan : « Phase 3 validée » |
| D-38 | 10/12/2026 | Lancement de la phase 4 (passage en prod) alors que le jalon réel de la phase 2 reste ouvert : la première vraie séance en prod servira aussi de jalon pour T22. Clé `COACH_TOKEN_KEY` de prod régénérée (distincte de staging) et mise au séquestre avant toute donnée réelle ; compte admin de prod amorcé comme en staging (D-24) ; tag `v0.3.0` poussé seul avant la levée de la veille, pour que la prod ne redémarre jamais sur v0.2.5 | Jonathan : « Lancer P4 » |
| D-39 | 10/12/2026 | Health Auto Export : plage glissante de 2 jours et « Fréquence cardiaque » brute décochée. Avec 7 jours, l'envoi manuel dépassait le plafond de 8 Mio du webhook (HTTP 413, constaté le 10/12/2026 à 15:22) ; le plafond n'est pas relevé, le pod étant limité à 128 Mio de mémoire. Rappel de la carte précisé, runbook corrigé | Diagnostic du 10/12/2026 |
