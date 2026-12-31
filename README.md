# FanKai Metadata pour Silo

[English documentation](README.en.md)

Ce plugin communautaire utilise les métadonnées publiques du catalogue FanKai pour les séries, les saisons et les épisodes. Il fournit aussi les illustrations et le portrait vertical des Kaïeurs. Chaque édition garde son identifiant et sa numérotation FanKai. Pour One Piece, Kaï et Yabai restent deux séries distinctes et les cinq films officiels figurent dans la saison 0 de Yabai.

## Installer et mettre à jour

1. Dans Silo, ouvrez **Administration → Intégrations → Plugins**, puis ajoutez un dépôt avec cette URL de catalogue.

   ```text
   https://github.com/Brainwasher06/silo-plugin-fankai/releases/download/silo-catalog/index.json
   ```

2. Dans le catalogue, installez **FanKai Metadata**. Les prochaines versions seront proposées depuis le même dépôt. Les [versions GitHub](https://github.com/Brainwasher06/silo-plugin-fankai/releases) proposent aussi les binaires pour une importation manuelle.
3. Dans une bibliothèque dédiée, gardez **FanKai** comme seul fournisseur de métadonnées pour **Série**, **Saison** et **Épisode**. Désactivez les métadonnées locales, TVDB et TMDB dans cette bibliothèque. Gardez les fournisseurs habituels dans la bibliothèque des versions originales.
4. Utilisez le titre complet du catalogue FanKai comme nom de dossier, avec l’édition et l’année entre parenthèses, par exemple `Hunter x Hunter Kaï (2011)`. L’année aide Silo 0.24.1 à accepter un résultat FanKai lors d’un scan automatique. Nommez les épisodes avec leur numéro FanKai, par exemple `One Piece Yabai - S08E68.mkv`. Placez les cinq films de One Piece dans le dossier Yabai et numérotez-les de `S00E01` à `S00E05` dans l’ordre FanKai.

Si Silo a déjà associé une fiche à la série d’origine, ouvrez la fiche depuis la bibliothèque FanKai et relancez son identification avec le titre complet de l’édition FanKai. Pour actualiser ensuite la fiche, choisissez l’actualisation rapide. L’actualisation complète détache les fichiers avant de les rescanner et peut recréer une fiche provisoire.

Le plugin propose les illustrations FanKai et utilise le fond FanKai comme miniature de série si aucune miniature dédiée n’est fournie. Silo conserve les images que vous avez verrouillées.

### Rattacher une installation importée manuellement

Dans Silo 0.24.1, une installation faite depuis un fichier reçoit les mises à jour du catalogue après son rattachement au dépôt. Ajoutez le dépôt, puis faites un `POST /api/v2/admin/plugins/installations` avec l’identifiant du dépôt (`repository_id`), `plugin_id: "fankai.metadata"` et la `version` affichée dans le catalogue. Cette opération remplace l’installation sur place et conserve son identifiant et ses réglages de bibliothèque.

## Compatibilité

Le plugin a été testé avec Silo 0.24.1. Les binaires sont disponibles pour Linux x86-64 et macOS Apple Silicon. Le catalogue est publié par ce projet et fournit la somme SHA-256 de chaque binaire.

Silo 0.24.1 enregistre les titres d’arc dans les métadonnées des saisons. Son sélecteur web affiche les libellés génériques des saisons.

## Développement

```sh
go test ./...
go vet ./...
```

Chaque tag `vX.Y.Z` doit correspondre à la version de `manifest.json`. GitHub Actions compile les binaires, publie la version et actualise l’index du catalogue. On peut préparer les mêmes fichiers localement avec `scripts/build-release.sh vX.Y.Z Brainwasher06/silo-plugin-fankai`.

## À propos du projet

J’ai vibecodé ce plugin en indépendant et je ne suis pas affilié à FanKai. Si l’équipe FanKai propose un jour sa propre solution pour Silo, je lui laisserai volontiers la place.

Les métadonnées et les visuels FanKai restent la propriété de leurs ayants droit.
