package input

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestXUSBInputs(t *testing.T) {
	b := make([]byte, 20)
	b[1] = 20
	for bit, want := range []string{"dpad.up", "dpad.down", "dpad.left", "dpad.right", "start", "back", "leftstick", "rightstick", "leftshoulder", "rightshoulder", "guide", "", "south", "east", "west", "north"} {
		binary.LittleEndian.PutUint16(b[2:], 1<<bit)
		s, ok := decodeXUSB(b)
		if !ok || xusbButtons[bit] != want || s.buttons != (1<<bit)&0xf7ff {
			t.Fatal(bit, s)
		}
	}
	copy(b[2:], []byte{0, 0, 255, 128, 0, 128, 255, 127, 255, 127, 0, 128})
	s, ok := decodeXUSB(b)
	if !ok || s.axes != [6]int16{-32768, -32767, 32767, 32767, 32767, 16447} {
		t.Fatal(s)
	}
}

func TestXUSBIdleAndUnplug(t *testing.T) {
	now := time.Unix(1, 0)
	r := usbInputs{pads: map[uint32]*usbPad{}, reports: make(chan usbPacket, 4)}
	var events []Event
	emit := func(e Event) { events = append(events, e) }
	p := usbPacket{port: 1, xusb: &xusbDevice{usbModel{0x37d7, 0x2401}, "Flydigi Vader 5 Pro"}, at: now, data: [64]byte{0, 20, 0, 16}}
	r.reports <- p
	r.reports <- p
	r.pump(now, 1, emit)
	r.pump(now.Add(time.Second), 2, emit)
	if len(events) != 2 || events[0].Kind != DeviceAdded || events[0].Info.Type != "xbox360" || events[1].Kind != ButtonDown || events[1].Control != "south" {
		t.Fatal(events)
	}
	r.reports <- usbPacket{port: 1, at: now.Add(time.Second)}
	r.pump(now.Add(time.Second), 3, emit)
	if len(events) != 3 || events[2].Kind != DeviceRemoved || events[2].Device != events[0].Device || len(r.pads) > 0 {
		t.Fatal(events)
	}
	p.at = now.Add(2 * time.Second)
	p.data[3] = 0
	r.reports <- p
	r.pump(p.at, 4, emit)
	if len(events) != 4 || events[3].Kind != DeviceAdded || events[3].Device == events[0].Device {
		t.Fatal(events)
	}
}

func FuzzXUSBReport(f *testing.F) {
	f.Add(append([]byte{0, 20}, make([]byte, 18)...))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, ok := decodeXUSB(b)
		if ok != (len(b) == 20 && b[0] == 0 && b[1] == 20) {
			t.Fatal("framing")
		}
	})
}

func TestXUSBInterface(t *testing.T) {
	for _, tc := range []struct {
		class, sub, proto int
		ok                bool
	}{
		{255, 93, 1, true}, {3, 1, 2, false}, {255, 93, 129, false}, {255, 71, 208, false}, {255, 93, 2, false}, {-1, 93, 1, false},
	} {
		if matchXUSB(tc.class, tc.sub, tc.proto) != tc.ok {
			t.Fatal(tc)
		}
	}
	for _, model := range []usbModel{{0x37d7, 0x2401}, {0x045e, 0x028e}, {0x1234, 0xabcd}} {
		dev := xusbDevice{model, "Test pad"}
		i := dev.info(2, 3)
		if i.Name != dev.name || i.Vendor != model.vendor || i.Product != model.product || i.AxisMask != 63 || i.ButtonMask != 32767 {
			t.Fatal(i)
		}
		dev.name = ""
		other := dev.info(3, 4)
		if other.Name == "" || other.GUID != i.GUID || other.Path == i.Path {
			t.Fatal(other)
		}
	}
}

func TestXUSBPrefersSDL(t *testing.T) {
	now := time.Unix(1, 0)
	r := usbInputs{pads: map[uint32]*usbPad{}, reports: make(chan usbPacket, 8)}
	var events []Event
	emit := func(e Event) { events = append(events, e) }
	x := &xusbDevice{usbModel{0x1234, 0xabcd}, "Other pad"}
	sample := func() {
		for _, port := range []uint32{1, 2} {
			r.reports <- usbPacket{port: port, xusb: x, at: now, data: [64]byte{0, 20}}
		}
		r.pump(now, 1, emit)
	}
	sample()
	if len(events) != 2 || events[0].Device == events[1].Device {
		t.Fatal(events)
	}
	r.trackSDL(events[0], emit)
	if r.hasSDL(x.usbModel) {
		t.Fatal("native input registered as SDL")
	}
	add := Event{Kind: DeviceAdded, Device: 10, Info: &DeviceInfo{Vendor: x.vendor, Product: x.product, IsGamepad: true}}
	r.trackSDL(add, emit)
	sample()
	if len(events) != 4 || events[2].Kind != DeviceRemoved || events[3].Kind != DeviceRemoved || len(r.pads) != 0 {
		t.Fatal(events)
	}
	r.trackSDL(Event{Kind: DeviceRemoved, Device: 10}, emit)
	sample()
	if len(r.pads) != 2 {
		t.Fatal(events)
	}
}
