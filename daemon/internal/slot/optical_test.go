package slot_test

import (
	"github.com/wdcyxxycdw/padmate/daemon/internal/input"
	"testing"
)

func TestOpticalMotionRespectsPauseAndRemoval(t *testing.T) {
	h := newFnHarness(t)
	h.add(t, 1, guidJoyConRight+"/s:test", guidJoyConRight, "joyconright")
	e := input.Event{Kind: input.OpticalMotion, Device: 1, DX: 7, DY: -5}
	h.s.Handle(e)
	if h.Output() == "" {
		t.Fatal("no pointer motion")
	}
	h.ClearOutput()
	if err := h.s.SetPaused(true); err != nil {
		t.Fatal(err)
	}
	h.s.Handle(e)
	if err := h.s.SetPaused(false); err != nil {
		t.Fatal(err)
	}
	h.remove(1)
	h.s.Handle(e)
	h.ExpectOutput("")
}
