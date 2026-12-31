# FanKai Metadata for Silo

[Documentation en français](README.md)

This community plugin uses the public FanKai catalog for series, season, and episode metadata. It also supplies artwork and a portrait-format image for the credited FanKai editors. Each edition keeps its own FanKai ID and episode numbering. One Piece Kaï and Yabai remain separate shows, with the five official films in Yabai’s season 0.

## Install and update

1. In Silo, open **Administration → Integrations → Plugins** and add a repository with this catalog URL.

   ```text
   https://github.com/Brainwasher06/silo-plugin-fankai/releases/download/silo-catalog/index.json
   ```

2. Install **FanKai Metadata** from the catalog. Future versions will appear in the same repository. You can also import the binaries manually from [GitHub Releases](https://github.com/Brainwasher06/silo-plugin-fankai/releases).
3. In a dedicated library, keep **FanKai** as the only metadata provider for **Series**, **Season**, and **Episode**. Turn off local metadata, TVDB, and TMDB in this library. Keep the usual providers in the library for the original versions.
4. Name folders after their full FanKai catalog titles, including the edition and year in parentheses, as in `Hunter x Hunter Kaï (2011)`. The year helps Silo 0.24.1 accept a FanKai result during automatic scanning. Follow FanKai numbering in episode filenames, for example `One Piece Yabai - S08E68.mkv`. Put the five One Piece films in the Yabai folder and number them `S00E01` through `S00E05` in FanKai order.

If Silo already matched an item to the original series, open it from the FanKai library and identify it again using the full title of the FanKai edition. Use Quick Refresh for later updates. Complete Refresh clears file links before rescanning and can create a provisional entry.

The plugin supplies FanKai artwork and uses the FanKai backdrop as the series thumbnail when there is no dedicated thumbnail. Silo preserves artwork you have locked.

### Link a manually imported installation

On Silo 0.24.1, a plugin imported from a file receives catalog updates once linked to the repository. Add the repository, then send a `POST /api/v2/admin/plugins/installations` request with the repository ID (`repository_id`), `plugin_id: "fankai.metadata"`, and the `version` shown in the catalog. This replaces the plugin in place and preserves its installation ID and library settings.

## Compatibility

The plugin was tested with Silo 0.24.1. Release binaries target Linux x86-64 and macOS Apple Silicon. This project publishes the catalog with a SHA-256 checksum for each binary.

Silo 0.24.1 stores arc titles in season metadata. Its web season picker still shows generic season labels.

## Development

```sh
go test ./...
go vet ./...
```

Each `vX.Y.Z` tag must match the version in `manifest.json`. GitHub Actions builds the binaries, publishes the release, and updates the catalog index. To build the same files locally, run `scripts/build-release.sh vX.Y.Z Brainwasher06/silo-plugin-fankai`.

## About this project

I vibe-coded this plugin as an independent project and have no affiliation with FanKai. If the FanKai team releases its own solution for Silo, I’ll gladly step aside.

FanKai metadata and artwork belong to their respective rights holders.
