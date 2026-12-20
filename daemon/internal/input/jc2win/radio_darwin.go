package jc2win

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework Foundation -framework CoreBluetooth
#include "radio_darwin.h"
*/
import "C"

import (
	"crypto/sha256"
	"encoding/binary"
	"log/slog"
	"runtime/cgo"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/wdcyxxycdw/padmate/daemon/internal/input/jc2"
	"github.com/wdcyxxycdw/padmate/daemon/internal/latency"
)

// Mac uses CoreBluetooth for discovery and subscriptions. The transport
// methods are serialized by T-input. Delegate callbacks never wait for it.
type Mac struct {
	handle cgo.Handle
	radio  unsafe.Pointer
	log    *slog.Logger
	next   LinkID
	mouse  bool
	events chan Event
	links  sync.Map
	stop   chan struct{}
	wg     sync.WaitGroup
}
type macLink struct {
	id                  LinkID
	ready, down, cancel chan struct{}
	replies             chan []byte
	live                atomic.Bool
}

func NewMac(log *slog.Logger) *Mac {
	if log == nil {
		log = slog.Default()
	}
	m := &Mac{log: log, events: make(chan Event, DefaultEvents), stop: make(chan struct{})}
	m.handle = cgo.NewHandle(m)
	m.radio = C.radioNew(C.uintptr_t(m.handle))
	return m
}
func (m *Mac) Events() <-chan Event { return m.events }
func (m *Mac) SetMouse(on bool)     { m.mouse = on }
func (m *Mac) Scan(on bool) {
	if m.radio == nil {
		return
	}
	var flag C.int
	if on {
		flag = 1
	}
	C.radioScan(m.radio, flag)
}
func (m *Mac) Connect(addr uint64, side jc2.Side, player int) LinkID {
	if m.radio == nil {
		return 0
	}
	m.next++
	l := &macLink{id: m.next, ready: make(chan struct{}, 1), down: make(chan struct{}, 1), cancel: make(chan struct{}), replies: make(chan []byte, 16)}
	m.links.Store(l.id, l)
	m.wg.Add(1)
	go m.run(l, addr, side, player, m.mouse)
	return l.id
}
func (m *Mac) Disconnect(id LinkID) {
	if v, ok := m.links.Load(id); ok {
		ch := v.(*macLink).cancel
		select {
		case <-ch:
		default:
			close(ch)
		}
	}
}
func (m *Mac) Close() {
	if m.radio == nil {
		return
	}
	close(m.stop)
	m.links.Range(func(k, v any) bool { m.Disconnect(k.(LinkID)); return true })
	m.wg.Wait()
	C.radioClose(m.radio)
	m.radio = nil
	m.handle.Delete()
}
func (m *Mac) run(l *macLink, addr uint64, side jc2.Side, player int, mouse bool) {
	defer m.wg.Done()
	end := Event{Kind: Failed, Link: l.id, Addr: addr, Err: ErrBadRequest}
	defer func() {
		m.links.Delete(l.id)
		C.radioDrop(m.radio, C.uint32_t(l.id))
		select {
		case m.events <- end:
		case <-m.stop:
		}
	}()
	if side != jc2.SideL && side != jc2.SideR {
		return
	}
	C.radioConnect(m.radio, C.uint64_t(addr), C.uint32_t(l.id), C.int(side))
	select {
	case <-l.ready:
	case <-l.cancel:
		end.Err = ErrCanceled
		return
	case <-l.down:
		end.Err = ErrLinkDropped
		return
	case <-time.After(15 * time.Second):
		end.Err = errNoReply
		return
	}
	g := &gate{log: m.log, write: func(b []byte) error {
		if err := jc2.CheckRequest(b); err != nil {
			return err
		}
		if C.radioWrite(m.radio, C.uint32_t(l.id), unsafe.Pointer(&b[0]), C.int(len(b))) == 0 {
			return ErrLinkDropped
		}
		return nil
	}}
	h := &handshake{gate: g, replies: l.replies, cancel: l.cancel, down: l.down, log: m.log, side: side, player: player, timeout: time.Second, spacing: 15 * time.Millisecond}
	if selector, ok := any(h).(interface{ SetMouse(bool) }); ok {
		selector.SetMouse(mouse)
	}
	info, err := h.run()
	if err != nil {
		end.Err = err
		return
	}
	select {
	case m.events <- Event{Kind: Connected, Link: l.id, Addr: addr, Info: info}:
	case <-m.stop:
		return
	}
	l.live.Store(true)
	end.Kind, end.Err = Lost, nil
	select {
	case <-l.cancel:
	case <-l.down:
		end.Err = ErrLinkDropped
	}
}

// CoreBluetooth hides hardware addresses. Use an opaque, stable local
// lookup key. The hub checks the controller serial after the handshake.
//
//export macAdvert
func macAdvert(handle C.uintptr_t, uuid *C.char, data unsafe.Pointer, n C.int, rssi C.int) C.uint64_t {
	if n < 18 || n > 512 {
		return 0
	}
	b := C.GoBytes(data, n)
	company := binary.LittleEndian.Uint16(b)
	a, ok := jc2.ParseAdvert(company, b[2:])
	if !ok || !a.Standard {
		return 0
	}
	digest := sha256.Sum256([]byte(C.GoString(uuid)))
	addr := binary.BigEndian.Uint64(digest[:]) >> 16
	m := cgo.Handle(handle).Value().(*Mac)
	select {
	case m.events <- Event{Kind: Advert, Addr: addr, Company: company, Data: b[2:], RSSI: int16(rssi)}:
	default:
	}
	return C.uint64_t(addr)
}

//export macNotify
func macNotify(handle C.uintptr_t, id C.uint32_t, kind C.int, data unsafe.Pointer, n C.int) {
	stamp := latency.Now()
	m := cgo.Handle(handle).Value().(*Mac)
	v, ok := m.links.Load(LinkID(id))
	if !ok {
		return
	}
	l := v.(*macLink)
	switch kind {
	case 0:
		select {
		case l.down <- struct{}{}:
		default:
		}
	case 1:
		select {
		case l.ready <- struct{}{}:
		default:
		}
	case 2:
		if n > 0 && n <= 512 {
			select {
			case l.replies <- C.GoBytes(data, n):
			default:
			}
		}
	case 3:
		if n != ReportLen || !l.live.Load() {
			return
		}
		e := Event{Kind: Report, Link: l.id, Stamp: stamp}
		copy(e.Report[:], unsafe.Slice((*byte)(data), ReportLen))
		select {
		case m.events <- e:
		default:
		}
	}
}
