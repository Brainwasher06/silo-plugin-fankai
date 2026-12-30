# FanKai Metadata pour Silo

[English documentation](README.en.md)

Ce plugin communautaire utilise les métadonnées publiques de FanKai pour **One Piece Kaï** et **One Piece Yabai**. Les deux éditions restent des séries distinctes et conservent leur numérotation FanKai. La saison 0 de Yabai contient les cinq films officiels. Le plugin fournit aussi les illustrations et le portrait vertical des Kaïeurs.

## Installer et mettre à jour

1. Dans Silo, ouvrez **Administration → Intégrations → Plugins**, puis ajoutez un dépôt avec cette URL de catalogue.

   ```text
   https://github.com/Brainwasher06/silo-plugin-fankai/releases/download/silo-catalog/index.json
   ```

2. Dans le catalogue, installez **FanKai Metadata**. Les prochaines versions seront proposées depuis le même dépôt. Les [versions GitHub](https://github.com/Brainwasher06/silo-plugin-fankai/releases) proposent aussi les binaires pour une importation manuelle.
3. Dans une bibliothèque dédiée, activez **FanKai** pour les fournisseurs de métadonnées **Série**, **Saison** et **Épisode**. Désactivez la lecture des NFO dans cette bibliothèque si vous souhaitez utiliser exclusivement les métadonnées du plugin.
4. Utilisez deux dossiers distincts, `One Piece Kaï` et `One Piece Yabai`. Nommez les épisodes avec leur numéro FanKai, par exemple `One Piece Yabai - S08E68.mkv`. Placez les cinq films dans le dossier Yabai et numérotez-les de `S00E01` à `S00E05` dans l’ordre FanKai.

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

Ce plugin est un projet indépendant. Les métadonnées et les visuels FanKai restent la propriété de leurs ayants droit.
