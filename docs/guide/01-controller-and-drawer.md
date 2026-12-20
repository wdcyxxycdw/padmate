# The controller picture and the key drawer

[中文](01-controller-and-drawer.zh-CN.md)

The “Mapping” page is the main page of padmate.

## The controller picture

The middle of the page shows a front-facing 3D controller. Each key has a tag beside it.

When several controllers are connected, use **Switch controller** in the top bar to choose which one to display. When a selected Bluetooth Joy-Con 2 joins or leaves a pair, the model follows the new layout.

- The tag says what the key does. A key that is not set yet says “Not set”, and a key handled by a script says “Handled by a script”. See [Scripts](08-scripts.md).
- Click a tag to open the settings of that key.
- The tag of a stick has two cells: “Move” above for pushing the stick, “Press” below for pressing it down.
- The tags follow the connected controller and only cover the keys it has. Key names and icons are what the controller prints; the table below shows the shape of each.
- The row below the controller holds the extra keys: the Share button of an Xbox Series controller, the Mute button of a DualSense, the Capture button of a Switch controller, and the back and Fn buttons of an Elite or DualSense Edge. A controller without them has no such row. The Capture and C keys of a Joy-Con are not in this row; their tags are at the sides of the controller.
- The Touch tag at the top middle of a DualShock 4 or DualSense is the press of the touchpad. padmate only reads the press, not where your finger is.
- A single Joy-Con is always shown upright, as you hold it in one hand; there is no sideways mode. The left one has the arrow keys, a stick, L, ZL, −, Capture, SL and SR. The right one has the four face keys (printed B, A, Y and X), a stick, R, ZR, +, SL and SR, and a Joy-Con 2 also has C. On the picture, each side has one tag for a shoulder key (L on the outer side, ZL on the side of the rail; the right one is the mirror image), and the tag of the stick is on the side of the rail, between SL and SR. The Xbox, PS and Home buttons cannot be mapped. Settings on keys that a single Joy-Con does not have stay in the profile but never apply; set them again on the keys the picture shows.
- When a left and a right Joy-Con are connected at the same time, they become one full controller by themselves, with no setting, and the picture shows the pair. The pair has no tags for SL and SR: you cannot press them while the two Joy-Cons are joined. (Only the picture leaves them out; if a profile already has settings on them, they stay as they were.) When only one of them is left, it is a single Joy-Con again. A pair and a single Joy-Con have separate function keys, feedback and emergency pause settings.
- A Joy-Con 2 (the Switch 2 Joy-Con) is connected as described in [Joy-Con 2](15-joycon-2.md). Its keys are the same as a Joy-Con's, the right one has an extra C key, and a left and a right Joy-Con 2 also become one full controller by themselves (they never mix with the Switch 1 Joy-Cons). The picture shows the Joy-Con 2 with its own model, and the Switch 1 Joy-Cons keep theirs. The Joy-Con 2 model has no SL, SR, ZL or ZR to point at, so their tags point at fixed places on the rail and the shoulder. The C key is tagged C.

## Controllers

padmate supports Xbox, PlayStation, Switch Pro and Joy-Con controllers (Joy-Con 2 included). Other controllers usually work too; when one is not recognised as a gamepad, build a mapping for it with the [mapping wizard](11-mapping-wizard.md).

| Controller | Shape on the picture | Example key names |
|---|---|---|
| Xbox 360, Xbox One, Xbox Series | Xbox | A B X Y, LB, RB, LT, RT, View, Menu (Back and Start on an Xbox 360) |
| PS5 controller (DualSense, DualSense Edge) | DualSense | × ○ □ △, L1, R1, L2, R2, Create, Options |
| PS4 controller (DualShock 4), PS3 controller | DualShock 4 | × ○ □ △, L1, R1, L2, R2, Share, Options (Select and Start on a PS3) |
| Switch Pro controller | Xbox | B A Y X, L, R, ZL, ZR, −, + |
| A single Joy-Con | Joy-Con, upright | The left one L, ZL, −; the right one B A Y X, R, ZR, + |
| A left and a right Joy-Con connected as one controller | A pair of Joy-Cons | B A Y X, L, R, ZL, ZR, −, + |
| Joy-Con 2 | The model of the Switch 2 Joy-Con, otherwise as a Joy-Con | As a Joy-Con |
| All other controllers | Xbox | S E W N, L, R, LT, RT, Back, Start |

## The key drawer

Click a tag and the key's settings open on the right. From top to bottom:

1. The title is the name of the key, as printed on the controller.
2. “Function”: the text shown on the tag. When it is empty, the tag shows the shortcut. A name goes with a mapping: it cannot be filled in before the key has one, and clearing the mapping clears the name too.
3. “Mappings”: what the key does when pressed. The “Tap” mapping is always there; capture a shortcut in it. See [Mappings](02-mappings.md).
4. “Advanced”: tap timing, latch and haptic, also covered in [Mappings](02-mappings.md).

The drawers of sticks and triggers also have “Stick settings” and “Trigger settings”. See [Sticks and triggers](07-sticks-and-triggers.md). Click “Close key editor”, or click another tag, to move to another key.

## Capturing a shortcut

Shortcuts are captured, not typed. Click the box or “Capture shortcut” to start. The box shows “Press a shortcut…”. That click is not recorded.

- Capturing ends at the first key. While you hold Ctrl, Shift, Alt or Win it goes on; the first other key you press is recorded together with the modifiers you hold, for example Ctrl+Shift+Z. Press only modifiers and let them all go, and those modifiers are recorded.
- A shortcut has at most three keys.
- Inside the padmate window, mouse buttons and one notch of the wheel (up, down, left or right) can be captured too. Each counts as a key and can go with modifiers. While you capture, a right click opens no menu and the wheel does not scroll the page.
- A short press of Esc is recorded as Esc. Hold Esc for 1 second to cancel and change nothing. Switching to another window also ends the capture.
- Under “Advanced”, when “Map scan code” is on, keys of the keyboard are recorded by their position, whatever the input method and keyboard layout. Mouse buttons and the wheel are not affected.

## Key actions

The “Key actions” menu next to the title has these items:

- “Copy this key's settings” and “Paste…”: copy all settings of one key to another key. Pasting replaces the target key's current settings, so padmate asks first.
- “Clear this key…”: remove all mappings and the shown text of the key. The name stays.

## Swapping two keys

Drag the tag of one key onto another key and let go: the two keys swap their settings. Mappings, the shown text, haptic and timing all go with them. If the key you drop on has no settings yet, the settings move over and the original key becomes “Not set”. If neither has settings, nothing happens.

- Press a tag and move it a short way to start a drag; a plain click still opens the key drawer. While you drag, every key you can drop on is split into two halves: the left one shows its settings under “Normal”, the right one its settings under “Hold function key”. “Not set” means there are none. Let go on the half you want; the half under the pointer stands out. Let go anywhere else, or press Esc, to cancel.
- What you drag is the setting of the key in the view you are in. Let go on the same set of another key to swap within that set; let go on the other set of another key to swap across, so a normal setting can become a function-key setting. Let go on the other half of the same key to swap its two sets with each other. Let go on the half you started from and nothing changes.
- Under “Hold function key” a key shown in gray has no settings of its own in this set: its right half shows “Not set”, and dragging it onto another key moves that key's setting here.
- A controller without a function key is not split; the whole tag is the place to drop.
- A trigger swaps only its settings as a button; its response curve, trigger point and the like stay. A stick press can be swapped, a stick's “Move” cannot.
- The function key, the Xbox button and keys marked “Handled by a script” can be neither dragged nor dropped on; this is judged for each set on its own. When the profile has handwritten content that the UI cannot edit, the whole page cannot be dragged.
- A swap is one step: press Ctrl+Z and everything it changed is restored together.

There is no keyboard way to swap; with the keyboard, open the key drawers and change them one by one.

## Changes apply at once

There is no save button. Every change is saved and applies at once.

- Press Ctrl+Z to undo and Ctrl+Y to redo. Each profile keeps up to 100 steps, cleared on quit. Creating, deleting and renaming profiles and binding apps cannot be undone.

## Viewing and exporting

The “More” menu also has:

- “List all keys”: lists every key that has settings. Click a row to open that key.
- “Export shortcut table…”: saves an image or Markdown. Each row is a controller key and the shortcut it sends.
