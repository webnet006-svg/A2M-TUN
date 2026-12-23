# A2M-TUN — Baseline de remédiation

**Phase :** 0 — inspection avant correction
**Date :** 21 décembre 2026
**Branche :** `testing`
**Commit inspecté :** `5003695e` (`docs: add complete application audit`)
**Dépôt :** `webnet006-svg/A2M-TUN`
**Client Android inspecté :** sous-module `clients/android` au commit `7ba57a0788120310d2fb01aaba87afe4846b3e70`
**Compilation locale :** aucune compilation locale effectuée.
**Statut de cette phase :** baseline statique produite ; aucune correction produit commencée.

## 1. Périmètre et méthode

L'inspection a porté sur :

- le moteur Go et ses options dans le dépôt principal ;
- les protocoles et leurs enregistrements ;
- la validation sémantique récente ;
- le sous-module Android, ses importateurs, son éditeur et ses tests ;
- les workflows GitHub Actions ;
- les dépendances et versions visibles dans les fichiers de build ;
- l'état Git, les sous-modules et les fichiers déjà modifiés ;
- les tests unitaires et tests de protocoles présents dans le dépôt.

Les résultats sont séparés en quatre catégories :

- **CONFIRMÉ :** visible directement dans le code ou dans la configuration du dépôt ;
- **DÉJÀ CORRIGÉ :** traité par les commits précédents et à préserver par des tests ;
- **À VALIDER PAR CI/APPAREIL :** plausible ou structurellement incomplet, mais nécessitant l'exécution GitHub Actions ou un appareil ;
- **NON REPRODUCTIBLE STATIQUEMENT :** impossible à conclure sans serveur réel, réseau ou binaire final.

## 2. État du dépôt

### 2.1 État Git

Au début de la phase :

- branche active : `testing` ;
- branche locale alignée avec `origin/testing` ;
- aucun fichier produit modifié ou non suivi avant la création de cette baseline ;
- dernier changement : ajout de `audit.md` ;
- aucun changement utilisateur non validé à écraser.

### 2.2 Sous-modules

| Sous-module | État | Périmètre |
|---|---|---|
| `clients/android` | initialisé, commit `7ba57a0...` | inspecté |
| `clients/apple` | non initialisé | hors périmètre fonctionnel demandé |
| `clients/desktop` | non initialisé | hors périmètre fonctionnel demandé |

Les sous-modules Apple et desktop ne sont pas nécessaires pour corriger le client Android demandé. Leur absence ne constitue pas une validation de ces clients.

## 3. Architecture observée

### 3.1 Moteur Go

Le moteur principal est le module Go `github.com/sagernet/sing-box`, en Go `1.26.0` selon `go.mod`. Les options de configuration sont centralisées dans `option/`. Les protocoles disposent de packages dédiés sous `protocol/` et sont enregistrés par type dans les registres inbound/outbound.

Protocoles repérés dans le moteur : VLESS, VMess, Trojan, AnyTLS, Hysteria, Hysteria2, TUIC, Shadowsocks, ShadowTLS, Naive, SSH, SOCKS, HTTP, WireGuard, OpenVPN, OpenConnect, Tailscale, Tor, Tun, Snell et autres composants de routage.

La validation sémantique est branchée dans `option/options.go` et implémentée dans `option/validation.go`. Elle s'exécute avant la création des services et listeners.

### 3.2 Android

Le client Android est séparé dans le sous-module `clients/android`. Les frontières importantes sont :

- `dams/importer/Importer.kt` : détection et conversion des liens ;
- `dams/importer/ServerDrafts.kt` : génération de profils depuis les champs de l'éditeur ;
- `dams/importer/A2MExportFile.kt` : format `.a2m` ;
- `dams/importer/ShareExport.kt` : export et partage ;
- `compose/screen/configuration/ProfileImportHandler.kt` : import utilisateur ;
- `compose/screen/am/A2MServerEditorScreen.kt` : interface de saisie ;
- `app/src/test/...` : tests JVM Android.

Les capacités Android ne sont pas automatiquement identiques aux capacités du moteur source. Cette distinction devra être matérialisée par une API de capacités ou par une liste générée depuis le build Libbox.

## 4. Problèmes confirmés

### P0 — Format `.a2m` non confidentiel

**Fichiers :** `A2MExportFile.kt`, `ProfileImportHandler.kt`, `A2MExportFileTest.kt`.

Le format v1 comporte `format`, `version`, `encoding`, `entries` ou `payload`, et `sha256`. Le mode `gzip+base64url` est une compression et un encodage, pas un chiffrement. Le code source le documente explicitement.

Le SHA-256 détecte une corruption ou modification accidentelle, mais ne prouve ni l'origine ni la confidentialité. Les profils, mots de passe et autres secrets restent récupérables sans code.

Il n'existe pas actuellement :

- de format `.a2m` v2 ;
- de code d'accès ;
- de KDF ;
- de nonce ou tag AEAD ;
- de date de création ou d'expiration ;
- d'identifiant d'export ;
- de limite de tentatives ;
- de message spécifique pour un fichier expiré.

**Risque :** critique pour tout export contenant des identifiants de serveur.

**Tests nécessaires :** code correct/incorrect, expiration, dates invalides, nonce/tag, altération, version 1, version inconnue, fichiers volumineux et erreurs sans secrets.

### P0 — VMess non aligné entre les couches

**Fichiers :** `Importer.kt`, `ServerDrafts.kt`, `option/vmess.go`, `option/validation.go`, tests VMess moteur.

L'importateur et l'éditeur Android ne reposent pas sur une source unique des chiffrements VMess réellement acceptés par le moteur. Certaines valeurs historiques peuvent être acceptées par un parseur puis rejetées par les options ou par `Libbox.checkConfig`, ou être remplacées par `auto` dans l'éditeur.

L'importation JSON VMess construit le nom de service gRPC à partir de `path`. Le champ gRPC `serviceName`/`service_name` doit être lu séparément lorsque le format source le fournit.

**Risque :** profil importé avec succès mais inutilisable ou connecté au mauvais service gRPC.

### P0 — Trojan sans TLS possible côté Android

**Fichiers :** `Importer.kt`, `ServerDrafts.kt`, `A2MServerEditorScreen.kt`, `option/trojan.go`, `option/validation.go`.

L'importateur accepte une valeur `security=none` en désactivant TLS. L'éditeur permet également une sélection de sécurité qui peut produire un Trojan sans TLS. Cette politique n'est pas suffisamment explicite par rapport au comportement attendu d'un Trojan standard.

**Risque :** profil trompeusement valide, échec de handshake ou incompatibilité avec les serveurs Trojan usuels.

**Décision requise dans la correction :** imposer TLS partout si c'est l'implémentation retenue, ou documenter et tester séparément la variante non standard. La valeur ne doit jamais être silencieusement acceptée par une couche puis rejetée par une autre.

### P0/P1 — SSH présent dans le moteur mais absent de l'expérience Android

**Fichiers :** `protocol/ssh/outbound.go`, `option/ssh.go`, `Importer.kt`, `ServerDrafts.kt`, `A2MServerEditorScreen.kt`.

Le moteur possède un outbound SSH avec mot de passe, clé privée, passphrase, clés d'hôte et options d'algorithmes. Android ne l'expose pas dans son enum de protocoles, son éditeur, son importateur ou son export de liens.

Points de sécurité confirmés dans le moteur :

- port par défaut `22` ;
- utilisateur par défaut `root` ;
- callback de clé d'hôte qui accepte toute clé si aucune clé n'est configurée ;
- authentification vide non rejetée immédiatement.

Le moteur implémente un proxy sortant SSH ; cela ne prouve pas la présence d'un port forwarding SSH générique.

### P1 — Validation sémantique partielle

**Fichiers :** `option/options.go`, `option/validation.go`, options protocolaires.

Les validations déjà présentes couvrent plusieurs utilisateurs, UUID, doublons, TLS désactivé avec champs résiduels, Reality partiel et QUIC V2Ray sans TLS. Elles ne couvrent pas encore toutes les relations :

- SNI/ALPN/transport/Reality par protocole ;
- certificats et clés lisibles au moment opportun ;
- toutes les valeurs de transport ;
- capacités réelles du binaire ;
- ports disponibles et erreurs de bind ;
- interfaces et adresses d'écoute ;
- tous les paramètres MTU/débits/fenêtres/UDP ;
- classification structurée des erreurs.

### P1 — Capacités QUIC non exposées à Android

Le dépôt contient `constant/quic.go` et `constant/quic_stub.go` avec le build tag `with_quic`, ainsi que des protocoles Hysteria, Hysteria2 et TUIC. Le build Libbox ajoute `with_quic`, mais l'interface Android ne reçoit pas encore une liste de capacités vérifiée depuis le binaire chargé.

La présence d'un package ou d'un build tag dans le dépôt ne doit pas être utilisée seule pour annoncer une fonctionnalité disponible dans un APK donné.

### P1 — Listeners et ports

La validation centrale ne peut pas confirmer statiquement qu'un port est libre, qu'une interface existe ou qu'un bind sera autorisé. Il faut distinguer port fixe, port dynamique, port déjà occupé, adresse invalide et permissions insuffisantes. Une adresse utilisateur ne doit pas être remplacée silencieusement par `0.0.0.0`.

### P1 — Tests inter-couches incomplets

Le moteur dispose déjà de nombreux tests de protocoles sous `test/`, notamment VMess, Trojan, VLESS, TLS, Reality, QUIC, Shadowsocks, OpenVPN, OpenConnect et autres. Android possède des tests JVM pour importateur, export et logique A2M.

Il manque cependant une matrice inter-couches qui génère une configuration Android, l'envoie à `Libbox.checkConfig`, compare les champs importants et distingue parsing réussi de configuration réellement acceptée par le moteur.

## 5. Corrections déjà présentes à préserver

Les commits précédents ont apporté des améliorations qui ne doivent pas être régressées :

| Commit | Amélioration visible |
|---|---|
| `3deed98d` | validation sémantique centralisée de configurations protocolaires |
| `36a6d1b6` | validation ShadowTLS et Naive |
| `7dfa6461` | validation Reality et transport V2Ray |
| `5a1acfa4` | formatage du test de validation |
| `5003695e` | audit technique de référence |

Les tests de non-régression devront couvrir ces règles avant tout changement de validation.

## 6. Points non reproductibles sans CI, appareil ou serveur

Les éléments suivants ne peuvent pas être déclarés fonctionnels ou cassés sur la seule base de la lecture statique :

- connexion réseau réelle Trojan, VMess ou SSH ;
- compatibilité avec un serveur spécifique ;
- comportement DNS, MTU, NAT, pare-feu et réseau mobile ;
- fonctionnement du VPN sur chaque version Android ;
- signature et installation de l'APK final ;
- capacité effective du binaire après compilation avec ses tags ;
- absence réelle de secrets dans tous les logs d'exécution ;
- port effectivement attribué pour un listener dynamique ;
- performances et stabilité sous charge.

Ces éléments seront classés séparément comme `VALIDÉ PAR CI`, `VALIDÉ SUR APPAREIL` ou `VALIDÉ AVEC SERVEUR RÉEL` lorsqu'une preuve sera disponible.

## 7. État des workflows GitHub Actions

### Workflow `test.yml`

Le workflow :

- initialise le sous-module Android ;
- prépare les tags Go ;
- rafraîchit `go.mod`/`go.sum` sur GitHub ;
- construit le binaire Go ;
- lance `go vet` ;
- lance `go test`.

Il ne lance pas actuellement les tests JVM Android dans ce workflow.

### Workflow `build.yml`

Le workflow contient une matrice Android avec des tâches `assemble...Release` et `test...DebugUnitTest` exécutées par Gradle sur GitHub. Il produit les APK selon les variantes et gère la signature de release via secrets GitHub.

La phase de correction devra conserver ce workflow, réutiliser ses tâches existantes et ne pas créer un second pipeline concurrent inutile.

### Workflows `lint.yml` et `security.yml`

Ils exécutent respectivement le lint Go et `govulncheck` sur GitHub. Les changements cryptographiques Android devront ajouter des contrôles adaptés à la dépendance choisie et conserver les erreurs critiques visibles.

## 8. Versions et dépendances observées

- Go : `1.26.0` dans `go.mod`, workflows en `1.26.x` ;
- Kotlin : `2.4.10` dans le build Android ;
- compile SDK Android : `37.1` ;
- min SDK : `24` ;
- target SDK : `37` ;
- Kotlin serialization JSON : `1.11.0` ;
- coroutines Android : `1.11.0`.

Toute nouvelle dépendance cryptographique Android devra être justifiée, maintenue, compatible avec la min SDK et contrôlée par CI. Aucune primitive cryptographique maison ne doit être ajoutée.

## 9. Ordre de remédiation approuvé

### Phase 1 — A2M v2 sécurisé

Créer un format versionné et compatible v1, avec AEAD, KDF reconnue, code d'accès, expiration, identifiant et tests complets. Modifier ensuite l'UI d'export/import et les messages d'erreur.

### Phase 2 — VMess

Aligner les chiffrements avec la source moteur réelle, corriger `service_name`, renforcer les validations transport/TLS et ajouter les fixtures Android → Libbox.

### Phase 3 — Trojan

Choisir la politique TLS conforme à l'implémentation retenue, l'appliquer au moteur/importateur/éditeur/export et ajouter les tests d'incompatibilité.

### Phase 4 — SSH Android

Ajouter l'éditeur/import/export sécurisé uniquement pour le proxy SSH effectivement supporté. Exiger une authentification et traiter les clés d'hôte sans accepter silencieusement toute clé.

### Phase 5 — autres protocoles et matrice

Comparer moteur, binaire Android, importateur, éditeur et export. Masquer les capacités non intégrées au lieu de les simuler.

### Phase 6 — TLS, Reality, QUIC et capacités

Centraliser la matrice de compatibilité, l'exposer au client et vérifier les build tags réellement utilisés.

### Phase 7 — listeners, logs et migrations

Compléter les erreurs structurées, la gestion des ports/adresses, la classification des journaux et la migration de schéma.

### Phase 8 — audit final

Produire `docs/audit/FINAL_AUDIT.md` avec la classification de chaque constat, les commits, les workflows, les artefacts et les limites restantes.

## 10. Règles de preuve pour la suite

Une phase ne sera pas déclarée terminée sans :

1. modification ciblée et documentée ;
2. tests de non-régression ajoutés ;
3. vérification statique locale limitée à la lecture, au diff et au formatage non compilant si nécessaire ;
4. commit indépendant sur `testing` ;
5. workflow GitHub Actions exécuté sur le commit exact ;
6. résultat réel et URL du workflow ;
7. artefact vérifié lorsque la phase concerne Android ;
8. liste explicite des problèmes restants.

Aucune compilation locale ne sera lancée. Aucun échec ne sera masqué par une commande de succès forcé.



## 11. Inspection complémentaire du cycle actuel

Cette section complète l'audit existant sans remplacer ses constats.

### 11.1 Journalisation et crashes

- `CrashReportManager` installe déjà un `Thread.UncaughtExceptionHandler` et archive les crashes JVM au redémarrage suivant.
- Il n'existe pas encore de préférence utilisateur dédiée pour activer ou désactiver la capture persistante.
- Les logs d'exécution du service ne sont pas automatiquement agrégés dans un rapport de crash.
- L'écran de détail permet de partager une archive, mais ne propose pas d'export direct en fichier texte.
- `CrashReportDetailScreen` transmet actuellement `hasLog = false` au dialogue de partage, même lorsqu'un fichier `go.log` ou `jvm.log` existe.
- L'export devra masquer les secrets ou demander une confirmation explicite avant d'inclure une configuration.

### 11.2 DNS et AdBlock

- `BoxService.effectiveContent` applique les décorations avant `Libbox.checkConfig`.
- Le démarrage et le rechargement possèdent déjà des replis sans AdBlock pour éviter qu'une option facultative rende le tunnel inutilisable.
- `A2MConfigDecorations` normalise les anciennes configurations DNS et injecte un DNS personnalisé, un bootstrap et des résolveurs de domaine.
- Les tests JVM couvrent plusieurs structures DNS et AdBlock, mais ne constituent pas un test de connexion réelle avec tous les protocoles.
- La cause exacte du crash signalé avec DNS ou AdBlock n'est pas encore reproductible statiquement. Elle devra être capturée par le journal persistant et isolée avec une matrice de configurations.

### 11.3 Protocoles Android

Les protocoles exposés par l'importateur sont VLESS, VMess, Trojan, SSH, Shadowsocks, Hysteria2 et TUIC.

- VLESS possède la couverture d'importation, d'édition et de génération la plus complète et est le seul protocole déclaré fonctionnel par le retour utilisateur.
- VMess possède des tests de parsing et de génération, mais doit être vérifié avec des serveurs réels, notamment pour TLS, WebSocket et gRPC.
- Trojan impose TLS dans l'éditeur, mais son fonctionnement réel doit être vérifié avec un serveur compatible.
- Shadowsocks, Hysteria2, TUIC et SSH ont des validateurs et des tests de génération, mais aucune preuve de connexion réelle n'est disponible dans cette inspection.
- Les configurations non reconnues par l'éditeur sont conservées en JSON brut. Cela protège les données, mais ne constitue pas une validation protocolaire.
- `Libbox.checkConfig` est appelé au démarrage/rechargement, mais aucune matrice CI dédiée ne vérifie encore chaque protocole et chaque combinaison de transport.

## 12. Plan de remédiation exécuté dans l'ordre

1. Ajouter la journalisation persistante des crashes et événements réseau, avec masquage des secrets.
2. Ajouter l'export direct des logs en `.txt` et corriger le partage des logs existants.
3. Reproduire et corriger séparément les crashes DNS et AdBlock, sans désactiver silencieusement le tunnel.
4. Ajouter une matrice de validation par protocole : importation, génération, `Libbox.checkConfig`, démarrage et erreur classifiée.
5. Réparer VMess et Trojan en priorité, puis vérifier Shadowsocks, Hysteria2, TUIC et SSH.
6. Exécuter les tests et compilations uniquement via GitHub Actions.
7. Valider sur appareil et avec des serveurs de test avant de déclarer un protocole opérationnel.

## 13. État actuel et limites

- Le dépôt était propre avant cette phase et reste sans compilation locale.
- Les workflows du commit `5085ba97` étaient tous réussis : Build, Test, Lint et Security.
- La cause exacte des crashes DNS et AdBlock reste non résolue tant qu'un rapport persistant ou une reproduction appareil n'est pas disponible.
- Les connexions réelles VMess, Trojan, Shadowsocks, Hysteria2, TUIC et SSH restent à valider avec des serveurs compatibles.

## 14. Addendum de vérification — IP Finder et Réseau/DNS

Inspection complémentaire du 22 décembre 2026, après comparaison avec les captures
du système IP Finder fonctionnel utilisé sur l'appareil.

### IP Finder

- L'interface A2M possède déjà les éléments visibles dans le système de référence :
  IP cellulaire, état Wi-Fi, diagnostic Assistant, règles, cycles, pause,
  auto-connexion, progression et historique.
- `A2MVoiceInteractionService` ouvre actuellement l'écran IP Finder, mais le
  service Assistant n'exécute pas encore le cycle de changement du mode avion.
- `runIpSearch` appelle directement `Settings.Global.AIRPLANE_MODE_ON` lorsque
  `WRITE_SECURE_SETTINGS` est disponible, sans attendre une confirmation de l'état
  réel du système.
- En absence de cette permission, la recherche passe en veille manuelle. Ce
  comportement doit être remplacé par le mécanisme Assistant réellement validé sur
  l'appareil, sans afficher une réussite fictive.
- La lecture actuelle privilégie les interfaces `rmnet`, `ccmni`, `ccemni` et
  `wwan`. Elle doit être complétée par une observation de la connectivité et par
  des délais d'expiration vérifiés.

### Réseau, DNS et AdBlock

- `Settings.adBlockEnabled` est actuellement initialisé à `false` et devra devenir
  `true` par défaut pour les nouvelles installations, sans écraser un choix explicite
  de désactivation d'un utilisateur existant.
- Les réglages sont actuellement répartis entre le groupe « Configuration VPN »,
  `A2MSettingsDnsScreen` et `A2MSettingsEngineScreen`.
- La refonte supprimera uniquement cette ancienne organisation et créera un écran
  unique « Réseau et DNS ». Les profils, serveurs, routage, import/export, journaux
  et autres réglages ne seront pas supprimés.
- Toute configuration unifiée devra être validée par Libbox avant démarrage ou
  rechargement, avec un repli explicite et un journal sans secrets en cas d'échec.

## 15. Mise à jour de suivi — 23 décembre 2026

Les constats historiques ci-dessus sont conservés pour la traçabilité. Les
éléments suivants ont depuis été traités et validés par les workflows GitHub
Actions du commit `435629bc` :

- IP Finder : confirmation de l'état du mode avion et restauration de l'état
  initial en cas d'arrêt ou d'erreur.
- AdBlock : activé par défaut pour une nouvelle installation, sans écraser le
  choix déjà enregistré d'un utilisateur existant.
- Réseau/DNS : écran unifié, replis indépendants DNS/AdBlock et migration des
  anciens noms `doh`, `dot`, `doq` et `dns` vers les types actuels.
- VMess/Trojan : conservation correcte de `serviceName` gRPC et absence de
  conversion d'un chemin WebSocket en nom de service.
- Crashs : rattachement de journaux moteur bornés et masqués aux rapports JVM.
- TUIC et Shadowsocks : UUID contrôlé, méthodes Shadowsocks centralisées et
  normalisées.
- SSH/Hysteria2 : importation, édition, génération et export `.a2m` présents ;
  une clé privée SSH reste volontairement exclue des liens partageables.

Le workflow Build vérifié sur ce commit a produit la bibliothèque Android
`arm64` et les APK Android prévus par le profil rapide. Les connexions réelles
avec des serveurs VMess, Trojan, SSH, Hysteria2, TUIC et Shadowsocks, ainsi que
la validation sur appareil, restent des preuves à obtenir séparément ; les tests
de parsing ou `Libbox.checkConfig` ne les remplacent pas.
