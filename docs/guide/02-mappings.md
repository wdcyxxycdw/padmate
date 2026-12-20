# Mappings

[中文](02-mappings.zh-CN.md)

A mapping decides what a key does when you press it.

## “Tap”

In the key drawer, a key has one mapping, “Tap”. It is always there, empty until you capture a shortcut (see [The controller picture and the key drawer](01-controller-and-drawer.md)). It fires the moment you press the controller key.

Click “Remove this mapping” to clear it. A key with no mapping sends nothing.

## Keep the shortcut down or send it once

Whether the shortcut stays down while you hold the controller key depends on the shortcut: Shift, Ctrl, Alt, Win, Space and mouse buttons stay down for as long as you hold the controller key (this suits the hand tool, Space, which only works while held); every other shortcut, such as Ctrl+Z or B, is sent once per press, and holding the controller key does not repeat it.

Under the shortcut, a choice between “Once” and “Sync” shows which of the two applies and lets you change it for that key: “Once” sends the shortcut once on press, “Sync” holds it while the button is held. On the controller picture, a shortcut sent in sync is marked “Sync”.

## Key order

For a single keyboard shortcut with modifiers, “Together” sends the chord without an extra delay. “Modifiers first” holds the modifiers for 150 ms by default before pressing the main key. Set the delay from 1 to 1000 ms for this shortcut.

With “Once”, a quick tap runs the whole chord. With “Sync”, releasing the controller button before the delay expires cancels the main key. Otherwise the main key stays down until you release the button. The main key lifts before the modifiers.

## What a mapping does

A mapping has an “Action type”: “Shortcut” sends a shortcut, and “Script” is covered in [Scripts](08-scripts.md).

## Gestures written in the file

Profiles written by hand or imported can also give a key a long press, a double tap, a triple tap, a quadruple tap or a release action. They all keep working. The key drawer cannot add them: a long press and a “Double tap” show as read-only cards marked as set in the profile file, and can be deleted after a confirmation; the others are not shown, and are kept when you edit other things. See [Importing from AntiMicroX](10-import-antimicrox.md).

With a long press or a double tap on a key, “Tap” fires only when you release the controller key, and sends one press and release. A shortcut of modifiers only then does not stay down, and “Latch” stops working. Deleting the long press or the double tap restores the instant “Tap”.

## Adjusting the times

“Advanced” in the key drawer has “Tap duration” and “Tap gap”: how long a tap is held and the gap between two taps. The defaults are 20 ms each, and together they limit one key to at most 25 taps per second. “Profile settings…” has the same two for the whole profile, and when a value is empty the profile's is used.

The “Long-press delay” (default 250 ms) and the “Multi-tap window” (default 220 ms) matter only to the gestures above, so they show up only where they apply: in the key drawer, on a key that has a long press (or a double tap, triple tap or quadruple tap) or sets a value; in “Profile settings…”, under “Key timing”, when the profile has such a key or sets a value. A value set in the profile file, or for all profiles in config.json, is kept and applies even when it is not shown.

On a key with a long press, “Advanced” also has “When another key is pressed before a hold”, which decides what happens if you press another key while padmate is still waiting: “Automatic” (the default), “Prefer hold”, “Balanced” or “Time only”. Automatic treats a lone modifier or a key-set switch as “Prefer hold” and everything else as “Balanced”.

## Latch and haptic

“Advanced” has two more items:

- “Latch”: press once and the shortcut stays down; press again to release it.
- “Haptic”: the controller buzzes each time the key fires. Choose “Tick”, “Confirm”, “Error”, or “1 pulse” to “4 pulses”. It does nothing on a controller that cannot rumble (a Joy-Con 2) or whose “Rumble” switch is off; see [The tray and emergency release](12-tray-and-emergency.md).
