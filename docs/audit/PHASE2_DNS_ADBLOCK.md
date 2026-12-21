# Phase 2 — DNS et AdBlock

Date : 21 décembre 2026  
Branche : `testing`  
Commit : `5c691c1b`

## Problème confirmé

Le démarrage et le rechargement ne prévoyaient qu’un repli sans AdBlock. Si le
DNS personnalisé était la décoration invalide, l’application conservait cette
décoration et pouvait échouer lors de `Libbox.checkConfig` ou du rechargement
du service. Les deux options facultatives n’étaient donc pas isolées.

## Correction

- Le DNS personnalisé possède maintenant un interrupteur indépendant dans la
  génération de la configuration effective.
- Le service essaie les replis dans cet ordre : retirer AdBlock, retirer le DNS
  personnalisé, puis retirer les deux options.
- Chaque candidat est validé par `Libbox.checkConfig` avant d’être démarré.
- Le repli le moins destructif est utilisé et un avertissement explicite est
  envoyé à l’interface.
- Le même comportement est appliqué au démarrage et au rechargement.
- Les secrets et le contenu complet des profils ne sont pas ajoutés aux logs.

## Tests ajoutés

`A2MConfigDecorationsTest.decorateKeepsDnsAndAdBlockIndependent` vérifie que
chaque décoration peut être activée ou désactivée sans modifier l’autre.

## Validation GitHub Actions

- Test : [run 50854800260](https://github.com/webnet006-svg/A2M-TUN/actions/runs/50854800260) — réussi.
- Lint : [run 50854800288](https://github.com/webnet006-svg/A2M-TUN/actions/runs/50854800288) — réussi.
- Security : [run 50854800357](https://github.com/webnet006-svg/A2M-TUN/actions/runs/50854800357) — réussi.
- Build : [run 50854800414](https://github.com/webnet006-svg/A2M-TUN/actions/runs/50854800414) — réussi.

Artefacts Android produits :

- `binary-android-apks-other`
- `binary-android-apks-other-legacy`
- bibliothèques Libbox Android arm64, amd64, arm et 386

## Limites restantes

Cette correction sécurise le repli de configuration, mais ne constitue pas un
test de connexion avec un serveur DNS réel ni un test anti-fuite sur appareil.
Les protocoles VMess, Trojan et les autres protocoles signalés comme
non-fonctionnels doivent encore être vérifiés avec des configurations et des
serveurs de test réels.
