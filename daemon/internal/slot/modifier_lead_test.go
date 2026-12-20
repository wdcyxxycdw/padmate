package slot_test

import (
	"testing"

	"github.com/wdcyxxycdw/padmate/daemon/internal/clock"

	"github.com/wdcyxxycdw/padmate/daemon/internal/input"
	"github.com/wdcyxxycdw/padmate/daemon/internal/simtest"
)

const leadTap = `"east":{"press":{"type":"keys","keys":"LAlt+V","modifierLeadMs":150}}`
const leadHold = `"east":{"press":{"type":"keys","keys":"LAlt+V","mode":"hold","modifierLeadMs":150}}`

func TestModifierLead(t *testing.T) {
	for _, tc := range []struct{ name, binding, trace, want string }{
		{"together", `"east":{"press":{"type":"keys","keys":"LAlt+V"}}`, "+east@0 -east@80", "+LAlt@0 +V@0 -V@20 -LAlt@20"},
		{"once", leadTap, "+east@0 -east@80", "+LAlt@0 +V@150 -V@170 -LAlt@170"},
		{"two modifiers", `"east":{"press":{"type":"keys","keys":"Ctrl+Shift+Z","modifierLeadMs":75}}`, "+east@0 -east@20", "+LCtrl@0 +LShift@0 +Z@75 -Z@95 -LShift@95 -LCtrl@95"},
		{"sync", leadHold, "+east@0 -east@320", "+LAlt@0 +V@150 -V@320 -LAlt@320"},
		{"early", leadHold, "+east@0 -east@80", "+LAlt@0 -LAlt@80"},
		{"bounce", leadTap, "+east@0 -east@30 +east@60 -east@90", "+LAlt@0 +V@150 -V@170 -LAlt@170"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, 0, 0, tc.binding)
			h.replay(t, tc.trace)
			h.ExpectOutput(tc.want)
			simtest.AssertNoneHeld(t, h.Arb, h.Out)
		})
	}
}

func TestModifierLeadCancel(t *testing.T) {
	for _, path := range []string{"remove", "pause", "reload", "exit"} {
		t.Run(path, func(t *testing.T) {
			h := newHarness(t, 0, 0, leadTap)
			h.s.Handle(input.Event{Kind: input.ButtonDown, Device: 7, Control: "east"})
			h.at(t, 60)
			var err error
			switch path {
			case "remove":
				h.s.Handle(input.Event{Kind: input.DeviceRemoved, Device: 7})
			case "pause":
				err = h.s.SetPaused(true)
			case "reload":
				err = h.s.Reload(compile(t, leadHold), 2)
			case "exit":
				err = h.s.ReleaseAllForExit()
			}
			if err != nil {
				t.Fatal(err)
			}
			h.Clock.Set(clock.Time(400 * ms))
			h.s.Advance()
			h.ExpectOutput("+LAlt@0 -LAlt@60")
			simtest.AssertNoneHeld(t, h.Arb, h.Out)
		})
	}
}

func TestModifierLeadDisconnectDuringMain(t *testing.T) {
	for _, binding := range []string{leadTap, leadHold} {
		h := newHarness(t, 0, 0, binding)
		h.s.Handle(input.Event{Kind: input.ButtonDown, Device: 7, Control: "east"})
		h.at(t, 150)
		h.s.Advance()
		h.at(t, 160)
		h.s.Handle(input.Event{Kind: input.DeviceRemoved, Device: 7})
		h.Clock.Set(clock.Time(400 * ms))
		h.s.Advance()
		h.ExpectOutput("+LAlt@0 +V@150 -V@160 -LAlt@160")
		simtest.AssertNoneHeld(t, h.Arb, h.Out)
	}
}
