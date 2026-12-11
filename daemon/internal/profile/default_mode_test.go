package profile

import (
	"strings"
	"testing"

	"github.com/wdcyxxycdw/padmate/daemon/internal/control"
	"github.com/wdcyxxycdw/padmate/daemon/internal/keys"
)

// TestDefaultMode checks the mode of a keys action that writes none, through
// Parse: press and hold hold a shortcut of modifiers only, Space alone, a
// mouse button, and anything with a repeat; they tap the rest. The other
// gestures always tap.
func TestDefaultMode(t *testing.T) {
	const (
		hold = ModeHold
		tap  = ModeTap
	)
	cases := []struct {
		keys string // JSON of the "keys" member
		want Mode
	}{
		{`"Shift"`, hold}, {`"LShift"`, hold}, {`"RCtrl"`, hold}, {`"Ctrl+Shift"`, hold},
		{`"Ctrl+Alt+Shift"`, hold}, {`"Win"`, hold}, {`"LWin"`, hold}, {`"Alt"`, hold},
		{`"shift"`, hold}, {`"CTRL+SHIFT"`, hold},
		{`"Space"`, hold}, {`"space"`, hold},
		{`"Ctrl+Space"`, tap}, {`"Shift+Space"`, tap},
		{`"A"`, tap}, {`"Ctrl+Z"`, tap}, {`"F5"`, tap}, {`"F13"`, tap},
		{`"WheelUp"`, tap}, {`"Ctrl+WheelUp"`, tap},
		{`"MouseLeft"`, hold}, {`"Ctrl+MouseLeft"`, hold}, {`"MouseRight"`, hold},
		{`"MouseMiddle"`, hold}, {`"MouseX1"`, hold}, {`"MouseX2"`, hold},
		{`"VolumeUp"`, tap},
		{`["Ctrl+K", "S"]`, tap}, {`["Shift"]`, tap}, {`["A"]`, tap},
	}
	gestures := []struct {
		name string
		g    Gesture
	}{
		{"press", GesturePress}, {"hold", GestureHold}, {"release", GestureRelease}, {"tap", GestureTap},
		{"doubleTap", GestureDoubleTap}, {"tripleTap", GestureTripleTap}, {"quadTap", GestureQuadTap},
	}
	parse := func(g, keysJSON, extra string) (*Action, string) {
		src := `{"schemaVersion": 1, "name": "t", "layers": {"base": {"south": {"` + g +
			`": {"type": "keys", "keys": ` + keysJSON + extra + `}}}}}`
		p, ds := Parse([]byte(src))
		if ds.HasErrors() {
			return nil, ds.Err().Error()
		}
		gesture, _ := gestureOf(g)
		return p.Layer("base").Binding(control.South).Action(gesture), ""
	}
	for _, tc := range cases {
		for _, g := range gestures {
			isSeq := strings.HasPrefix(tc.keys, "[")
			wantHold := tc.want == hold && (g.g == GesturePress || g.g == GestureHold)
			want := tap
			if wantHold {
				want = hold
			}
			a, errs := parse(g.name, tc.keys, "")
			if errs != "" {
				t.Errorf("%s %s: %s", g.name, tc.keys, errs)
				continue
			}
			if a.Mode != want {
				t.Errorf("%s %s: mode %v, want %v", g.name, tc.keys, a.Mode, want)
			}
			if got := DefaultMode(g.g, chordsOf(t, tc.keys)[0], isSeq, false); got != want {
				t.Errorf("DefaultMode(%s, %s) = %v, want %v", g.name, tc.keys, got, want)
			}
			// An explicit mode always wins, on a sequence and on a gesture after the release only tap is valid.
			for _, m := range []Mode{tap, hold} {
				if m == hold && (isSeq || (g.g != GesturePress && g.g != GestureHold)) {
					continue
				}
				a, errs := parse(g.name, tc.keys, `, "mode": "`+m.String()+`"`)
				if errs != "" {
					t.Errorf("%s %s mode %v: %s", g.name, tc.keys, m, errs)
				} else if a.Mode != m {
					t.Errorf("%s %s mode %v: got %v", g.name, tc.keys, m, a.Mode)
				}
			}
			// A repeat holds by default on a press or a hold; the style "tap"
			// makes the mode tap again. A mouse button cannot repeat, and a
			// sequence cannot repeat at all.
			if g.g != GesturePress && g.g != GestureHold {
				continue
			}
			mouse := strings.Contains(tc.keys, "Mouse")
			a, errs = parse(g.name, tc.keys, `, "repeat": {}`)
			switch {
			case isSeq:
				if errs == "" {
					t.Errorf("%s %s repeat: accepted a sequence repeat", g.name, tc.keys)
				}
			case mouse:
				if !strings.Contains(errs, MouseButtonRepeatMessage) {
					t.Errorf("%s %s repeat: error %q, want the mouse button repeat error", g.name, tc.keys, errs)
				}
			case errs != "":
				t.Errorf("%s %s repeat: %s", g.name, tc.keys, errs)
			case a.Mode != hold || a.Repeat == nil || a.Repeat.Style != RepeatTypematic:
				t.Errorf("%s %s repeat: mode %v repeat %+v, want hold typematic", g.name, tc.keys, a.Mode, a.Repeat)
			}
			if isSeq {
				continue
			}
			a, errs = parse(g.name, tc.keys, `, "repeat": {"style": "tap"}`)
			if errs != "" {
				t.Errorf("%s %s repeat tap: %s", g.name, tc.keys, errs)
			} else if a.Mode != tap || a.Repeat == nil || a.Repeat.Style != RepeatTap {
				t.Errorf("%s %s repeat tap: mode %v repeat %+v, want tap", g.name, tc.keys, a.Mode, a.Repeat)
			}
		}
	}
}

// TestDefaultModeOfASequenceIsValid pins the side effect of the default: a
// list of shortcuts on a press without a mode is tap, not an error; with
// mode "hold" it still is.
func TestDefaultModeOfASequenceIsValid(t *testing.T) {
	const prefix = `{"schemaVersion": 1, "name": "t", "layers": {"base": {"south": {"press": {"type": "keys", "keys": ["Ctrl+K", "S"]`
	p, ds := Parse([]byte(prefix + `}}}}}`))
	if ds.HasErrors() {
		t.Fatalf("no mode: %v", ds)
	}
	if a := p.Layer("base").Binding(control.South).Press; a.Mode != ModeTap || len(a.Sequence) != 2 {
		t.Errorf("press = %+v, want a tap sequence of 2", a)
	}
	if _, ds := Parse([]byte(prefix + `, "mode": "hold"}}}}}`)); !ds.HasErrors() {
		t.Error("a sequence with mode hold is accepted")
	}
}

// chordsOf parses the JSON of a "keys" member, a string or a list of strings.
func chordsOf(t *testing.T, j string) []keys.Chord {
	t.Helper()
	var out []keys.Chord
	for _, s := range strings.Split(strings.Trim(j, "[]"), ",") {
		c, err := keys.Parse(strings.Trim(strings.TrimSpace(s), `"`))
		if err != nil {
			t.Fatalf("keys.Parse(%s): %v", s, err)
		}
		out = append(out, c)
	}
	return out
}
