package slot_test

import (
	"testing"

	"github.com/wdcyxxycdw/padmate/daemon/internal/profile"
	"github.com/wdcyxxycdw/padmate/daemon/internal/simtest"
)

// setSticky commits a config.json whose devices.<key>.functionKeySticky is on
// (with the default time) or off.
func (h *fnHarness) setSticky(key string, on bool) {
	c := *h.cfg.Load()
	devices := map[string]profile.DeviceSettings{}
	for k, d := range c.Devices {
		devices[k] = d
	}
	d := devices[key]
	d.FunctionKeySticky = on
	devices[key] = d
	c.Devices = devices
	h.cfg.Store(&c)
}

func (h *fnHarness) tap(t *testing.T, name string, at int) {
	t.Helper()
	h.button(t, name, true, at)
	h.button(t, name, false, at+10)
}

const stickyPadKey = "0300000000000000000000000000dead/p:x"
const stickyPadGUID = "0300000000000000000000000000dead"

// The setting of the controller turns the sticky function key on when the slot
// gets the controller: a tap of start gives south its function set once.
func TestSlotStickyFunctionKeyFollowsTheController(t *testing.T) {
	h := newFnHarness(t)
	h.setSticky(stickyPadKey, true)
	h.add(t, 1, stickyPadKey, stickyPadGUID, "xboxone")
	h.tap(t, "start", 0)
	if !h.s.View().Mapping.FunctionPending {
		t.Fatal("a tap of the function key left nothing pending")
	}
	h.tap(t, "south", 100)
	h.tap(t, "south", 200)
	h.ExpectOutput("+F1@100 -F1@110 +A@200 -A@210")
	if h.s.View().Mapping.FunctionPending {
		t.Error("the function set is still pending after it was used")
	}
	simtest.AssertNoneHeld(t, h.Arb, h.Out)
}

// A refresh that turns the setting off ends a pending function set at once,
// and one that changes nothing keeps it.
func TestSlotRefreshFunctionKeyStickyOff(t *testing.T) {
	h := newFnHarness(t)
	h.setSticky(stickyPadKey, true)
	h.add(t, 1, stickyPadKey, stickyPadGUID, "xboxone")
	h.tap(t, "start", 0)
	h.at(t, 50)
	h.s.RefreshFunctionKey()
	if !h.s.View().Mapping.FunctionPending {
		t.Fatal("a refresh that changes nothing ended the pending function set")
	}
	h.setSticky(stickyPadKey, false)
	h.at(t, 60)
	h.s.RefreshFunctionKey()
	if h.s.View().Mapping.FunctionPending {
		t.Fatal("the pending function set outlived the switch being turned off")
	}
	h.tap(t, "south", 100)
	h.ExpectOutput("+A@100 -A@110")
	// Tapping start now leaves nothing pending.
	h.tap(t, "start", 200)
	if h.s.View().Mapping.FunctionPending {
		t.Error("a tap of the function key is pending with the setting off")
	}
	simtest.AssertNoneHeld(t, h.Arb, h.Out)
}

// Unplugging the controller, or a new profile, ends a pending function set;
// the next controller starts clean.
func TestSlotStickyFunctionKeyDisconnectAndReload(t *testing.T) {
	h := newFnHarness(t)
	h.setSticky(stickyPadKey, true)
	h.add(t, 1, stickyPadKey, stickyPadGUID, "xboxone")
	h.tap(t, "start", 0)
	h.remove(1)
	if h.s.View().Mapping.FunctionPending {
		t.Fatal("a pending function set survived the unplug")
	}
	h.add(t, 2, stickyPadKey, stickyPadGUID, "xboxone")
	h.tap(t, "south", 100)
	h.ExpectOutput("+A@100 -A@110")

	h.tap(t, "start", 200)
	if !h.s.View().Mapping.FunctionPending {
		t.Fatal("a tap of the function key left nothing pending")
	}
	if err := h.s.Reload(compileFnProfile(t), 2); err != nil {
		t.Fatal(err)
	}
	if h.s.View().Mapping.FunctionPending {
		t.Fatal("a pending function set survived Reload")
	}
	h.tap(t, "south", 300)
	h.ExpectOutput("+A@300 -A@310")
	simtest.AssertNoneHeld(t, h.Arb, h.Out)
}
