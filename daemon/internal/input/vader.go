package input

import (
	"encoding/binary"
	"fmt"
)

// Wired Vader 5 Pro, interface 0 (XUSB). The other interfaces include a
// mouse and vendor-specific controls and must stay with their owners.
var vaderButtons = [...]string{
	"dpad.up", "dpad.down", "dpad.left", "dpad.right", "start", "back", "leftstick", "rightstick",
	"leftshoulder", "rightshoulder", "guide", "", "south", "east", "west", "north",
}

func decodeVader(b []byte) (proState, bool) {
	if len(b) != 20 || b[0] != 0 || b[1] != 20 {
		return proState{}, false
	}
	var s proState
	s.buttons = uint32(binary.LittleEndian.Uint16(b[2:])) & 0xf7ff
	for i := range 4 {
		v := int16(binary.LittleEndian.Uint16(b[6+2*i:]))
		if i%2 == 1 {
			v = int16(min(32767, -int(v)))
		}
		s.axes[i] = v
	}
	for i := range 2 {
		s.axes[i+4] = int16(int(b[4+i]) * 32767 / 255)
	}
	return s, true
}

func vaderInfo(id DeviceID, port uint32) *DeviceInfo {
	info := &DeviceInfo{ID: id, Vendor: 0x37d7, Product: 0x2401, Name: "Flydigi Vader 5 Pro", Type: "xbox360",
		Driver: "iokit", IsGamepad: true, Path: fmt.Sprintf("usb:%08x", port),
		GUID:         GUID{0: 3, 4: 0xd7, 5: 0x37, 8: 1, 9: 0x24}.String(),
		ButtonLabels: FaceButtonLabels{South: "A", East: "B", West: "X", North: "Y"},
		AxisMask:     63, Capabilities: Capabilities{Known: true}}
	for _, name := range vaderButtons {
		if i, ok := buttonIndex(name); name != "" && ok {
			info.ButtonMask |= 1 << i
		}
	}
	return info
}
