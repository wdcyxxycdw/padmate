package input

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// Xbox 360 wired XUSB input. Bit 11 is reserved.
var xusbButtons = [...]string{
	"dpad.up", "dpad.down", "dpad.left", "dpad.right", "start", "back", "leftstick", "rightstick",
	"leftshoulder", "rightshoulder", "guide", "", "south", "east", "west", "north",
}

func decodeXUSB(b []byte) (usbState, bool) {
	if len(b) != 20 || b[0] != 0 || b[1] != 20 {
		return usbState{}, false
	}
	var s usbState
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

type usbModel struct{ vendor, product uint16 }
type xusbDevice struct {
	usbModel
	name string
}

// The descriptor identifies the protocol. The USB IDs identify the hardware
// for profiles and SDL de-duplication, never an allowlist of brands.
func matchXUSB(class, subclass, protocol int) bool {
	return class == 0xff && subclass == 0x5d && protocol == 1
}

func (x *xusbDevice) info(id DeviceID, port uint32) *DeviceInfo {
	name := strings.TrimSpace(x.name)
	if name == "" {
		name = fmt.Sprintf("XUSB controller (%04x:%04x)", x.vendor, x.product)
	}
	var guid GUID
	guid[0] = 3
	binary.LittleEndian.PutUint16(guid[4:], x.vendor)
	binary.LittleEndian.PutUint16(guid[8:], x.product)
	info := &DeviceInfo{ID: id, Vendor: x.vendor, Product: x.product, Name: name, Type: "xbox360",
		Driver: "iokit", IsGamepad: true, Path: fmt.Sprintf("usb:%08x", port),
		GUID:         guid.String(),
		ButtonLabels: FaceButtonLabels{South: "A", East: "B", West: "X", North: "Y"},
		AxisMask:     63, Capabilities: Capabilities{Known: true}}
	for _, name := range xusbButtons {
		if i, ok := buttonIndex(name); name != "" && ok {
			info.ButtonMask |= 1 << i
		}
	}
	return info
}

// SDL has priority even when it discovers a device after the first USB
// report. SDL paths vary by backend, so defer conservatively by VID/PID.
func (r *usbInputs) trackSDL(e Event, emit func(Event)) {
	if e.Kind == DeviceRemoved {
		r.sdl.Delete(e.Device)
		return
	}
	if e.Kind != DeviceAdded || e.Info == nil || !e.Info.IsGamepad || e.Info.Virtual {
		return
	}
	for _, p := range r.pads {
		if p.info == e.Info {
			return
		}
	}
	model := usbModel{e.Info.Vendor, e.Info.Product}
	r.sdl.Store(e.Device, model)
	for port, p := range r.pads {
		if p.xusb != nil && p.xusb.usbModel == model {
			r.remove(port, e.Time, emit)
		}
	}
}

func (r *usbInputs) hasSDL(model usbModel) bool {
	found := false
	r.sdl.Range(func(_, v any) bool { found = v == model; return !found })
	return found
}
