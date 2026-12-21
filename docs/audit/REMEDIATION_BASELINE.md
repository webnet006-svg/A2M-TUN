# A2M-TUN — Remediation baseline

Date de l'inspection : 2026-12-21
Branche : `testing`
Dernier commit inspecté : `5085ba97`

Cette base décrit uniquement les éléments confirmés dans le code. Les causes de
crash réseau et les connexions réelles ne sont pas considérées comme validées
avant les tests GitHub Actions et les essais avec des serveurs compatibles.

## État de validation initial

- Le dépôt principal et le sous-module Android sont propres et synchronisés.
- Les workflows Security, Lint, Test et Build du commit `5085ba97` sont réussis.
- La compilation locale n'a pas été exécutée.
- Les APK Android produits par la CI sont les variantes `other` et
  `other-legacy`; la configuration Gradle conserve l'APK universel et le split
  `arm64-v8a`.

## Architecture observée

- Importation et génération de profils : `Importer.kt`, `ServerDrafts.kt`,
  `ShareExport.kt`.
- Décorations DNS, routage et AdBlock : `A2MConfigDecorations.kt`.
- Démarrage/rechargement du tunnel : `BoxService.kt`.
- Capture des rapports JVM/Go : `CrashReportManager.kt`.
- Écrans de consultation et partage : `CrashReportListScreen.kt`,
  `CrashReportDetailScreen.kt`, `ReportShareDialog.kt`.
- Préférences persistantes : `Settings.kt` et `SettingsKey.kt`.

## Constats confirmés

### P0 — Diagnostic des crashes

1. `CrashReportManager` installe déjà un `Thread.UncaughtExceptionHandler` et
   archive les crashes JVM au redémarrage suivant.
2. La capture n'est pas pilotée par une préférence utilisateur dédiée.
3. Les logs d'exécution du service ne sont pas automatiquement persistés dans
   les rapports de crash.
4. L'écran de détail permet le partage d'une archive, mais ne propose pas un
   export direct d'un journal texte.
5. `CrashReportDetailScreen` transmet actuellement `hasLog = false` au dialogue
   de partage, même lorsqu'un fichier `go.log` ou `jvm.log` existe. Le partage
   des logs est donc incomplet.
6. Le système actuel peut inclure une configuration dans une archive. La
   future exportation devra masquer les secrets ou demander une confirmation
   explicite.

### P0 — DNS et AdBlock

1. `BoxService.effectiveContent` applique les décorations avant
   `Libbox.checkConfig`.
2. Le démarrage tente un repli sans AdBlock si `checkConfig` ou le démarrage
   échoue lorsque l'option est active.
3. Le rechargement possède également un repli, mais plusieurs chemins
   d'exception différents doivent être couverts par des tests de non-régression.
4. `A2MConfigDecorations` normalise les anciennes configurations DNS et injecte
   un DNS personnalisé, un bootstrap et des résolveurs de domaine.
5. Aucun test de connexion réelle ne permet encore de conclure que chaque
   combinaison DNS fonctionne avec chaque protocole.
6. La cause exacte du crash signalé avec DNS ou AdBlock n'est pas encore
   reproductible uniquement à partir des tests JVM. Elle devra être capturée
   par le nouveau journal persistant et isolée avec une matrice de configurations.

### P0 — Protocoles existants

Les protocoles exposés par l'importateur sont : VLESS, VMess, Trojan, SSH,
Shadowsocks, Hysteria2 et TUIC.

- VLESS possède les tests d'importation, d'édition et de génération les plus
  complets et est le seul protocole déclaré fonctionnel par le retour utilisateur.
- VMess possède des tests de parsing et de génération, mais doit être vérifié
  avec des connexions réelles, notamment pour TLS, WebSocket et gRPC.
- Trojan impose TLS dans l'éditeur, mais son fonctionnement réel doit être
  vérifié avec un serveur Trojan compatible.
- Shadowsocks, Hysteria2, TUIC et SSH ont des validateurs et des tests de
  génération, mais pas de preuve de connexion réelle dans cette inspection.
- Les configurations non reconnues par l'éditeur sont conservées en JSON brut,
  ce qui protège les données mais ne constitue pas une validation protocolaire.
- `Libbox.checkConfig` est appelé lors du démarrage/rechargement, mais il n'y a
  pas encore de matrice CI dédiée qui vérifie chaque protocole et chaque
  combinaison de transport.

## Risques prioritaires

1. Une exception native ou service peut ne pas être archivée sous forme de
   journal exploitable si elle survient avant l'écriture du rapport.
2. Un fallback AdBlock/DNS peut masquer la cause initiale sans conserver un
   diagnostic structuré suffisant.
3. Une configuration peut passer les tests de parsing mais échouer au démarrage
   réel à cause d'un transport, TLS, DNS ou serveur incompatible.
4. Les résultats de test actuels ne prouvent pas encore la compatibilité réseau
   de VMess, Trojan, Shadowsocks, Hysteria2, TUIC ou SSH.

## Ordre de remédiation approuvé

### Étape 1 — Journalisation et export

- Ajouter la préférence de journalisation des crashes.
- Persister les événements de démarrage, validation, DNS, AdBlock, TLS,
  authentification, transport et arrêt.
- Masquer les secrets.
- Corriger le partage des logs existants.
- Ajouter l'export `.txt` via le sélecteur Android.
- Tester l'écriture, la rotation, la suppression et l'absence de secrets.

### Étape 2 — Stabilisation DNS/AdBlock

- Ajouter des tests de décoration et de `Libbox.checkConfig` par cas.
- Vérifier les profils sans DNS, DNS legacy, DNS personnalisé et bootstrap.
- Vérifier les profils avec et sans route/rule-set.
- Conserver le tunnel actif en cas d'échec d'une option facultative.
- Remonter une erreur classifiée sans crash.

### Étape 3 — Réparation protocole par protocole

Ordre : VMess, Trojan, Shadowsocks, Hysteria2, TUIC, SSH, puis non-régression
VLESS. Chaque protocole doit passer importation, génération, `checkConfig`,
démarrage et test réseau réel avant d'être déclaré fonctionnel.

### Étape 4 — Validation CI et appareil

- Exécuter les tests JVM/Android et la compilation uniquement via GitHub Actions.
- Vérifier les artefacts universel et `arm64-v8a`.
- Tester les profils avec DNS et AdBlock activés sur appareil.
- Documenter séparément les problèmes de configuration, de serveur et de réseau.

## Problèmes non résolus à ce stade

- Cause exacte du crash DNS non reproduite.
- Cause exacte du crash AdBlock non reproduite.
- Fonctionnement réel de VMess, Trojan, Shadowsocks, Hysteria2, TUIC et SSH
  non confirmé par serveur de test.
- Export `.txt` des logs non implémenté.
- Préférence utilisateur de journalisation des crashes non implémentée.
