# Switch 2 Pro Controller over USB on macOS

Connect a Nintendo Switch 2 Pro Controller (057e:2069) with a USB data cable. The macOS daemon reads this model through IOKit. Check with `padmatectl monitor` through the running daemon. Direct SDL mode does not use this transport. This does not cover Bluetooth, controller audio, rumble or the original Switch Pro Controller.

The receiver matches the USB vendor and product, then the port, interface 1, vendor class and bulk OUT endpoint 2. Only when native reports have not already started does it send one fixed wired initialization packet. It does not seize the HID interface, pair, write flash or change system settings. The [USB protocol notes](https://switch2brew.org/wiki/Pro_Controller) describe the command interface. The button positions and stick ranges were checked against physical reports.

Report 09 carries 21 button bits and two sticks. The four face buttons are mapped by position. ZL/ZR are digital trigger axes, GR/GL are paddle1/paddle2, Capture is misc1 and C is misc2. Stick scaling uses an approximate center and range. Device identity follows the USB port. Unplug or 300 ms of silence removes the device and releases its mappings. A returning device receives a new instance ID.
