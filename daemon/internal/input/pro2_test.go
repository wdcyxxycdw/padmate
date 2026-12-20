package input

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestProWired(t *testing.T) {
	b := make([]byte, 64)
	b[0] = 9
	copy(b[6:], []byte{0, 0x08, 0x80, 0, 0x08, 0x80})
	if state, ok := decodePro(b); !ok || state != (usbState{}) {
		t.Fatal(state, ok)
	}
	for bit, name := range []string{"south", "east", "west", "north", "rightshoulder", "righttrigger", "start", "rightstick", "dpad.down", "dpad.right", "dpad.left", "dpad.up", "leftshoulder", "lefttrigger", "back", "leftstick", "guide", "misc1", "paddle1", "paddle2", "misc2"} {
		binary.LittleEndian.PutUint32(b[3:], 1<<bit)
		state, ok := decodePro(b)
		if !ok {
			t.Fatal(bit)
		}
		if bit == 5 || bit == 13 {
			i, _ := axisIndex(name)
			if state.axes[i] != 32767 {
				t.Fatal(bit, state)
			}
		} else if proButtons[bit] != name || state.buttons != 1<<bit {
			t.Fatal(name, state)
		}
	}
	copy(b[6:], []byte{0, 240, 255, 255, 15, 0})
	s, _ := decodePro(b)
	if s.axes[0] != -32768 || s.axes[1] != -32768 || s.axes[2] != 32767 || s.axes[3] != 32767 {
		t.Fatal(s)
	}
}

func TestProDisconnectAndTimeout(t *testing.T) {
	for _, timeout := range []bool{false, true} {
		now := time.Unix(0, 0)
		r := usbInputs{pads: map[uint32]*usbPad{}, reports: make(chan usbPacket, 4)}
		var events []Event
		emit := func(e Event) { events = append(events, e) }
		p := usbPacket{port: 1, at: now, data: [64]byte{9, 0, 31, 1, 0, 0, 0, 8, 128, 0, 8, 128}}
		r.reports <- p
		r.reports <- p
		r.pump(now, 1, emit)
		if len(events) != 2 || events[0].Kind != DeviceAdded || events[1].Kind != ButtonDown {
			t.Fatal(events)
		}
		if timeout {
			now = now.Add(time.Second)
		} else {
			r.reports <- usbPacket{port: 1, at: now}
		}
		r.pump(now, 2, emit)
		if len(events) != 3 || events[2].Kind != DeviceRemoved || events[2].Device != events[0].Device || len(r.pads) > 0 {
			t.Fatal(events)
		}
		p.at = now
		r.reports <- p
		r.pump(now, 3, emit)
		if len(events) != 5 || events[3].Device == events[0].Device {
			t.Fatal(events)
		}
	}
}
func FuzzProReport(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, ok := decodePro(b)
		if ok != (len(b) == 64 && b[0] == 9) {
			t.Fatal("invalid framing")
		}
	})
}
