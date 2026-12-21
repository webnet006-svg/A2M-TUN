# Audit technique complet de A2M-TUN

**Date de l'audit :** 21 décembre 2026  
**Branche examinée :** `testing`  
**Dépôt :** `webnet006-svg/A2M-TUN`  
**Périmètre :** moteur sing-box présent dans ce dépôt et client Android présent dans le sous-module `clients/android`.  
**Compilation locale :** aucune compilation ni test nécessitant une compilation n'a été lancé localement, conformément à la contrainte du projet. Les vérifications de compilation devront être faites par GitHub Actions.

> Ce document est destiné à être relu par une autre IA ou par un développeur. Les constats marqués **Confirmé** proviennent directement du code. Les constats marqués **À reproduire** nécessitent une exécution sur appareil, un serveur réel ou un workflow GitHub Actions avant d'être déclarés définitivement résolus ou régressifs.

## 1. Résumé exécutif

A2M-TUN dispose d'une base fonctionnelle sérieuse : le moteur possède de nombreux protocoles, une validation sémantique centralisée récente, une suite de tests Go ciblée, un importateur Android de liens courants et un format d'export `.a2m` avec contrôle d'intégrité.

Les risques les plus importants sont toutefois situés aux frontières entre les couches :

1. **Le fichier `.a2m` codé n'est pas sécurisé.** Il est compressé et encodé en Base64URL, mais il reste récupérable par toute personne qui possède le fichier. Il n'existe actuellement ni code d'accès, ni chiffrement, ni date d'expiration.
2. **SSH est implémenté dans le moteur, mais pas dans l'expérience Android.** Le protocole n'est pas disponible dans l'énumération de l'importateur, l'éditeur ou les exports de l'application.
3. **VMess n'est pas homogène entre l'importateur et le moteur.** L'importateur accepte des chiffrements qui ne figurent pas dans l'ensemble accepté par les options VMess du moteur, et l'importation JSON VMess utilise le champ `path` comme nom de service gRPC.
4. **Trojan peut être construit sans TLS par l'application.** L'éditeur et l'importateur acceptent `security=none`, alors que la compatibilité attendue par la plupart des serveurs Trojan repose sur TLS. Il faut décider et appliquer une politique unique, testée par le moteur et par l'interface.
5. **La validation centrale est utile mais incomplète.** Elle contrôle les identifiants, plusieurs règles TLS et certaines règles QUIC, mais ne vérifie pas encore tout le transport, les adresses d'écoute, les collisions de ports, les capacités réellement compilées, les certificats sur disque ou toutes les incompatibilités SNI/ALPN/Reality/multiplexage.
6. **La couverture de tests ne représente pas encore toute la matrice produit.** Les tests actuels couvrent surtout des fonctions de validation et l'encodage `.a2m`. Il manque les scénarios d'expiration, de code d'accès, de SSH, de VMess gRPC, de Trojan sans TLS, de migration et de validation complète via `Libbox.checkConfig`.

### Priorités

| Priorité | Sujet | Risque |
|---|---|---|
| P0 | Chiffrement, code d'accès et expiration `.a2m` | Fuite de mots de passe et absence de contrôle de durée |
| P0 | Alignement Trojan/VMess entre UI, importateur et moteur | Profils importés mais inutilisables |
| P0 | Ajouter la couverture de tests Android et GitHub Actions | Régressions non détectées |
| P1 | Exposer SSH dans l'application avec authentification sûre | Fonction demandée absente de l'application |
| P1 | Compléter la validation des transports, TLS, Reality et QUIC | Configurations acceptées puis échec au démarrage |
| P1 | Vérifier les journaux et les erreurs sans secrets | Diagnostic difficile et risque de fuite |
| P2 | Migrations, compatibilité historique et matrice de capacités | Régressions lors des futures versions |

## 2. Architecture examinée

### 2.1 Moteur

Le dépôt principal contient le moteur et les options de configuration. Les protocoles repérés comprennent notamment VLESS, VMess, Trojan, AnyTLS, Hysteria, Hysteria2, TUIC, Shadowsocks, ShadowTLS, Naive, SSH, SOCKS, HTTP, WireGuard, OpenVPN, OpenConnect, Tailscale, Tor, Tun et plusieurs composants de routage.

La validation sémantique est regroupée dans `option/validation.go` et appelée avant la création des services dans `option/options.go`. Les tests ciblés se trouvent principalement dans `option/validation_test.go`.

### 2.2 Client Android

Le client Android est un sous-module distinct. Les principales couches observées sont :

- `dams/importer/Importer.kt` : détection et conversion des liens/configurations ;
- `dams/importer/ServerDrafts.kt` : construction de profils depuis l'éditeur ;
- `dams/importer/A2MExportFile.kt` : format `.a2m` ;
- `dams/importer/ShareExport.kt` : partage et export ;
- `compose/screen/configuration/ProfileImportHandler.kt` : entrée utilisateur et import ;
- `compose/screen/am/A2MServerEditorScreen.kt` : interface de création/modification des serveurs ;
- les workflows `.github/workflows/build.yml` et `.github/workflows/test.yml` : compilation et tests sur GitHub.

Les sous-modules Apple et desktop ne sont pas inclus dans cet audit fonctionnel, conformément au périmètre demandé qui exclut l'ajout de versions macOS/Windows. Leur état ne doit toutefois pas être interprété comme une validation de ces clients.

## 3. Constats confirmés par le code

### 3.1 Format `.a2m` : intégrité présente, confidentialité absente — P0

**Fichiers concernés :**

- `clients/android/app/src/main/java/io/nekohasekai/sfa/dams/importer/A2MExportFile.kt:21-35` ;
- `clients/android/app/src/main/java/io/nekohasekai/sfa/dams/importer/A2MExportFile.kt:91-105` ;
- `clients/android/app/src/main/java/io/nekohasekai/sfa/dams/importer/A2MExportFile.kt:108-150`.

**Constat confirmé :** le mode `gzip+base64url` compresse puis encode le JSON. Le commentaire du code indique explicitement qu'il ne s'agit ni d'un chiffrement ni d'une signature. Le SHA-256 compare le contenu à une empreinte placée dans le même fichier.

**Conséquences :**

- toute personne ayant le fichier peut décoder les serveurs, identifiants, mots de passe et clés privées qu'il contient ;
- le SHA-256 détecte une corruption accidentelle, mais ne prouve pas l'origine du fichier ;
- le contenu peut être réutilisé indéfiniment ;
- il n'existe pas de date de création, de date d'expiration, d'émetteur ou de version de politique ;
- il n'existe pas de code à saisir lors de l'importation ;
- l'utilisateur peut croire que « codé » signifie « chiffré », ce qui est faux et dangereux.

**Correction recommandée :** introduire un nouveau format versionné sans casser la version 1 :

```json
{
  "format": "a2m",
  "version": 2,
  "encoding": "encrypted+base64url",
  "created_at": "2026-12-21T12:00:00Z",
  "expires_at": "2027-01-21T12:00:00Z",
  "kdf": "argon2id",
  "nonce": "...",
  "ciphertext": "...",
  "tag": "..."
}
```

La clé doit être dérivée d'un code fourni par l'utilisateur avec Argon2id ou, à défaut, une primitive KDF reconnue et paramétrée. Le contenu doit être chiffré avec une AEAD telle que XChaCha20-Poly1305 ou AES-GCM. Le mot de passe, la clé privée et le code ne doivent jamais être enregistrés en clair dans le fichier ou les journaux. L'expiration doit être contrôlée avant l'importation des profils et produire une erreur distincte, par exemple `Fichier A2M expiré le ...`.

**Compatibilité recommandée :** continuer à lire la version 1 avec un avertissement explicite « fichier non chiffré », et n'utiliser la version 2 pour les nouveaux exports codés. Une migration silencieuse ne doit jamais remplacer ou modifier le fichier original.

### 3.2 Reconnaissance et import `.a2m` — partiellement fonctionnel — P1

**Fichiers concernés :**

- `A2MExportFile.kt:73-74` ;
- `Importer.kt:80-95` ;
- `ProfileImportHandler.kt` autour de `importA2M` ;
- `A2MExportFileTest.kt`.

**Ce qui fonctionne :** l'application reconnaît un objet JSON dont `format` vaut `a2m`, vérifie la version, le nombre maximal d'entrées, la taille décompressée et le SHA-256, puis transmet les configurations à l'importateur.

**Ce qui manque :** la structure de décodage ne contient que `entries` et `encoding`. Elle ne peut donc pas transporter ou vérifier un code d'accès, une expiration, un émetteur, un identifiant d'export ou une politique de révocation. Les tests ne couvrent pas les dates passées, les dates invalides, les fuseaux horaires, le code erroné ou le nombre maximal de tentatives.

**À ajouter :** tests unitaires JVM pour : expiration exacte, expiration dans le passé, date absente sur version 2, code correct, code incorrect, payload altéré, horloge décalée, fichier version 1 conservé, fichier version inconnue, et message d'erreur non secret.

### 3.3 VMess : divergences de chiffrement — P0

**Fichiers concernés :**

- `clients/android/app/src/main/java/io/nekohasekai/sfa/dams/importer/Importer.kt:334-383` ;
- `clients/android/app/src/main/java/io/nekohasekai/sfa/dams/importer/ServerDrafts.kt:53-57` ;
- `option/vmess.go` ;
- `option/validation.go:236-...`.

**Constat confirmé :** l'importateur VMess accepte une liste plus large de valeurs (`aes-128-ctr`, `aes-192-ctr`, `aes-256-ctr` notamment dans le parseur historique), tandis que l'éditeur Android limite sa liste et que les options VMess du moteur n'exposent pas nécessairement ces mêmes valeurs. Un lien peut donc être accepté par l'importateur puis rejeté par le moteur, ou être normalisé vers une valeur différente dans l'éditeur.

**Correction :** définir une source unique des chiffrements réellement supportés par la version compilée du moteur. L'importateur et l'éditeur doivent refuser les valeurs non supportées avec un message clair, sans les remplacer silencieusement par `auto`. Ajouter un test par valeur, y compris les anciennes valeurs historiques qui doivent soit être migrées explicitement, soit être rejetées avec une explication.

### 3.4 VMess : nom de service gRPC mal interprété — P0

**Fichier :** `Importer.kt:355-360`.

**Constat confirmé :** lors de l'importation JSON VMess, `serviceName` est construit avec `root.string("path").trimStart('/')`. Pour un transport gRPC, le chemin et le nom de service sont des champs distincts dans les formats courants. Le service gRPC peut donc être perdu ou remplacé par une valeur incorrecte.

**Correction :** lire séparément `serviceName`/`service_name` lorsqu'il existe, conserver `path` pour les transports qui l'utilisent, puis ajouter des fixtures VMess pour TCP, WebSocket, gRPC, HTTP/2 et HTTPUpgrade. Le résultat doit être comparé au JSON sing-box final et validé par `Libbox.checkConfig` dans GitHub Actions.

### 3.5 VMess : validation de compatibilité incomplète — P1

L'UUID et certains champs numériques sont validés dans le moteur, mais l'importateur ne fournit pas toujours une erreur utilisateur détaillée avant de générer la configuration. Les interactions entre `security`, `alter_id`, TLS, SNI, ALPN, transport et Reality ne sont pas toutes testées dans la couche Android.

Il faut notamment vérifier : UUID strict, `alter_id >= 0`, transport réellement supporté, hôte WebSocket, chemin, nom de service gRPC, TLS explicite, SNI cohérent et absence de paramètres Reality sur VMess si cette combinaison n'est pas implémentée.

### 3.6 Trojan : l'interface permet une configuration sans TLS — P0

**Fichiers concernés :**

- `Importer.kt:386-419` ;
- `A2MServerEditorScreen.kt:264-275` ;
- `ServerDrafts.kt:...` ;
- `option/validation.go` et `option/trojan.go`.

**Constat confirmé :** l'importateur traite `security=none` comme TLS désactivé et l'éditeur expose les choix de sécurité généraux qui peuvent aboutir à `none`. Dans l'éditeur, un changement de protocole depuis un profil sans TLS est corrigé vers TLS, mais l'utilisateur peut encore sélectionner ou importer un Trojan sans TLS.

**Risque :** un profil est considéré comme construit correctement côté Android, puis échoue au handshake ou se comporte différemment d'un serveur Trojan standard. Le problème peut être confondu avec un problème réseau.

**Décision à prendre et appliquer partout :** si l'implémentation retenue exige TLS pour Trojan, supprimer `none` des choix, rejeter les URI sans TLS avec une erreur explicite et conserver TLS par défaut. Si le moteur supporte volontairement une variante sans TLS, elle doit être documentée comme une compatibilité spécifique et couverte par un test client/serveur réel ; elle ne doit pas être présentée comme Trojan standard.

**À vérifier sur GitHub Actions :** configuration Trojan avec TLS, sans TLS, mauvais SNI, ALPN incompatible, mot de passe vide, mot de passe correct et transport WebSocket/gRPC.

### 3.7 Trojan : distinction configuration/réseau insuffisante — P1

Les erreurs retournées par l'importateur sont souvent génériques (`unsupported transport`, `invalid port`, `missing password`). Elles sont utiles pour l'import, mais l'application doit conserver une classification stable : configuration, authentification, TLS, DNS, transport ou réseau. Cette classification est nécessaire pour éviter d'afficher « serveur hors ligne » lorsqu'un SNI ou un mot de passe est incorrect.

### 3.8 SSH : moteur présent, fonctionnalité Android absente — P0/P1

**Fichiers concernés :**

- `protocol/ssh/outbound.go:31-123` ;
- `option/ssh.go:5-19` ;
- `Importer.kt:37-44` ;
- `ServerDrafts.kt` ;
- `A2MServerEditorScreen.kt:200-223`.

**Constat confirmé :** le moteur enregistre un outbound `ssh` et prend en charge mot de passe, clé privée, passphrase, clé d'hôte, algorithmes et multiplexage. En revanche, `Importer.Protocol` ne contient pas SSH, `ServerDraft` ne permet pas de le construire, l'éditeur ne l'affiche pas et les exports de liens ne le prennent pas en charge.

**Point de périmètre :** le code actuel est un proxy sortant via SSH. Ce n'est pas encore une interface complète de port forwarding SSH local/distant ou de SOCKS dynamique. Il faut définir dans l'application si « SSH Tunnel » signifie proxy sortant sing-box ou tunnel SSH générique avec redirections de ports.

**Fonction à ajouter pour le proxy sortant :** protocole SSH dans l'éditeur et l'importateur, hôte, port, utilisateur, mot de passe ou clé privée, passphrase, clé d'hôte vérifiée, algorithmes avancés, nom de profil, tests de connexion et export `.a2m` versionné. Ne jamais mettre une clé privée dans un lien partageable sans chiffrement.

**Problèmes de sécurité confirmés dans le moteur :**

- le port par défaut est 22 ;
- l'utilisateur par défaut est `root` ;
- si aucune clé d'hôte n'est configurée, le callback accepte toute clé distante (`outbound.go:167-170`) ;
- l'absence de mot de passe et de clé privée n'est pas rejetée immédiatement : l'échec arrive plus tard lors de l'authentification.

**Correction recommandée :** ne pas utiliser `root` par défaut dans l'interface, exiger au moins une méthode d'authentification, proposer une empreinte de clé d'hôte obligatoire ou une confirmation explicite « confiance non vérifiée », et afficher l'empreinte avant mémorisation. Les erreurs de clé privée et d'authentification ne doivent pas imprimer la clé, la passphrase ou le mot de passe.

### 3.9 TLS : règle centrale améliorée mais encore incomplète — P1

**Fichier :** `option/validation.go:144-194`.

**Ce qui est correctement traité :** un objet TLS désactivé mais contenant des champs est rejeté ; les protocoles qui déclarent TLS obligatoire peuvent refuser l'absence de TLS ; Reality vérifie plusieurs champs essentiels ; QUIC V2Ray refuse l'absence de TLS.

**Manques identifiés :**

- l'existence et la lisibilité des fichiers de certificat et de clé privée ne sont pas vérifiées à la validation sémantique ;
- les correspondances SNI/`server_name`, ALPN, Reality et transport ne sont pas entièrement contrôlées ;
- les combinaisons TLS/Reality incompatibles selon le protocole ne sont pas toutes couvertes ;
- `insecure` peut désactiver la vérification de certificat sans avertissement de niveau élevé dans l'UI ;
- les valeurs ALPN vides ou contradictoires ne sont pas normalisées partout ;
- la différence entre TLS absent, TLS désactivé explicitement et TLS incomplet doit être exposée à l'utilisateur dans les erreurs Android, pas seulement dans le moteur.

Une matrice par protocole doit devenir la référence unique : TLS obligatoire, TLS facultatif, Reality autorisé, certificats requis, SNI requis, transports compatibles et QUIC requis.

### 3.10 QUIC : validation de paramètres et capacité compilée incomplètes — P1

Les protocoles Hysteria, Hysteria2 et TUIC sont présents, et le transport QUIC V2Ray est contrôlé sur la nécessité de TLS. Cependant, la présence d'un protocole dans le code ne prouve pas que la capacité correspondante est disponible dans le binaire Android final.

Il manque une API de capacités indiquant au client : `quic`, `hysteria`, `hysteria2`, `tuic`, HTTP/3 et autres fonctionnalités effectivement compilées. L'interface ne doit pas afficher un protocole utilisable si le binaire chargé ne l'inclut pas.

Les limites MTU, fenêtres, débits, authentification UDP, valeurs négatives et valeurs nulles doivent être testées par protocole. Une valeur par défaut raisonnable ne doit pas masquer une valeur explicitement invalide.

### 3.11 Listeners, adresses et ports — P1

La validation actuelle se concentre sur les options de protocole et ne peut pas garantir qu'un port est disponible au moment du démarrage. Il faut distinguer : port absent, port zéro intentionnel pour un port dynamique, port fixe obligatoire, port déjà utilisé, permission insuffisante, adresse IPv4 invalide, adresse IPv6 invalide, interface inexistante et bind limité à loopback.

Le moteur ne doit pas remplacer silencieusement une adresse utilisateur par `0.0.0.0`. Lorsqu'un port dynamique est autorisé, le port réellement choisi doit être retourné à l'application. Lorsqu'un port fixe est obligatoire, zéro doit être rejeté.

### 3.12 Validation des utilisateurs et des identifiants — P1

La validation centrale vérifie déjà l'existence de plusieurs listes d'utilisateurs, les UUID et certains doublons. Il faut encore compléter et uniformiser :

- détection des doublons après normalisation lorsqu'une casse ou un espace est significatif ;
- mot de passe obligatoire et non vide pour Trojan, AnyTLS et les protocoles concernés ;
- méthodes Shadowsocks supportées par la version compilée ;
- règles `managed`, `destinations` et `users` de Shadowsocks ;
- identifiants et mots de passe TUIC ;
- paramètres d'authentification Hysteria/Hysteria2 ;
- messages d'erreur sans révéler les secrets.

## 4. Matrice de compatibilité actuelle

Cette matrice décrit la couverture visible dans le code, pas une garantie de connexion à un serveur réel.

| Protocole | Moteur | Import Android | Éditeur Android | Export Android | Sécurité/transport à revoir |
|---|---:|---:|---:|---:|---|
| VLESS | Oui | Oui | Oui | Oui | TLS/Reality, transports, SNI, UUID |
| VMess | Oui | Oui | Oui | Oui | chiffrements divergents, gRPC, TLS, `alter_id` |
| Trojan | Oui | Oui | Oui | Oui | TLS `none`, SNI/ALPN, transports |
| Shadowsocks | Oui | Oui | Non guidé | Partiel | méthodes, plugins, règles users/destinations |
| Hysteria | Oui | Partiel/non confirmé | Non | Partiel | capacités QUIC et authentification |
| Hysteria2 | Oui | Oui | Non guidé | Oui | QUIC, TLS, débit, MTU, UDP |
| TUIC | Oui | Oui | Non guidé | Oui | QUIC, TLS, identifiants, UDP |
| AnyTLS | Oui | Non visible dans l'importateur Android | Non | Non | authentification et TLS |
| ShadowTLS | Oui | Non visible comme protocole Android | Non | Non | versions 1/2/3, handshake |
| Naive | Oui | Non visible comme protocole Android | Non | Non | TLS et authentification |
| SSH | Oui, outbound | Non | Non | Non | clé d'hôte, authentification, UX |
| OpenVPN/OpenConnect/WireGuard | Oui | Non vérifié dans ce périmètre | Non vérifié | Non vérifié | ne pas annoncer dans l'UI sans intégration |

Les cellules « Non » ne signifient pas que le moteur ne supporte pas le protocole ; elles signifient que cette capacité n'est pas exposée par les fichiers Android examinés.

## 5. Tests manquants et plan de validation

### 5.1 Tests unitaires moteur

Ajouter des tests pour chaque protocole avec les catégories suivantes : configuration minimale valide, champ obligatoire absent, mauvais type, valeur nulle, port hors limites, adresse invalide, doublon, secret vide, TLS absent, TLS désactivé avec champs résiduels, TLS incomplet, Reality incomplet, transport incompatible, QUIC sans TLS, paramètres négatifs et erreur sans secret.

Ajouter spécifiquement :

- VLESS + TLS, Reality, WebSocket et gRPC ;
- VMess + TLS, WebSocket, gRPC, HTTP/2 et valeurs de chiffrement historiques ;
- Trojan + TLS, mot de passe vide, SNI incorrect et transport ;
- Shadowsocks avec chaque méthode autorisée et combinaisons `managed` ;
- ShadowTLS versions 1, 2 et 3 ;
- Hysteria/Hysteria2/TUIC avec QUIC, débit, MTU, auth et UDP ;
- SSH sans authentification, avec mot de passe, avec clé, clé invalide et clé d'hôte non correspondante.

### 5.2 Tests JVM Android

Les tests existants doivent être étendus pour couvrir :

- `.a2m` simple et chiffré ;
- expiration et code d'accès ;
- corruption et code incorrect ;
- import d'un fichier A2M avec plusieurs entrées ;
- VMess gRPC avec `serviceName` distinct du `path` ;
- VMess avec chaque chiffrement accepté par le moteur ;
- Trojan TLS obligatoire ;
- import IPv4, IPv6, port invalide et hôte vide ;
- refus des transports non supportés ;
- SSH avec mot de passe, clé privée et absence d'authentification ;
- déduplication sans exposer les identifiants dans les messages.

### 5.3 Tests GitHub Actions

Le workflow doit exécuter au minimum :

1. les tests Go avec les tags de build réellement utilisés ;
2. les tests statiques et formatage ;
3. les tests unitaires Android JVM ;
4. `Libbox.checkConfig` sur une collection de fixtures générées par l'importateur ;
5. la compilation APK sur GitHub Actions ;
6. la vérification de l'artefact APK et de sa signature ;
7. les tests de non-régression après mise à jour du sous-module Android.

Aucune conclusion de compilation ne doit être tirée d'une exécution locale.

## 6. Journaux, erreurs et sécurité

### Problèmes à revoir

- Les erreurs doivent inclure le protocole, le chemin du champ, la catégorie et l'action corrective.
- Les mots de passe, tokens, UUID sensibles, clés privées, passphrases et payloads complets ne doivent jamais être écrits dans les logs.
- Les erreurs de parsing doivent être séparées des erreurs de validation du moteur.
- Les erreurs TLS doivent être séparées de DNS, réseau, authentification et transport.
- `allowInsecure=true` doit générer un avertissement visible et persistant dans l'interface.
- Les erreurs SSH ne doivent pas révéler les clés distantes ou les secrets.
- Les liens copiés dans le presse-papiers et les exports doivent être signalés comme sensibles.

### Format recommandé

```text
category=configuration
protocol=VMess
field=transport.service_name
reason=missing required gRPC service name
expected=non-empty service_name for this server
secret_redacted=true
```

L'interface peut traduire ce format, mais le moteur doit fournir une structure stable plutôt qu'un texte impossible à classifier.

## 7. Compatibilité et migrations

Les anciennes configurations valides doivent rester lisibles. Toute évolution du schéma doit :

- accepter explicitement les champs historiques encore supportés ;
- produire un avertissement pour une syntaxe ambiguë ;
- refuser uniquement une configuration qui peut provoquer un fonctionnement incorrect ou dangereux ;
- conserver les champs inconnus lorsque la couche les transporte sans les interpréter ;
- fournir une migration versionnée et testée ;
- ne jamais remplacer silencieusement la configuration originale.

La version 1 `.a2m` doit rester importable, mais l'application doit avertir qu'elle n'est pas chiffrée. La version 2 doit être identifiée clairement et refuser les champs cryptographiques incomplets.

## 8. Feuille de route recommandée

### P0 — avant publication d'une nouvelle version

1. Décider la politique Trojan et interdire les profils incohérents.
2. Aligner la liste VMess entre moteur, importateur et éditeur.
3. Corriger le champ gRPC VMess `service_name`.
4. Ajouter `.a2m` version 2 avec code, expiration et chiffrement authentifié.
5. Ajouter les tests Android d'expiration, code incorrect, VMess et Trojan.
6. Ajouter une validation SSH minimale si SSH est affiché dans l'application.
7. Vérifier que les logs et messages ne contiennent aucun secret.

### P1 — fiabilisation moteur/interface

1. Publier les capacités réellement compilées vers Android.
2. Compléter la matrice TLS/Reality/ALPN/SNI/transport.
3. Valider les listeners, adresses, ports et erreurs de bind.
4. Ajouter l'éditeur SSH avec clé d'hôte et authentification sécurisée.
5. Distinguer configuration, réseau, DNS, TLS et authentification dans les erreurs.
6. Ajouter des fixtures de compatibilité et exécuter `Libbox.checkConfig` dans CI.

### P2 — qualité long terme

1. Ajouter migrations de schéma et conservation des champs historiques.
2. Ajouter tests de propriété/fuzzing sur les importateurs et `.a2m`.
3. Ajouter une matrice automatique protocole × sécurité × transport.
4. Documenter les limites de chaque protocole dans l'application.
5. Ajouter une politique de rotation et de révocation des exports protégés si un serveur central est introduit.

## 9. Critères d'acceptation finale

La mission pourra être déclarée terminée lorsque :

- un export `.a2m` protégé nécessite réellement un code ;
- un fichier expiré est refusé avant import avec un message dédié ;
- le mode protégé ne révèle pas les configurations sans le code ;
- la version 1 reste importable avec avertissement ;
- SSH est soit intégré de bout en bout, soit explicitement masqué de l'UI ;
- VMess gRPC conserve son vrai nom de service ;
- aucune valeur VMess proposée par Android n'est rejetée par le moteur sans message ;
- Trojan suit une seule politique TLS dans URI, éditeur, moteur et tests ;
- chaque protocole affiché par Android correspond à une capacité compilée disponible ;
- les tests Go et Android passent sur GitHub Actions ;
- l'APK est produit et son artefact vérifié sur GitHub Actions ;
- les journaux ne contiennent aucun secret ;
- les erreurs distinguent configuration, TLS, authentification, DNS, transport et réseau ;
- les anciennes configurations valides sont couvertes par des tests de non-régression.

## 10. Consignes pour l'IA qui examinera ce document

L'IA chargée de la suite doit :

1. vérifier chaque constat dans le fichier indiqué avant de le considérer comme vrai ;
2. ne pas confondre protocole présent dans le moteur et protocole exposé dans Android ;
3. ne pas considérer Base64URL ou GZIP comme un chiffrement ;
4. ne pas déclarer une compatibilité sur la seule base d'un parseur ;
5. valider les configurations finales avec le même binaire et les mêmes tags que GitHub Actions ;
6. produire un test de non-régression pour chaque correction ;
7. mesurer séparément sécurité, compatibilité, ergonomie et fonctionnement réseau ;
8. indiquer clairement les points confirmés par code, ceux confirmés par CI et ceux nécessitant un serveur réel ou un appareil Android ;
9. ne jamais publier un résultat de compilation sans lien vers le workflow et l'artefact vérifiés ;
10. conserver la contrainte : aucune compilation locale.

## 11. Limites de cet audit

Cet audit statique ne prouve pas qu'une connexion réseau réelle fonctionne ou échoue. Les problèmes de DNS, de certificat distant, de pare-feu, de MTU, de serveur, de NAT, de réseau mobile et de permissions Android doivent être reproduits dans des tests contrôlés.

Le code des sous-modules Apple et desktop n'a pas été analysé fonctionnellement. Aucune nouvelle version macOS ou Windows n'est demandée ni proposée.

La prochaine étape technique recommandée est de traiter les points P0 par petites séries, de pousser chaque série sur `testing`, puis de laisser GitHub Actions exécuter les tests et la compilation Android avant toute publication stable.
