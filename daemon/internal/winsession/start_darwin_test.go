//go:build darwin && cgo

package winsession

import "testing"

func TestMacLockAndSleep(t *testing.T) {
	var changes []Reason
	wakes := 0
	w := newWatcher(Config{OnChange: func(c Change) { changes = append(changes, c.Now) }, OnWake: func(c Change) { wakes++ }})
	w.macState(true, false)
	w.macState(true, true)
	w.macState(true, true)
	w.macState(true, false)
	w.macState(false, false)
	if len(changes) != 4 || changes[0] != Lock || changes[1] != Lock|Sleep || changes[2] != Lock || changes[3] != 0 || wakes != 1 {
		t.Fatal(changes, wakes)
	}
}
