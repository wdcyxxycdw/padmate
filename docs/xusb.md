# Wired Xbox 360-compatible input on macOS

Connect the controller in wired XInput mode. Open the mapping page or run `padmatectl monitor` against the running daemon. Move a stick to send the first input report. The UI uses the existing Xbox layout. Direct SDL monitoring skips this fallback.

The daemon looks for a USB vendor interface with class 0xff, subclass 0x5d and protocol 0x01. It opens the interface without seizing it and reads the interrupt IN endpoint. Only 20-byte reports starting with 00 14 are decoded. The device supplies its own name and USB IDs. There is no brand list, output report or mode change.

SDL takes priority. When SDL exposes the same vendor and product as a gamepad, the fallback defers for that model to avoid duplicate mappings. This can also suppress a second identical device if only one is visible to SDL. Otherwise ports distinguish identical devices. Idle periods are normal. USB disconnect or read failure releases the mapping.

The decoder covers the standard buttons, both sticks and analog triggers. Programmable buttons with no separate report bit cannot be bound independently. Bluetooth, Xbox One GIP, wireless receiver protocols and rumble are outside this reader's scope. Tested with a Flydigi Vader 5 Pro (37d7:2401). Other compatible devices still need hardware verification.
