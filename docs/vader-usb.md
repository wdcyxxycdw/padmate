# Flydigi Vader 5 Pro over USB on macOS

Connect a Vader 5 Pro in Xbox mode (USB 37d7:2401). Open the mapping page or use `padmatectl monitor` with the running daemon. Move a stick if the device has yet to send its first report. The UI uses the existing Xbox layout. Direct SDL monitoring skips this native reader.

The daemon reads 20-byte input reports from the interrupt IN endpoint of interface 0 (class 255, subclass 93, protocol 1). It leaves the mouse and vendor HID interfaces alone and sends no output reports. Each USB port identifies one device. Quiet periods are normal, so the reader reports removal on USB disconnect or read failure, without applying the Switch 2 Pro silence timeout.

The inputs include the standard face buttons, D-pad, shoulders, stick clicks, Back, Start, Guide, both sticks and analog triggers. Extra programmable buttons have no separate mapping in this report. Bluetooth, other product IDs and rumble are outside this adapter's scope.
