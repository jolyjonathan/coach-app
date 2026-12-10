# Phase 4 : bascule en production (T27, D-38)

> **Abandonné le 10/12/2026 (D-40)** : le projet est arrêté et archivé. Ce runbook a été suivi jusqu'à l'étape 4.

L'ordre compte. La production ne doit jamais redémarrer sur l'image v0.2.5, et aucune donnée réelle n'y entre avant que la nouvelle clé de chiffrement soit au séquestre. Chaque bloc est une seule commande, à lancer par Jonathan. Les blocs marqués « contrôle » ne modifient rien.

## 0. Préalables

Tunnel vers l'API de S2, à rouvrir après chaque redémarrage du Mac (voir [[infra-perso]]) :

```bash
ssh -fN -L 6445:127.0.0.1:6443 jjoly-s2
```

Contrôle : la CI du dernier commit de `main` est verte. Il faut le SHA complet, car `gh run list --commit` n'accepte pas l'abrégé.

```bash
cd /Users/itsjonjo/Documents/Claude/infra-perso/coach-app && gh run list --commit $(git rev-parse HEAD) --limit 3
```

Contrôle : le nom de domaine de la prod pointe au même endroit que celui de staging.

```bash
dig +short coach.jjoly.eu staging.coach.jjoly.eu
```

Contrôle : l'état actuel du namespace `prod` sur S2. Le résultat attendu ne montre aucun pod et aucun PVC `coach-db` déjà rempli (D-22 : la base part vide). Si un PVC `data-coach-db-0` existe déjà, s'arrêter et le signaler avant d'aller plus loin.

```bash
kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod get pvc,pods,certificate,cronjob
```

## 1. Image de production v0.3.0

Le tag est poussé seul. `git push --follow-tags` lance deux runs qui se marchent dessus (`release.yml`).

```bash
cd /Users/itsjonjo/Documents/Claude/infra-perso/coach-app && git tag -s v0.3.0 -m "v0.3.0: new context (phases 1 to 3)" && git push origin v0.3.0
```

Contrôle : la release du tag est verte.

```bash
cd /Users/itsjonjo/Documents/Claude/infra-perso/coach-app && gh run list --workflow release --limit 2
```

## 2. jjoly-infra à jour

La release vient d'y pousser `newTag: v0.3.0` pour la prod. Le clone local n'est plus à jour depuis le réveil de staging.

```bash
cd ~/dev/jjoly-infra && git pull --rebase && grep -n "newTag" apps/coach/prod/kustomization.yaml
```

Le résultat attendu est `newTag: v0.3.0   # ci-managed: prod`. Avec un autre tag, s'arrêter.

## 3. Secret de production (étape réservée à Jonathan)

D'abord, générer la nouvelle clé de chiffrement, puis la copier dans le séquestre hors domicile avant de continuer :

```bash
openssl rand -hex 32
```

Ensuite, ouvrir le secret de production :

```bash
cd ~/dev/jjoly-infra && sops secrets/coach-secrets.sops.yaml
```

Dans l'éditeur :
- remplacer la valeur de `COACH_TOKEN_KEY` par la clé générée ;
- ajouter `COACH_ADMIN_EMAIL` et `COACH_ADMIN_PASSWORD`, comme en staging (D-24) ;
- vérifier que `STRAVA_REDIRECT_URI` et `STRAVA_WEBHOOK_URL` pointent bien vers `coach.jjoly.eu`.

Rien de tout cela ne passe par le chat ni par Claude.

## 4. Fin de la veille

Cette commande retire de la kustomization de prod le bloc « veille » (les trois correctifs à 0) et le commentaire d'en-tête :

```bash
cd ~/dev/jjoly-infra && python3 -c "import re,pathlib;p=pathlib.Path('apps/coach/prod/kustomization.yaml');s=p.read_text();s=re.sub(r'\A# VEILLE.*\n# Réveil.*\n','',s);s=s[:s.index('patches:')].rstrip()+'\n';p.write_text(s)" && cat apps/coach/prod/kustomization.yaml
```

Le fichier qui s'affiche doit se terminer par le bloc `images:` avec `newTag: v0.3.0`.

```bash
cd ~/dev/jjoly-infra && git add apps/coach/prod/kustomization.yaml secrets/coach-secrets.sops.yaml && git commit -S -m "deploy(coach): wake prod on S2 with a fresh encryption key" && git push origin main
```

Contrôle : il faut attendre la réconciliation de Flux, quelques minutes. `coach-db-0` et `coach-app-…` doivent passer à `Running`, et le certificat à `True`.

```bash
kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod get pods,certificate
```

## 5. Premier accès

1. Ouvrir https://coach.jjoly.eu et se connecter avec le compte admin de l'étape 3.
2. Activer la double authentification et accepter la politique de confidentialité.
3. Faire l'onboarding (profil, matériel).

## 6. Health Auto Export vers la prod

1. Dans coach (prod), aller dans Profil, carte « Wearables & santé », puis générer l'URL du webhook et la copier.
2. Dans Health Auto Export, remplacer l'URL de l'automatisation par celle de la prod. Garder la plage glissante de 2 jours, sans la « Fréquence cardiaque » brute (D-39), avec Glycémie et Poids cochés.
3. Lancer un « Téléchargement manuel ». La carte doit alors afficher une dernière réception.
4. Dans Health Auto Export, l'ancienne automatisation vers staging est supprimée ou désactivée.

## 7. Sauvegarde et restauration à blanc

La fin de la veille réactive le CronJob, qui tourne chaque nuit à 03:00 UTC. Il faut aussi lancer un premier dump tout de suite, après la première réception de glycémie, pour que le contrôle porte sur des données chiffrées réelles.

```bash
kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod create job coach-db-backup-manual --from=cronjob/coach-db-backup && kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod wait --for=condition=complete job/coach-db-backup-manual --timeout=300s && kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod logs job/coach-db-backup-manual
```

Le pod `scripts/restore-test-pod.yaml` vérifie l'empreinte du dump, le restaure dans une base jetable, compare le nombre de lignes table par table avec la base vivante, puis supprime la base jetable. Les mots de passe sont lus dans le secret par le pod lui-même.

```bash
cd /Users/itsjonjo/Documents/Claude/infra-perso/coach-app && kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod apply -f scripts/restore-test-pod.yaml && kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod wait --for=jsonpath='{.status.phase}'=Succeeded pod/coach-restore-test --timeout=300s; kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod logs pod/coach-restore-test
```

Le résultat attendu se termine par `OK : restauration complète`. Ensuite, nettoyer :

```bash
kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod delete pod coach-restore-test && kubectl --kubeconfig ~/.kube/jjoly-s2.yaml -n prod delete job coach-db-backup-manual
```

## 8. Critères rejoués en prod

Une vraie séance de 30 à 45 minutes, saisie série par série avec le RIR. Au moins 3 heures après la fin, il faut relire dans l'Historique :
- la courbe de glycémie, avec l'heure qui précède la séance, et le bilan face aux seuils ;
- un repas saisi près de la séance, visible sur la courbe ;
- le volume par muscle, la progression proposée et la tendance du poids.

Cette séance sert aussi de jalon réel de la phase 2 (T22). L'export et l'effacement (CA12) se contrôlent en lecture seule : on vérifie que l'export contient le glucose, sans effacer le compte de prod.

## 9. Staging à 0 (après validation de la prod)

La base de staging contient de vraies mesures de glycémie, celles des essais du 10/12/2026. Avant de l'éteindre, il faut décider s'il faut d'abord supprimer le compte de staging (Profil, puis effacement du compte).

```bash
cd ~/dev/jjoly-infra && git pull --rebase && sed -i '' 's/        value: 1$/        value: 0/' apps/coach/staging/kustomization.yaml && git diff --stat && git add apps/coach/staging/kustomization.yaml && git commit -S -m "chore(coach): scale staging back to zero" && git push origin main
```

## Risques connus

- Les dumps restent sur le nœud S2 (PVC `local-path`). Une panne du disque emporte la base et ses sauvegardes en même temps. La copie hors site (rclone vers un stockage externe) est notée en TODO dans `backup-cronjob.yaml`. Elle n'est pas dans le plan de la phase 4.
- `VEILLE.md`, à la racine de coach-app, interdit encore tout développement et tout déploiement. Il est à déplacer dans `_to_delete/` au moment de la bascule.
