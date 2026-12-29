# Build the DSE package

Run `go run package.go` from this checkout. The builder creates `Pocket-Bookcases-4.0.0-alpha.4.zip` and prints its SHA-256 for distribution. DSE reviews the package contents when you enable it. Editing the recipe or art requires a new mod package and a fresh test profile if saves exist.

Follow the [campaign guide](https://github.com/mat148/DSE/blob/main/docs/CAMPAIGNS.md). The recipe lives in content/mod/craftDB.xml. The item and icon are defined by content/mod/itemDB.xml. The Lua registration selects the panel from content/ui and a sprite from the player's installation.
