package input

import (
	"encoding/binary"
	"fmt"
	"time"
)

// Native USB report 09. Bits 5 and 13 are the digital triggers.
// Remaining bit positions follow the printed right and left groups.
var proButtons = [...]string{"south", "east", "west", "north", "rightshoulder", "", "start", "rightstick", "dpad.down", "dpad.right", "dpad.left", "dpad.up", "leftshoulder", "", "back", "leftstick", "guide", "misc1", "paddle1", "paddle2", "misc2"}

type proState struct {
	buttons uint32
	axes    [6]int16
}

func decodePro(b []byte) (proState, bool) {
	if len(b) != 64 || b[0] != 9 {
		return proState{}, false
	}
	var s proState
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

type proPacket struct {
	vader bool
	port  uint32
	at    time.Time
	data  [64]byte
}
type proPad struct {
	vader bool
	names []string
	info  *DeviceInfo
	last  time.Time
	state proState
}
type proInputs struct {
	next       DeviceID
	pads       map[uint32]*proPad
	reports    chan proPacket
	stop, done chan struct{}
}

func newProInputs() *proInputs {
	r := &proInputs{next: 0x50000000, pads: make(map[uint32]*proPad), reports: make(chan proPacket, 256), stop: make(chan struct{}), done: make(chan struct{})}
	go readPro(r)
	return r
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

func (r *proInputs) remove(port uint32, t uint64, emit func(Event)) {
	if pad := r.pads[port]; pad != nil {
		delete(r.pads, port)
		emit(Event{Time: t, Device: pad.info.ID, Kind: DeviceRemoved})
	}
}

func (r *proInputs) pump(now time.Time, t uint64, emit func(Event)) {
	for range len(r.reports) {
		p := <-r.reports
		var s proState
		var ok bool
		names, info := proButtons[:], proInfo
		if p.vader {
			names, info = vaderButtons[:], vaderInfo
			s, ok = decodeVader(p.data[:20])
		} else {
			s, ok = decodePro(p.data[:])
		}
		if !ok || now.Sub(p.at) > 300*time.Millisecond {
			r.remove(p.port, t, emit)
			continue
		}
		pad := r.pads[p.port]
		if pad != nil && pad.vader != p.vader {
			r.remove(p.port, t, emit)
			pad = nil
		}
		if pad == nil {
			r.next++
			pad = &proPad{info: info(r.next, p.port), vader: p.vader, names: names}
			r.pads[p.port] = pad
			emit(Event{Time: t, Device: r.next, Kind: DeviceAdded, Info: pad.info})
		}
		pad.last = p.at
		for i, name := range pad.names {
			mask := uint32(1) << i
			if name == "" || (s.buttons^pad.state.buttons)&mask == 0 {
				continue
			}
			k := ButtonDown
			if s.buttons&mask == 0 {
				k = ButtonUp
			}
			emit(Event{Time: t, Device: pad.info.ID, Kind: k, Control: name})
		}
		for i, v := range s.axes {
			if v != pad.state.axes[i] {
				emit(Event{Time: t, Device: pad.info.ID, Kind: AxisMotion, Control: AxisName(uint8(i)), Value: v})
			}
		}
		pad.state = s
	}
	for port, pad := range r.pads {
		// XUSB sends changes only. Its USB completion signals disconnect.
		if !pad.vader && now.Sub(pad.last) > 300*time.Millisecond {
			r.remove(port, t, emit)
		}
	}
}

func (s *Source) scanPro() {
	if s.pro == nil {
		return
	}
	t := s.ticks()
	s.pro.pump(time.Now(), t, s.emit)
	for _, pad := range s.pro.pads {
		state := &GamepadState{Axes: map[string]int16{}, Dropped: s.dropped.Load()}
		if s.watch != nil {
			s.watch.Observe(Event{Kind: DeviceAdded, Time: t, Device: pad.info.ID, Info: pad.info})
		}
		for i, name := range pad.names {
			if name != "" && pad.state.buttons&(1<<i) != 0 {
				state.Buttons = append(state.Buttons, name)
				if s.watch != nil {
					s.watch.Observe(Event{Kind: ButtonDown, Time: t, Device: pad.info.ID, Control: name})
				}
			}
		}
		for i, v := range pad.state.axes {
			state.Axes[AxisName(uint8(i))] = v
		}
		s.send(Event{Time: t, Device: pad.info.ID, Kind: DeviceState, Snapshot: state})
	}
}
