package input

import (
	"encoding/binary"
	"fmt"
)

// Native USB report 09. Bits 5 and 13 are the digital triggers.
// Remaining bit positions follow the printed right and left groups.
var proButtons = [...]string{"south", "east", "west", "north", "rightshoulder", "", "start", "rightstick", "dpad.down", "dpad.right", "dpad.left", "dpad.up", "leftshoulder", "", "back", "leftstick", "guide", "misc1", "paddle1", "paddle2", "misc2"}

type usbState struct {
	buttons uint32
	axes    [6]int16
}

func decodePro(b []byte) (usbState, bool) {
	if len(b) != 64 || b[0] != 9 {
		return usbState{}, false
	}
	var s usbState
	s.buttons = binary.LittleEndian.Uint32(b[3:]) & 0x1fffff
	for i := range 2 {
		p := b[6+i*3:]
		s.axes[2*i] = proAxis(int(p[0]) | int(p[1]&15)<<8)
		s.axes[2*i+1] = proAxis(4096 - (int(p[1]>>4) | int(p[2])<<4))
	}
	if s.buttons&(1<<13) != 0 {
		s.axes[4] = 32767
	}
	if s.buttons&(1<<5) != 0 {
		s.axes[5] = 32767
	}
	return s, true
}

// A small neutral zone avoids reporting constant stick jitter on wired
// controllers. The observed raw span is about 1600 counts per direction.
func proAxis(n int) int16 {
	const neutral = 128
	delta := n - 2048
	if delta < 0 {
		return int16(max(-32768, min(0, delta+neutral)*32768/(1600-neutral)))
	}
	return int16(min(32767, max(0, delta-neutral)*32767/(1600-neutral)))
}

func proInfo(id DeviceID, port uint32) *DeviceInfo {
	info := &DeviceInfo{ID: id, Vendor: 0x057e, Product: 0x2069, Name: "Switch 2 Pro Controller", Type: "switchpro", Driver: "iokit", IsGamepad: true,
		Path: fmt.Sprintf("usb:%08x", port), GUID: GUID{0: 3, 4: 0x7e, 5: 5, 8: 0x69, 9: 0x20}.String(),
		ButtonLabels: FaceButtonLabels{South: "B", East: "A", West: "Y", North: "X"}, AxisMask: 63, Capabilities: Capabilities{Known: true}}
	for _, name := range proButtons {
		if name == "" {
			continue
		}
		if i, ok := buttonIndex(name); ok {
			info.ButtonMask |= 1 << i
		}
	}
	return info
}
