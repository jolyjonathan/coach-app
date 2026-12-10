# 001 — Reprise de coach-app dans le nouveau contexte

| | |
|---|---|
| Statut | Validée le 10/12/2026 (note de cadrage, sans retouche) |
| Origine | Jonathan, 10/12/2026 : « adapter coach-app à mon nouveau contexte » ; cadrage en trois lots de questions le même jour |
| Documents liés | `docs/DECISIONS.md` (D-01 à D-20), `docs/TACHES.md` |

## Objectif

Reprendre coach-app, en veille depuis le 16/10/2026, pour un usage strictement personnel : de l'hypertrophie en salle commerciale à Paris. Les règles d'entraînement sont corrigées selon les études E6 et E8 du 09/12/2026. S'y ajoutent les données de l'Apple Watch et d'Apple Santé, dont la glycémie issue d'un capteur continu, présentée comme contexte et jamais comme avis médical.

## Ce que recouvre le « nouveau contexte » (établi, réponses du 10/12/2026)

| Élément | Réponse de Jonathan |
|---|---|
| Contexte | Glycémie par capteur continu, nouveau lieu et matériel, Apple Watch et Apple Santé, application des études E6 et E8 |
| Lieu | Salle commerciale (matériel complet) |
| Objectif | Hypertrophie |
| Utilisateurs | Jonathan seul |
| Rôle de la glycémie | Contexte affiché et rappels neutres fondés sur ses propres seuils, sans jamais modifier la séance |
| Source de la glycémie | Apple Santé, via Health Auto Export (environ 3 h de retard) |
| Rappels | Check-list avant séance + bilan a posteriori (séance et nuit suivante) |
| Montre | Apple Watch |
| Saisie des séries | PWA sur iPhone, source de vérité |
| Nutrition | Journal léger : protéines par repas et glucides |
| Hébergement | Cluster k3s existant, exposé en public avec TLS et jeton |
| Priorité | Séances E6 d'abord, glycémie ensuite |

## Parcours

1. **Avant la séance.** Jonathan ouvre la PWA et voit la séance du jour : exercices, charges cibles, plages de répétitions, RIR visé. Il coche une check-list neutre qu'il a rédigée lui-même (par exemple « glycémie vérifiée », « sucre sur moi »). Après une nuit courte ou une FC de repos haute, un message de prudence s'affiche, mais la séance est maintenue.
2. **Pendant la séance.** Il saisit chaque série (charge, répétitions, RIR). Le repos est minuté, 90 s par défaut. Une douleur déclarée propose un exercice de remplacement.
3. **Après la séance.** Le bilan donne le volume par muscle et la progression. Quand les données de glucose arrivent (environ 3 h plus tard), la courbe se superpose à la séance. Le lendemain, la nuit suivante est lue face aux seuils qu'il a saisis.
4. **Chaque semaine.** Il voit les séries dures par muscle, l'e1RM estimé avec son intervalle de confiance, les plateaux, une éventuelle suggestion de deload, la tendance du poids, les protéines par repas et les glucides autour des séances.
5. **Réglages.** Il saisit ses seuils glycémiques (fixés avec son diabétologue, jamais pré-remplis par l'appli), ses cibles de protéines et sa check-list.

## Exigences

| # | Exigence | MoSCoW |
|---|---|---|
| E1 | Sécuriser la chaîne avant tout réveil : vérifier les exécutions des workflows autour du 19/03/2026 (tags `trivy-action` déplacés), épingler les actions par SHA, épingler govulncheck, mettre Go et `x/crypto` à jour | Must |
| E2 | Réveiller coach-app sur le cluster k3s, exposé en public avec TLS, TOTP obligatoire et jeton dédié à l'ingestion ; ne jamais retirer coach de `apps/kustomization.yaml` ; vérifier et sauvegarder les données existantes avant toute migration | Must |
| E3 | Faire de la série l'unité : exercice, charge, répétitions, RIR, muscles sollicités avec coefficient (direct 1, indirect 0,5) | Must |
| E4 | Compter les séries dures par muscle et par semaine ; plage par défaut 10 à 20, alerte au-delà d'un seuil réglable, 30 par défaut, présenté comme garde-fou de conception (D-17) | Must |
| E5 | Proposer les charges par double progression (+2,5 % au haut de la plage), RIR 1 à 2 sur les polyarticulaires lourds, repos de 90 s par défaut | Must |
| E6 | Estimer l'e1RM avec des formules bornées (Mayhew par défaut, Epley en repli, Lombardi retirée ; ≤ 10 répétitions effectives) et un filtre de Kalman corrigé, intervalle de confiance affiché ; détecter un plateau | Must |
| E7 | Ramener Banister à un graphique descriptif sRPE 7 j / 28 j sans aucune décision ; supprimer le test de temps de réaction | Must |
| E8 | Ingérer par Health Auto Export les échantillons de glucose horodatés, en plus des données quotidiennes déjà prises en charge (sommeil, FC de repos, VFC, poids) | Must |
| E9 | Superposer la glycémie aux séances : pendant la séance, dans les 24 h qui suivent et sur la nuit suivante ; signaler les trous de données | Must |
| E10 | Afficher avant la séance une check-list neutre, rédigée et cochée par l'utilisateur ; aucune valeur glycémique en direct, aucun conseil de traitement | Must |
| E11 | Produire un bilan a posteriori face aux seuils saisis par l'utilisateur (temps sous le seuil bas, au-dessus du seuil haut, pendant la séance et la nuit suivante), formulé comme une information, avec la mention « ceci n'est pas un avis médical » | Must |
| E12 | Protéger les données de santé : chiffrement au repos, un seul utilisateur, aucune transmission à un tiers ni à un modèle de langage, export et suppression complets | Must |
| E13 | Tenir un journal nutritionnel léger : protéines par repas et glucides, base Ciqual et cache local d'Open Food Facts, méthode de saisie notée (pesé, estimé) | Should |
| E14 | Montrer les glucides des repas proches d'une séance sur la courbe de glycémie | Should |
| E15 | Afficher un message de prudence après une nuit courte ou une FC de repos haute, séance maintenue | Should |
| E16 | Suivre la tendance du poids (lissage exponentiel et moyenne sur 7 jours) depuis Apple Santé ; tour de taille saisi à la main | Should |
| E17 | Suggérer un deload de façon mixte : toutes les 4 à 8 semaines ou sur signaux | Should |
| E18 | Garder Strava pour le cardio seulement, échange OAuth côté serveur avec le secret (PKCE non documenté par Strava, D-18) | Should |
| E19 | Journal optionnel de l'alcool et de la caféine, lu à côté de la glycémie de la nuit | Could |
| E20 | Journal des compléments avec drapeau NF EN 17444 | Could |
| E21 | Dépense énergétique recalculée sur 21 à 28 jours, intervalle affiché | Could |
| E22 | Notifications par Declarative Web Push | Could |

## Critères d'acceptation

| # | Critère vérifiable (geste → résultat attendu) | Exigences |
|---|---|---|
| CA1 | Les workflows n'appellent plus d'action par tag ; un relevé des exécutions autour du 19/03/2026 est consigné ; govulncheck passe sans vulnérabilité connue | E1 |
| CA2 | `https://` + domaine de coach répond ; sans TOTP, aucune page de données ; l'ingestion refuse un jeton absent ou faux ; coach figure toujours dans `apps/kustomization.yaml` ; une sauvegarde datée existe avant migration | E2 |
| CA3 | Saisir 3 séries de développé couché → 3 séries enregistrées avec charge, répétitions et RIR ; pectoraux comptés 3, triceps 1,5 | E3, E4 |
| CA4 | Avec 26 séries dures sur un muscle dans la semaine et un seuil réglé à 25 → alerte affichée | E4 |
| CA5 | Atteindre le haut de la plage sur toutes les séries → séance suivante proposée à +2,5 % (arrondi au matériel) | E5 |
| CA6 | Une série de 15 répétitions n'entre pas dans l'e1RM ; l'e1RM s'affiche avec son intervalle de confiance ; une pente nulle sur 3 à 4 semaines signale un plateau | E6 |
| CA7 | Aucune charge ni séance ne dépend du TSB ; le test de temps de réaction n'apparaît plus | E7 |
| CA8 | Un envoi Health Auto Export de test (données synthétiques) crée des échantillons de glucose horodatés, sans doublon au second envoi | E8 |
| CA9 | Ouvrir une séance passée → courbe de glycémie de la séance, des 24 h suivantes et de la nuit ; un trou de plus de 30 min est visible comme tel | E9 |
| CA10 | Avant la séance, la check-list s'affiche et se coche ; elle ne montre aucune valeur glycémique ni aucun conseil de traitement | E10 |
| CA11 | Avec des seuils saisis, le bilan affiche le temps sous et au-dessus des seuils ; sans seuils, aucun bilan et une invitation à les saisir ; la mention « pas un avis médical » est présente | E11 |
| CA12 | Les données de santé sont illisibles dans la base sans la clé ; l'export produit un fichier complet ; la suppression efface tout ; aucune requête sortante ne contient de données de santé (journal réseau vérifié) | E12 |
| CA13 | Saisir un repas de 150 g de poulet → protéines et glucides calculés depuis Ciqual ; un aliment absent est trouvé dans le cache Open Food Facts | E13 |
| CA14 | Un repas saisi 1 h avant une séance apparaît sur la courbe de cette séance | E14 |
| CA15 | Une nuit sous 6 h déclenche le message de prudence ; la séance reste proposée telle quelle | E15 |
| CA16 | Sept pesées importées → tendance lissée et moyenne sur 7 jours affichées | E16 |

## Hors périmètre (Won't, cette version)

- Toute adaptation de la séance par la glycémie, tout conseil de dose d'insuline ou de traitement.
- La lecture en temps réel par l'API non officielle Dexcom Share.
- L'ouverture à d'autres utilisateurs ou à des coachs ; l'onglet « découvrir » de l'idée de 2024.
- Une application native watchOS ; Hevy ; Withings, Garmin et intervals.icu.
- Toute information sur les produits dopants ou illicites.
- L'envoi des données (santé ou Strava) à un modèle de langage.
- Les évolutions de fridge-app ; la synchronisation existante est gardée telle quelle.

## Risques

| # | Risque | Effet | Parade |
|---|---|---|---|
| R1 | Données de santé exposées sur Internet (hébergement public choisi plutôt que le VPN recommandé par E6) | Fuite de données sensibles | TOTP, jeton d'ingestion distinct et révocable, limitation de débit, chiffrement au repos, journal d'audit, revue de sécurité en fin de phase |
| R2 | Glissement vers une finalité médicale | Statut de dispositif médical (ANSM, MDCG 2019-11) | Seuils saisis par l'utilisateur, formulation informative, liste Won't ci-dessus |
| R3 | Glycémie arrivant avec environ 3 h de retard et des trous | Bilan incomplet | Bilan a posteriori seulement, trous signalés |
| R4 | Chaîne CI compromise par les tags `trivy-action` du 19/03/2026 | Jetons volés, image piégée | E1 avant tout déploiement |
| R5 | Données de santé dans le dépôt Git ou les tests | Divulgation, le dépôt étant sur GitHub | Jeux de test synthétiques uniquement, documents rédigés en termes fonctionnels |
| R6 | Données existantes perdues pendant la veille (dump du 16/10 introuvable) | Historique perdu | Vérifier les PVC et sauvegarder avant le réveil |
| R7 | Seuils et formules non vérifiés (25 à 30 séries, Mayhew, Lombardi) | Règles fausses | Vérification sourcée pendant le plan |
| R8 | Code multi-utilisateur existant (rôles admin et coach) | Complexité inutile | Désactiver ce qui ne sert pas, sans refonte |

## Hypothèses (extrapolées, à confirmer)

- H1 — Levée le 10/12/2026 : Health Auto Export exporte les mesures une par une (« Summarize Data » désactivé) ; export REST en Premium, 7,99 €/an ou 29,99 € à vie (voir `plan.md`).
- H2 — La synchronisation avec fridge-app reste en l'état et ne bloque pas le réveil de coach-app.
- H3 — Les seuils glycémiques sont fournis par Jonathan ; l'appli n'en propose aucun par défaut.
- H4 — La pile actuelle (Go, PWA sans framework) est conservée ; le choix est confirmé au plan.
