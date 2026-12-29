# Pocket Bookcases 4.0.0-alpha.3

This mod supplies the item, anvil recipe, artwork and Lua registration in one DSE ZIP. It uses the generic storage API in DSE 0.39.0-alpha.2 or later. Use a new disposable character in the prepared CrossOver profile. Keep Steam campaigns separate.

**Offline development preview only.** Requires Conquest of the Wizardlands and a [prepared CrossOver Content test profile](https://github.com/mat148/DSE/blob/main/docs/PLAYTEST-039.md). A normal Steam launch cannot load this recipe. Back up saves and DSE Data together. Keep the exact package with its saves. Full transfer and recovery testing on this content path remains pending.

## Get the mod

In the isolated profile only, use **Add ZIP** with the [built package](BUILD.md). Inspect **Details** before enabling. Use the refresh icon to check the public repository. Version checks include prereleases. Keep the old ZIP before updating manually.

See [DSE safety and reporting](https://github.com/mat148/DSE/blob/main/SECURITY.md).

1. With DSE closed, run `open ~/Applications/DSE.app --args --content-preview` from Terminal. Add the ZIP, enable it and click **Launch game**. Choose **Start DSE** at the main menu. Create a fresh character. Keep the same content enabled when reloading. No Dredmor mod launcher entry is required.

2. At the Smithing anvil, combine one Iron Ingot and one Hefty Stick.
   Leave a free inventory slot. The item uses the slotless sleeve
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

Keep this save isolated. Save while DSE is connected and wait for confirmation before stopping DSE.

## License

Original code and documentation are available under the [MIT License](LICENSE). Keep the copyright and license notice with copies or substantial portions of the software. Artwork is excluded from this grant. Confirm permission before redistributing it. Dungeons of Dredmor and third-party materials remain subject to their own terms.
