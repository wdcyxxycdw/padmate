package input

import (
	"sync"
	"time"
)

type usbPacket struct {
	xusb *xusbDevice
	port uint32
	at   time.Time
	data [64]byte
}
type usbPad struct {
	xusb  *xusbDevice
	names []string
	info  *DeviceInfo
	last  time.Time
	state usbState
}
type usbInputs struct {
	sdl        sync.Map // DeviceID -> usbModel, shared with USB discovery
	next       DeviceID
	pads       map[uint32]*usbPad
	reports    chan usbPacket
	stop, done chan struct{}
}

func newUSBInputs() *usbInputs {
	r := &usbInputs{next: 0x50000000, pads: make(map[uint32]*usbPad), reports: make(chan usbPacket, 256), stop: make(chan struct{}), done: make(chan struct{})}
	go readUSB(r)
	return r
}

func (r *usbInputs) remove(port uint32, t uint64, emit func(Event)) {
	if pad := r.pads[port]; pad != nil {
		delete(r.pads, port)
		emit(Event{Time: t, Device: pad.info.ID, Kind: DeviceRemoved})
	}
}

func (r *usbInputs) pump(now time.Time, t uint64, emit func(Event)) {
	for range len(r.reports) {
		p := <-r.reports
		var s usbState
		var ok bool
		names, info := proButtons[:], proInfo
		if p.xusb != nil {
			names, info = xusbButtons[:], p.xusb.info
			s, ok = decodeXUSB(p.data[:20])
		} else {
			s, ok = decodePro(p.data[:])
		}
		if !ok || now.Sub(p.at) > 300*time.Millisecond {
			r.remove(p.port, t, emit)
			continue
		}
		pad := r.pads[p.port]
		if pad != nil && pad.xusb != p.xusb {
			r.remove(p.port, t, emit)
			pad = nil
		}
		if pad == nil {
			if p.xusb != nil && r.hasSDL(p.xusb.usbModel) {
				continue
			}
			r.next++
			pad = &usbPad{info: info(r.next, p.port), xusb: p.xusb, names: names}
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
		if pad.xusb == nil && now.Sub(pad.last) > 300*time.Millisecond {
			r.remove(port, t, emit)
		}
	}
}

func (s *Source) scanUSB() {
	if s.usb == nil {
		return
	}
	t := s.ticks()
	s.usb.pump(time.Now(), t, s.emit)
	for _, pad := range s.usb.pads {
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
