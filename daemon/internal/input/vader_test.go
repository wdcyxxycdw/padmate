package input

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestVaderInputs(t *testing.T) {
	b := make([]byte, 20)
	b[1] = 20
	for bit, want := range []string{"dpad.up", "dpad.down", "dpad.left", "dpad.right", "start", "back", "leftstick", "rightstick", "leftshoulder", "rightshoulder", "guide", "", "south", "east", "west", "north"} {
		binary.LittleEndian.PutUint16(b[2:], 1<<bit)
		s, ok := decodeVader(b)
		if !ok || vaderButtons[bit] != want || s.buttons != (1<<bit)&0xf7ff {
			t.Fatal(bit, s)
		}
	}
	copy(b[2:], []byte{0, 0, 255, 128, 0, 128, 255, 127, 255, 127, 0, 128})
	s, ok := decodeVader(b)
	if !ok || s.axes != [6]int16{-32768, -32767, 32767, 32767, 32767, 16447} {
		t.Fatal(s)
	}
}

func TestVaderIdleAndUnplug(t *testing.T) {
	now := time.Unix(1, 0)
	r := proInputs{pads: map[uint32]*proPad{}, reports: make(chan proPacket, 4)}
	var events []Event
	emit := func(e Event) { events = append(events, e) }
	p := proPacket{port: 1, vader: true, at: now, data: [64]byte{0, 20, 0, 16}}
	r.reports <- p
	r.reports <- p
	r.pump(now, 1, emit)
	r.pump(now.Add(time.Second), 2, emit)
	if len(events) != 2 || events[0].Kind != DeviceAdded || events[0].Info.Type != "xbox360" || events[1].Kind != ButtonDown || events[1].Control != "south" {
		t.Fatal(events)
	}
	r.reports <- proPacket{port: 1, at: now.Add(time.Second)}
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

func FuzzVaderReport(f *testing.F) {
	f.Add(append([]byte{0, 20}, make([]byte, 18)...))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, ok := decodeVader(b)
		if ok != (len(b) == 20 && b[0] == 0 && b[1] == 20) {
			t.Fatal("framing")
		}
	})
}
