package input

/*
#cgo LDFLAGS: -framework CoreFoundation -framework IOKit
#include <IOKit/hid/IOHIDManager.h>
int proEnable(uint32_t location);
IOHIDManagerRef proStart(uintptr_t);
typedef struct XUSB XUSB;
XUSB *xusbScan(XUSB *, uintptr_t);
void xusbStop(XUSB *);
void proRun(void);
void proEnd(IOHIDManagerRef);
*/
import "C"
import (
	"runtime"
	"runtime/cgo"
	"time"
	"unsafe"
)

type usbReader struct {
	inputs  *usbInputs
	xusb    map[uint32]*xusbDevice
	pending map[uint32]time.Time
	reports chan usbPacket
	stop    chan struct{}
}

//export xusbMatch
func xusbMatch(handle C.uintptr_t, class, subclass, protocol, vendor, product C.int) C.int {
	if !matchXUSB(int(class), int(subclass), int(protocol)) || vendor <= 0 || vendor > 65535 || product < 0 || product > 65535 {
		return 0
	}
	r := cgo.Handle(handle).Value().(*usbReader)
	if r.inputs.hasSDL(usbModel{uint16(vendor), uint16(product)}) {
		return 0
	}
	return 1
}

//export xusbAttach
func xusbAttach(handle C.uintptr_t, port C.uint32_t, vendor, product C.int, name *C.char) {
	r := cgo.Handle(handle).Value().(*usbReader)
	r.xusb[uint32(port)] = &xusbDevice{usbModel{uint16(vendor), uint16(product)}, C.GoString(name)}
}

//export proChange
func proChange(handle C.uintptr_t, location C.uint32_t, kind C.int, data *C.uint8_t) {
	r := cgo.Handle(handle).Value().(*usbReader)
	port := uint32(location)
	if port == 0 {
		return
	}
	if kind == 1 {
		r.pending[port] = time.Now().Add(150 * time.Millisecond)
		return
	}
	delete(r.pending, port)
	p := usbPacket{port: port, at: time.Now()}
	if kind == 3 {
		p.xusb = r.xusb[port]
		if p.xusb == nil {
			return
		}
		copy(p.data[:], unsafe.Slice((*byte)(unsafe.Pointer(data)), 20))
	}
	if kind == 0 {
		delete(r.xusb, port)
	}
	if kind == 2 {
		copy(p.data[:], unsafe.Slice((*byte)(unsafe.Pointer(data)), len(p.data)))
	}
	select {
	case r.reports <- p:
	case <-r.stop:
	}
}

func readUSB(r *usbInputs) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(r.done)
	reader := &usbReader{inputs: r, xusb: make(map[uint32]*xusbDevice), pending: map[uint32]time.Time{}, reports: r.reports, stop: r.stop}
	handle := cgo.NewHandle(reader)
	defer handle.Delete()
	m := C.proStart(C.uintptr_t(handle))
	if m == 0 {
		return
	}
	defer C.proEnd(m)
	var devices *C.XUSB
	defer func() { C.xusbStop(devices) }()
	scan := time.Now().Add(300 * time.Millisecond) // Give SDL first choice.
	for {
		select {
		case <-r.stop:
			return
		default:
		}
		if time.Now().After(scan) {
			devices = C.xusbScan(devices, C.uintptr_t(handle))
			scan = time.Now().Add(time.Second)
		}
		C.proRun()
		for port, after := range reader.pending {
			if time.Now().After(after) {
				delete(reader.pending, port)
				C.proEnable(C.uint32_t(port))
			}
		}
	}
}
