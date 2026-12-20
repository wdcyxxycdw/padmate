package winsession

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>
#import <CoreGraphics/CoreGraphics.h>

static int sessionBlocked(void){
 @autoreleasepool {
 NSDictionary *info=(NSDictionary*)CGSessionCopyCurrentDictionary();
 BOOL blocked=!info || ![info[(NSString*)kCGSessionOnConsoleKey] boolValue] || [info[@"CGSSessionScreenIsLocked"] boolValue];
 [info release];
 return blocked;
 }
}
static int screensSleeping(void){return CGDisplayIsAsleep(CGMainDisplayID());}
*/
import "C"

import (
	"path/filepath"
	"time"

	"github.com/wdcyxxycdw/padmate/daemon/internal/ownwindow"
	"github.com/wdcyxxycdw/padmate/daemon/internal/winfocus"
)

// Check console ownership even when distributed notifications were missed.
// Only executable path and PID participate in foreground matching.
func Start(c Config) (*Watcher, error) {
	w := newWatcher(c)
	var previous uint32
	sample := func() {
		w.macState(C.sessionBlocked() != 0, C.screensSleeping() != 0)
		if c.Focus != nil && c.Focus.OnChange != nil {
			pid := ownwindow.ForegroundPID()
			if pid != previous {
				if path := ownwindow.Image(pid); path != "" {
					previous = pid
					c.Focus.OnChange(winfocus.App{PID: pid, Path: path, Exe: filepath.Base(path)})
				}
			}
		}
	}
	sample()
	go func() {
		defer w.finish()
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-w.closing:
				return
			case <-ticker.C:
				sample()
			}
		}
	}()
	return w, nil
}
func (w *Watcher) macState(locked, asleep bool) {
	for _, change := range []struct {
		mask       Reason
		on         bool
		start, end Signal
	}{{Lock, locked, SigLock, SigUnlock}, {Sleep, asleep, SigSleep, SigWake}} {
		now := w.Reasons()
		if (now&change.mask != 0) == change.on {
			continue
		}
		sig := change.end
		if change.on {
			sig = change.start
		}
		w.rawSignal(sig)
		c := Change{Signal: sig, Was: now, Now: now ^ change.mask}
		w.report(c)
		if sig == SigWake {
			w.finishWake(c)
		}
		if change.on {
			w.barrier(sig)
		}
	}
}
func (w *Watcher) stop() error { return w.wait(nil) }
func (w *Watcher) finish()     { close(w.done) }
