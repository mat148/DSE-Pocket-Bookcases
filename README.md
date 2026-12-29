# Pocket Bookcases 3.5.4

Pocket Bookcases is a personal gameplay mod by mat148 for Dungeons of Dredmor. Craft a 48-slot bookcase, place it in the Pocket Dimension and rename it to organize your items. Pick it up and move it without emptying it.

## Getting started

Use DSE 0.38 alpha and the companion Dredmor ZIP. Use a disposable character for this alpha.

Install Pocket-Bookcases-3.5.4.zip with Add ZIP in DSE.
Manual setup is experimental. Avoid command-line character creation.
It can omit the native mod from the save and prevent reloading.

1. Copy the separate PocketBookcases.zip to Documents/Gaslamp Games/Dungeons
   of Dredmor/mods. Leave the ZIP intact. Enable Pocket Bookcases in
   Dredmor's mod launcher before creating a new test character. Enable
   Pocket Bookcases in DSE too. Use Conquest of the Wizardlands and 1x UI.
2. At the Smithing anvil, combine one Iron Ingot and one Hefty Stick.
   Leave a free inventory slot. The new companion uses the slotless sleeve
   type to keep cases separate. DSE shows Storage without a star rating.
3. Drop a Bookcase on an empty adjacent tile in the Pocket Dimension.
   Click a clear adjacent square with the case in hand. The arrival
   square is reserved. Placement costs one turn with default controls.
   If Wait is rebound, use your Wait key to confirm.
   Click each case to open its own 48 slots. Sort orders stacks by name.
   Hover on the floor or in the default 1x backpack to see the name.
   Hover over a stored item with an empty hand for its inventory tooltip.
   Drag the title bar to move the window. Use the gold X or Esc to close.
   Rename and Pick up sit on the left. Sort sits on the right.
4. Press I to open your regular backpack. Click a stack there or on the
   hotbar, then click an empty case slot. Reverse those clicks to withdraw.
   Use Rename and press Enter to save up to 11 ASCII characters except #.
5. With an empty hand, click Pick up. Put the loaded case in your bag
   or drop it on a new adjacent tile. No nested cases.
   Placement, pickup and transfers cost turns. The contents and name
   persist. Slot order and window position can reset.
6. Use a disposable save. Keep both mods enabled. Empty all cases before
   removing DSE. Avoid selling or destroying a loaded case.

Equipped items, merchandise and items DSE cannot identify are unavailable. Store whole stacks. The game saves contents with the Pocket Dimension. A placed case blocks walking while DSE is active. Pick it up to clear the square.

## Verify storage before relying on it

Give two cases different names. Move one inexpensive stack into each. Record the names, counts and locations. Move one loaded case to your backpack, save while connected and wait for confirmation. Restart with both packages enabled. Place the carried case again and verify both stacks. Repeat with a transfer between the cases and check the total before and after reloading.

| Symptom | First check |
| --- | --- |
| Recipe missing | Confirm the native ZIP is enabled in Dredmor, check the Smithing anvil and use the correct character |
| Case stays an item | Check the Pocket Dimension, adjacent empty ground, reserved arrival tile and DSE connection |
| Transfer refused | Empty the cursor, check the destination and confirm the item is eligible |
| Missing contents or inconsistent storage | Stop transfers. Preserve the entire slot and DSE Data. Check the matching recovery archive before saving again |

## Updating and removing

Keep the native package associated with existing modded saves. Before changing either package, back up the slot and DSE Data together. Empty every case before disabling storage. If the game requires the native package to reload, keep it enabled or restore a complete pre-mod save. Do not merge individual level files or checkpoints. See [save recovery](https://github.com/mat148/DSE/blob/main/docs/START%20HERE.txt).

## How the two parts fit

The [Lua entry point](main.lua) requests storage.bookcase and registers Bookcase with DSE. The [item definition](native/mod/itemDB.xml) and [recipe](native/mod/craftDB.xml) belong to the game. DSE supplies the interactive window, transfers and placement behavior. Keep the registered name and native item definition consistent.

## Package from source

Use [DSE 0.38 alpha](https://github.com/mat148/DSE) with an independent backup and a disposable character. From this repository's root, create a ZIP with the following files at its top level. Use a fresh output file to avoid retaining old entries.

**Windows PowerShell**

```powershell
Compress-Archive -Path dse.json, main.lua, README.md -DestinationPath Pocket-Bookcases-3.5.4.zip
```

**macOS or Linux**

```sh
zip -X Pocket-Bookcases-3.5.4.zip dse.json main.lua README.md
```

In DSE select **Add ZIP**, choose `Pocket-Bookcases-3.5.4.zip`, inspect **Details** and enable the package. Start monitoring at the main menu. To work from source instead, copy those same files into `Mods/pocket-bookcases` and refresh. Keep just one installation per ID.

### Native companion required

Build the second ZIP from inside native so mod and items are at its root. Keep the two ZIPs separate. Dredmor reads PocketBookcases.zip. DSE reads Pocket-Bookcases-3.5.4.zip.

**Windows PowerShell**

```powershell
Push-Location native
Compress-Archive -Path mod, items -DestinationPath ../PocketBookcases.zip
Pop-Location
```

**macOS or Linux**

```sh
(cd native && zip -X ../PocketBookcases.zip mod/mod.xml mod/itemDB.xml mod/craftDB.xml items/dse_bookcase.png)
```

On CrossOver use the Windows Documents path inside the Steam bottle. Enable the native companion before creating the character.

## Contributing

Keep changes scoped to this mod. Explain any new permission in your pull request. Test a fresh installation and a save/reload cycle. Report the DSE and game versions, DLC, platform and observed behavior. Keep personal data and game files out of the repository. For problems shared by multiple mods, see the [DSE contribution guide](https://github.com/mat148/DSE/blob/main/CONTRIBUTING.md).
