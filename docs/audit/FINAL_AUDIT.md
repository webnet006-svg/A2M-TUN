# A2M-TUN — Audit final de l'état vérifiable

Date : 23 décembre 2026  
Branche : `testing`  
Dépôt : `webnet006-svg/A2M-TUN`  
Compilation locale : aucune

## Résumé

Le dépôt est propre et les dernières modifications Android ont été poussées sur
`testing`. Les contrôles GitHub Actions du commit `64a8b99c` sont réussis. La
refonte visuelle Connexion/Serveurs est intégrée sans modification du moteur VPN,
des protocoles ou des ViewModels.

Cela ne constitue pas une preuve de connexion avec un serveur réel ni une
validation sur appareil Android. Ces points restent explicitement séparés ci-
dessous. Un release stable ne doit pas être présenté comme validant ces deux
catégories tant qu'elles n'ont pas été testées.

## Constats classés

| Constat | Statut | Preuve ou limite |
|---|---|---|
| Validation sémantique moteur | CONFIRMÉ CORRIGÉ | Règles présentes dans `option/validation.go` et couvertes par les tests Go précédents. |
| DNS/AdBlock et replis de configuration | CONFIRMÉ CORRIGÉ | Décorations séparées, validation avant démarrage et replis bornés. |
| AdBlock par défaut pour une nouvelle installation | CONFIRMÉ CORRIGÉ | Le choix existant d'un utilisateur est conservé. |
| Journalisation des crashs et rattachement des logs bornés | CONFIRMÉ CORRIGÉ | Gestionnaire de crash Android et journaux masqués. |
| Export des journaux texte | CONFIRMÉ CORRIGÉ | Fonction d'export présente dans l'écran journal/crash. |
| VMess `serviceName` gRPC | CONFIRMÉ CORRIGÉ | Le nom de service est conservé séparément du chemin WebSocket. |
| Trojan et exigence TLS de l'éditeur | CONFIRMÉ CORRIGÉ | Validation et génération cohérentes dans les couches Android concernées. |
| SSH Android | CONFIRMÉ CORRIGÉ | Import, éditeur, génération et export `.a2m` présents ; la clé privée n'est pas mise dans les liens. |
| Hysteria2/TUIC/Shadowsocks | CONFIRMÉ CORRIGÉ | Importation, validations et normalisations ajoutées ; aucune connexion réelle déduite de ces tests. |
| Refonte UI Connexion/Serveurs | VALIDÉ PAR CI | Commit `64a8b99c`, compilation Android réussie. |
| Tests Go, lint et sécurité | VALIDÉ PAR CI | Workflows `Test`, `Lint` et `Security` réussis sur `64a8b99c`. |
| APK Android | VALIDÉ PAR CI | Jobs `other` et `other-legacy` réussis dans le workflow Build. |
| Bibliothèque Libbox Android arm64 | VALIDÉ PAR CI | Artefact `libbox-android-arm64` produit. |
| Connexion VMess avec serveur réel | NON RÉSOLU | Aucun serveur de test ni appareil fourni dans cette session. |
| Connexion Trojan avec serveur réel | NON RÉSOLU | Aucun serveur de test ni appareil fourni dans cette session. |
| Connexion SSH, Hysteria2, TUIC et Shadowsocks réelles | NON RÉSOLU | Les tests de parsing/configuration ne remplacent pas un test réseau. |
| Crash DNS/AdBlock sur appareil | NON RÉSOLU | La cause résiduelle doit être reproduite avec les logs exportés d'un appareil. |
| Performance, fluidité et fuite DNS sur réseau mobile | NON RÉSOLU | Nécessite des mesures sur appareil et plusieurs réseaux. |
| Ports dynamiques et erreurs de bind réelles | NON RÉSOLU | Impossible à prouver sans exécuter le listener dans l'environnement cible. |

## Fichiers et commits principaux

- Moteur : validation sémantique, TLS/Reality/QUIC et corrections protocolaires
  dans les commits précédents listés dans `REMEDIATION_BASELINE.md`.
- Android : importateurs, éditeur, DNS, journalisation, IP Finder et intégration
  des protocoles dans le sous-module `clients/android`.
- Android UI : `A2MDesignComponents.kt`, `A2MTUNHomeScreen.kt`,
  `A2MServersScreen.kt`, `A2MTheme.kt` et `A2MThemeCatalog.kt`.
- Documentation : `docs/audit/REMEDIATION_BASELINE.md` et ce rapport.
- Commit UI principal : `64a8b99c` ; commit Android correspondant : `7eb9e84`.

## Validation GitHub Actions

Pour `64a8b99c7be8790c33047976748a5a2f7e2e771b` :

- [Test — réussi](https://github.com/webnet006-svg/A2M-TUN/actions/runs/51289914808)
- [Lint — réussi](https://github.com/webnet006-svg/A2M-TUN/actions/runs/51289915054)
- [Security — réussi](https://github.com/webnet006-svg/A2M-TUN/actions/runs/51289914967)
- [Build — réussi](https://github.com/webnet006-svg/A2M-TUN/actions/runs/51289915273)

Artefacts confirmés par l'API GitHub :

- `libbox-android-arm64`
- `binary-android-apks-other`
- `binary-android-apks-other-legacy`

Les jobs Linux, Windows, Apple et Darwin étaient `skipped` par le profil de
compilation rapide. Leur code n'a pas été supprimé.

## Vérification finale et suite obligatoire

La prochaine validation utile doit être effectuée sur un appareil Android avec
des serveurs de test contrôlés : VLESS, VMess, Trojan, Shadowsocks, Hysteria2,
TUIC et SSH. Pour chaque protocole, il faut conserver le journal exporté,
confirmer le trafic réel, vérifier DNS/IPv4/IPv6 et comparer l'erreur affichée
en cas d'arrêt.

Tant que cette étape n'est pas réalisée, le projet peut être considéré comme
**validé par CI**, mais pas comme **validé sur appareil** ou **validé avec serveur
réel**.
