# A2M-TUN — Baseline de remédiation

Date de l'inspection : 2026-12-22
Branche : `testing`
Client : `clients/android`
Compilation locale : non effectuée

## Périmètre inspecté

- IP Finder et lecture de l'IP cellulaire ;
- services Android `VoiceInteractionService` et rôle Assistant ;
- bascule et observation du mode avion ;
- persistance des réglages AdBlock et DNS ;
- écrans « Configuration VPN », DNS et moteur réseau ;
- génération de configuration dans `BoxService` ;
- validation Libbox ;
- workflows GitHub Actions.

## État Git de référence

- Dépôt principal : commit `8ba86f50`.
- Sous-module Android : commit `2ffb325`.
- Arbre de travail propre au début de l'inspection.
- Aucun artefact n'a été compilé localement.

## Constats confirmés

### IP Finder — P0

1. `A2MNetworkInfo.readCellularIp()` lit les interfaces locales et privilégie les noms
   `rmnet`, `ccmni`, `ccemni` et `wwan`. C'est une lecture réelle, mais elle ne
   distingue pas encore explicitement toutes les situations mobile, Wi-Fi, VPN et
   CGNAT propres aux appareils Android.
2. `A2MNetworkInfo.setAirplaneMode()` écrit `Settings.Global.AIRPLANE_MODE_ON`
   puis envoie un broadcast. Elle retourne actuellement un succès sans vérifier que
   le système a réellement changé d'état.
3. `runIpSearch()` dépend de `WRITE_SECURE_SETTINGS` pour le cycle automatique.
   Lorsque cette permission n'est pas disponible, le code passe en veille manuelle.
4. `A2MVoiceInteractionService` et sa session Assistant ouvrent l'écran IP Finder,
   mais aucune commande de bascule du mode avion n'est implémentée dans le service.
5. L'interface possède déjà le diagnostic Assistant, les règles, les cycles, la
   pause, l'historique et l'auto-connexion. La priorité est donc la fiabilisation du
   moteur et du lien Assistant, pas une réécriture complète de l'écran.

### AdBlock et DNS — P0

1. `Settings.adBlockEnabled` a actuellement la valeur par défaut `false`.
2. AdBlock et DNS sont appliqués comme deux décorations distinctes dans
   `BoxService.effectiveContent()`.
3. Un mécanisme de repli existe déjà lorsque Libbox rejette une combinaison, mais il
   peut désactiver une décoration sans disposer d'un modèle réseau unifié.
4. La validation finale de la configuration doit rester obligatoire avant chaque
   démarrage ou rechargement.

### Organisation des réglages — P1

1. L'écran principal contient encore un groupe séparé « Configuration VPN ».
2. Le DNS est exposé par `A2MSettingsDnsScreen` avec sa propre route.
3. Le moteur réseau est exposé par `A2MSettingsEngineScreen` avec une autre route.
4. Ces trois emplacements dispersent des options qui doivent être regroupées dans
   un écran unique « Réseau et DNS ».
5. Les profils, serveurs, routage, import/export, journaux et fonctions étrangères
   à cette partie ne doivent pas être supprimés.

## Problèmes non encore reproductibles

- Le chemin exact utilisé par l'autre application pour faire basculer le mode avion
  via son rôle Assistant n'est pas présent dans le code actuel d'A2M-TUN.
- Une connexion réelle sur chaque protocole ne peut pas être prouvée uniquement par
  un test de parsing ou `Libbox.checkConfig`.
- L'effet réel du mode avion dépend du fabricant, de la version Android et des
  privilèges accordés à l'application.

## Risques

- Afficher une bascule réussie sans observer le changement réel peut produire des
  cycles IP faux.
- Activer AdBlock par défaut sans sécuriser DNS + repli pourrait reproduire les
  crashes déjà signalés.
- Supprimer directement les anciennes routes sans migration peut perdre l'accès aux
  réglages existants.
- Déclarer l'IP Finder fonctionnel sans test sur l'appareil ne constituerait pas une
  preuve suffisante.

## Ordre de correction

1. Identifier et implémenter le cycle réel Assistant / mode avion / réseau mobile.
2. Ajouter l'observation vérifiée des états réseau et les délais d'expiration.
3. Ajouter les tests unitaires du moteur IP Finder.
4. Activer AdBlock par défaut et fiabiliser DNS + AdBlock.
5. Remplacer uniquement les écrans DNS et « Configuration VPN » par l'écran unifié.
6. Migrer les anciennes préférences.
7. Ajouter les tests Libbox et de non-régression.
8. Pousser sur `testing` et valider chaque phase avec GitHub Actions.
9. Reprendre ensuite les protocoles VMess, Trojan et les autres protocoles non
   fonctionnels.

## Politique de compilation

Toutes les compilations et tous les tests nécessitant une compilation seront lancés
sur GitHub Actions uniquement. Par défaut, la génération Android sera limitée aux
artefacts universel et `arm64-v8a`; les autres variantes restent conservées dans le
workflow et pourront être réactivées sur demande.

Avant chaque compilation, le rapport de phase rappellera :

- les phases terminées ;
- la phase en cours ;
- les phases restantes ;
- le commit vérifié ;
- les tests attendus ;
- les artefacts demandés.
