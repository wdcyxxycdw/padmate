package input

/*
#cgo LDFLAGS: -framework CoreFoundation -framework IOKit
#include <IOKit/hid/IOHIDManager.h>
int proEnable(uint32_t location);
IOHIDManagerRef proStart(uintptr_t);
typedef struct Vader Vader;
Vader *vaderScan(Vader *, uintptr_t);
void vaderStop(Vader *);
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

type proReader struct {
	pending map[uint32]time.Time
	reports chan proPacket
	stop    chan struct{}
}

//export proChange
func proChange(handle C.uintptr_t, location C.uint32_t, kind C.int, data *C.uint8_t) {
	r := cgo.Handle(handle).Value().(*proReader)
	port := uint32(location)
	if port == 0 {
		return
	}
	if kind == 1 {
		r.pending[port] = time.Now().Add(150 * time.Millisecond)
		return
	}
	delete(r.pending, port)
	p := proPacket{port: port, at: time.Now()}
	if kind == 3 {
		p.vader = true
		copy(p.data[:], unsafe.Slice((*byte)(unsafe.Pointer(data)), 20))
	}
	if kind == 2 {
		copy(p.data[:], unsafe.Slice((*byte)(unsafe.Pointer(data)), len(p.data)))
	}
	select {
	case r.reports <- p:
	case <-r.stop:
	}
}

func readPro(r *proInputs) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(r.done)
	reader := &proReader{pending: map[uint32]time.Time{}, reports: r.reports, stop: r.stop}
	handle := cgo.NewHandle(reader)
	defer handle.Delete()
	m := C.proStart(C.uintptr_t(handle))
	if m == 0 {
		return
	}
	defer C.proEnd(m)
	var devices *C.Vader
	defer func() { C.vaderStop(devices) }()
	var scan time.Time
	for {
		select {
		case <-r.stop:
			return
		default:
		}
		if time.Now().After(scan) {
			devices = C.vaderScan(devices, C.uintptr_t(handle))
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
