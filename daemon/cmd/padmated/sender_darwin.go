package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>
#include <IOKit/hidsystem/IOLLEvent.h>
static int mouseEvent(int button,int up,int mode,int dx,int dy,int count){
 CGEventRef read=CGEventCreate(NULL);
 if(!read)return 0;
 CGPoint p=CGEventGetLocation(read);CFRelease(read);
 CGEventType type;
 if(mode){
  CGDirectDisplayID ids[64];uint32_t n=0;
  if(CGGetActiveDisplayList(64,ids,&n)!=0||!n)return 0;
  CGRect bounds=CGRectNull;
  for(int i=0;i<n;i++)bounds=CGRectUnion(bounds,CGDisplayBounds(ids[i]));
  CGPoint q=mode==1?CGPointMake(p.x+dx,p.y+dy):CGPointMake(bounds.origin.x+(bounds.size.width-1)*dx/65535.,bounds.origin.y+(bounds.size.height-1)*dy/65535.);
  double best=INFINITY;
  for(int i=0;i<n;i++){
   CGRect b=CGDisplayBounds(ids[i]);
   double x=fmax(CGRectGetMinX(b),fmin(q.x,CGRectGetMaxX(b)-1));
   double y=fmax(CGRectGetMinY(b),fmin(q.y,CGRectGetMaxY(b)-1));
   double d=hypot(x-q.x,y-q.y);
   if(d<best){best=d;p=CGPointMake(x,y);}
  }
  type=button<0?kCGEventMouseMoved:button==0?kCGEventLeftMouseDragged:button==1?kCGEventRightMouseDragged:kCGEventOtherMouseDragged;
 }else{
  type=button==0?(up?kCGEventLeftMouseUp:kCGEventLeftMouseDown):button==1?(up?kCGEventRightMouseUp:kCGEventRightMouseDown):(up?kCGEventOtherMouseUp:kCGEventOtherMouseDown);
 }
 CGEventRef e=CGEventCreateMouseEvent(NULL,type,p,button<0?0:button);
 if(!e)return 0;
 if(mode==1){CGEventSetIntegerValueField(e,kCGMouseEventDeltaX,dx);CGEventSetIntegerValueField(e,kCGMouseEventDeltaY,dy);}
 if(button>=0)CGEventSetIntegerValueField(e,kCGMouseEventClickState,count);
 CGEventPost(kCGHIDEventTap,e);CFRelease(e);return 1;
}
static int wheel(int x,int y){
 CGEventRef e=CGEventCreateScrollWheelEvent(NULL,kCGScrollEventUnitLine,2,y,x);
 if(!e)return 0;
 CGEventPost(kCGHIDEventTap,e);CFRelease(e);return 1;
}
static int keyboard(int code,int up,int mod,uint64_t flags,int text,UniChar unit){
 // Use the hardware state table for events translated from a controller.
 CGEventSourceRef source=CGEventSourceCreate(kCGEventSourceStateHIDSystemState);
 if(!source)return 0;
 CGEventRef e=CGEventCreateKeyboardEvent(source,code,!up);
 CFRelease(source);
 if(!e)return 0;
 if(mod)CGEventSetType(e,kCGEventFlagsChanged);
 CGEventFlags physical=CGEventSourceFlagsState(kCGEventSourceStateHIDSystemState);
 // Do not merge a previously posted modifier back into its own release.
 if(mod && up)physical &= ~(CGEventFlags)mod;
 CGEventSetFlags(e,flags | physical);
 if(text)CGEventKeyboardSetUnicodeString(e,1,&unit);
 CGEventPost(kCGHIDEventTap,e);CFRelease(e);return 1;
}
*/
import "C"
import (
	"errors"
	"time"

	"github.com/wdcyxxycdw/padmate/daemon/internal/keys"
	"github.com/wdcyxxycdw/padmate/daemon/internal/mackey"
	"github.com/wdcyxxycdw/padmate/daemon/internal/output"
)

type macSender struct {
	buttons         [5]bool
	modifiers       [128]uint64
	last            time.Time
	count, previous int
}

func newInjectSender() (output.Sender, error) {
	if !bool(C.CGPreflightPostEventAccess()) && !bool(C.CGRequestPostEventAccess()) {
		return nil, errors.New("allow Padmate in Privacy & Security → Accessibility, then retry")
	}
	return &macSender{}, nil
}
func bit(v bool) C.int {
	if v {
		return 1
	}
	return 0
}
func (s *macSender) Send(events []output.KeyEvent) (int, error) {
	for i, e := range events {
		// Windows adds a menu mask before releasing a lone Alt or Win.
		// It has no Mac key code and must not prevent the following release.
		if !e.Silent() && !output.IsMenuMask(e) && !s.send(e) {
			return i, errors.New("macOS could not send " + e.String())
		}
	}
	return len(events), nil
}
func (s *macSender) send(e output.KeyEvent) bool {
	switch e.Mouse {
	case keys.MouseNone:
		code, ok := mackey.Code(e.Key)
		if !ok && !e.Unicode {
			return false
		}
		mask := modifierMask(code)
		flags := s.updateFlags(code, e.Up)
		return C.keyboard(C.int(code), bit(e.Up), C.int(mask), C.uint64_t(flags), bit(e.Unicode), C.UniChar(e.Unit)) != 0
	case keys.MouseMove, keys.MouseJump:
		btn := -1
		for i, down := range s.buttons {
			if down {
				btn = i
				break
			}
		}
		if e.Dx != 0 || e.Dy != 0 {
			s.last = time.Time{}
		}
		return C.mouseEvent(C.int(btn), 0, 1+bit(e.Mouse == keys.MouseJump), C.int(e.Dx), C.int(e.Dy), C.int(s.count)) != 0
	case keys.WheelUp:
		return C.wheel(0, 1) != 0
	case keys.WheelDown:
		return C.wheel(0, -1) != 0
	case keys.WheelLeft:
		return C.wheel(1, 0) != 0
	case keys.WheelRight:
		return C.wheel(-1, 0) != 0
	}
	b, ok := map[keys.Mouse]int{keys.MouseLeft: 0, keys.MouseRight: 1, keys.MouseMiddle: 2, keys.MouseX1: 3, keys.MouseX2: 4}[e.Mouse]
	if !ok {
		return false
	}
	if !e.Up {
		if s.previous == b && time.Since(s.last) < 450*time.Millisecond {
			s.count = s.count%3 + 1
		} else {
			s.count = 1
		}
		s.previous = b
		s.last = time.Now()
	}
	if C.mouseEvent(C.int(b), bit(e.Up), 0, 0, 0, C.int(s.count)) == 0 {
		return false
	}
	s.buttons[b] = !e.Up
	return true
}

// Global shortcut listeners may distinguish the two Option keys. A native
// flagsChanged event carries both the common flag and the device-side bit.
func modifierMask(code int) uint64 {
	switch code {
	case 54:
		return C.kCGEventFlagMaskCommand | C.NX_DEVICERCMDKEYMASK
	case 55:
		return C.kCGEventFlagMaskCommand | C.NX_DEVICELCMDKEYMASK
	case 56:
		return C.kCGEventFlagMaskShift | C.NX_DEVICELSHIFTKEYMASK
	case 60:
		return C.kCGEventFlagMaskShift | C.NX_DEVICERSHIFTKEYMASK
	case 58:
		return C.kCGEventFlagMaskAlternate | C.NX_DEVICELALTKEYMASK
	case 61:
		return C.kCGEventFlagMaskAlternate | C.NX_DEVICERALTKEYMASK
	case 59:
		return C.kCGEventFlagMaskControl | C.NX_DEVICELCTLKEYMASK
	case 62:
		return C.kCGEventFlagMaskControl | C.NX_DEVICERCTLKEYMASK
	}
	return 0
}

func (s *macSender) updateFlags(code int, up bool) uint64 {
	s.modifiers[code] = modifierMask(code)
	if up {
		s.modifiers[code] = 0
	}
	var flags uint64
	for _, m := range s.modifiers {
		flags |= m
	}
	return flags
}
