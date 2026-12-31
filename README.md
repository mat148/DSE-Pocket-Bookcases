# Pocket Bookcases 4.0.0-alpha.4

Craft a portable bookcase with 48 storage slots. Place it in the Pocket Dimension, name it and pick it up again with everything inside. Requires **Conquest of the Wizardlands**.

[Download Pocket Bookcases](https://github.com/mat148/DSE-Pocket-Bookcases/releases/tag/v4.0.0-alpha.4) · [Download DSE 0.40.0-alpha.12](https://github.com/mat148/DSE/releases/tag/v0.40.0-alpha.12)

> **Experimental save support.** Pause Steam Cloud and test on a separate profile with copied saves. Back up the entire Dredmor profile, Mods and DSE Data together. DSE can update recipes across supported saves before you select a character. Creating a new character in your usual profile does not isolate your existing saves.

## Install and launch

1. [Set up DSE](https://github.com/mat148/DSE/blob/main/docs/PLAYERS.md) and close Dredmor. Under **Assets** on the mod release page, download `Pocket-Bookcases-4.0.0-alpha.4.zip`. Leave it zipped.
2. In DSE choose **Add ZIP**, review **Details** and enable **Pocket Bookcases**. One ZIP includes the item, recipe, artwork and Lua script. There is no separate entry to enable in Dredmor’s mod launcher.
3. Choose **Launch game** in DSE every time. Wait for the backup check before loading a character. DSE connects automatically. Starting through Steam and clicking **Connect** later skips the item and recipe.

## Craft and place

Open **Crafting** and select the smithing anvil. Carry the smithing kit, **one Iron Ingot** and **one Hefty Stick**. Leave a free inventory slot for the bookcase. No Smithing skill points are required.

In the Pocket Dimension, click the bookcase in your backpack and then an empty adjacent tile. Leave the arrival square free. Placement costs a turn. If you changed the Wait binding, use your Wait key to confirm placement.

## Use a bookcase

| Action | How |
| --- | --- |
| Open or move a window | Click a placed bookcase. Drag its title bar. You can open several cases. Close with the gold X or Esc. |
| Store or withdraw | Press **I** for your backpack. Click a stack in the backpack or hotbar, then an empty bookcase slot. Reverse the clicks to withdraw. |
| Inspect | Hover over a stored item with an empty hand. Hover over a placed or carried case to see its name. Use the default 1× interface. |
| Rename or sort | Choose **Rename**, type up to 11 ASCII characters excluding `#`, then press Enter. **Sort** orders stacks by name. |
| Move a case | With an empty hand, choose **Pick up**. Put the case in your bag or place it on another free adjacent tile. Cases cannot go inside other cases. |

Pickup and transfers cost turns. Names and contents persist. Window positions and slot order can reset.

## Save, update or remove

Save while connected, wait for **Mod data saved**, then quit Dredmor before closing DSE. If the game or DSE exits unexpectedly, [check recovery](https://github.com/mat148/DSE/blob/main/docs/PLAYERS.md#recover-a-save) before saving again.

- **Recipe missing?** Close Dredmor, confirm the mod is enabled and use **Launch game**. Check the anvil tab and crafting filters. If migration stops, keep the original packages and follow the [campaign guide](https://github.com/mat148/DSE/blob/main/docs/CAMPAIGNS.md).
- **Updating?** Back up first. With the game closed and monitoring stopped, use the icon beside the mod version. Review the update and enable the mod again. Alpha.4 has the same recipe and gameplay files as alpha.3.
- **Removing?** Empty your cases first. Even an empty case can keep a save dependent on the mod. Dropping it or moving it to another floor does not remove that dependency. Disable the mod, keep its ZIP installed and choose **Launch game**. If DSE blocks removal, re-enable the original package. Read the [removal guide](https://github.com/mat148/DSE/blob/main/docs/CAMPAIGNS.md#removing-native-mods) before deleting any files.

For source builds, see [BUILD.md](BUILD.md).

## License

Original code and documentation are available under the [MIT License](LICENSE). Keep the copyright and license notice with copies or substantial portions of the software. Artwork is excluded from this grant. Confirm permission before redistributing it. Dungeons of Dredmor and third-party materials remain subject to their own terms.
