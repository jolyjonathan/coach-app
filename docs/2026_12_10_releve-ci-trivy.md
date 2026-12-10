# Relevé CI — compromission de trivy-action (19/03/2026)

Date du relevé : 10/12/2026. Avis de référence : GHSA-69fq-xp46-6x23 (CVE-2026-33634).

| Contrôle | Résultat |
|---|---|
| Exécutions de workflows du 01/03 au 31/03/2026 (`gh run list`, lancé par Jonathan) | 0 |
| Premier commit du dépôt | 07/05/2026, postérieur à la compromission |
| Introduction de `trivy-action` dans les workflows | 15/07/2026 (commit 3755e91) |
| Dépôt `tpcp-docs` dans le compte GitHub (signe d'exfiltration) | Aucun |
| Version utilisée | v0.36.0, commit `ed142fd0673e97e23eac54620cfb913e5ce36c25` du 22/04/2026, postérieure à la compromission ; épinglée par SHA (94837c7) |
| govulncheck v1.10.0 après passage à `x/crypto` v0.59.0 | Aucune vulnérabilité |

Conclusion : aucune exécution de coach-app n'a pu tourner avec un tag piégé ; la rotation de `INFRA_REPO_TOKEN` n'est pas imposée par cet incident pour ce dépôt. Le même relevé reste à faire sur fridge-app et jjoly-infra, hors du périmètre de ce sujet.
