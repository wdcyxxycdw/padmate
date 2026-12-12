package engine_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wdcyxxycdw/padmate/daemon/internal/clock"
	"github.com/wdcyxxycdw/padmate/daemon/internal/control"
	"github.com/wdcyxxycdw/padmate/daemon/internal/engine"
	"github.com/wdcyxxycdw/padmate/daemon/internal/keys"
)

// Tests of the sticky function key (ADR-0012): with the setting on, a tap of
// the function key leaves its set pending for the next press of a control,
// which looks its binding up in the function set as if the key were held and
// uses the pending set up. The timeout, the second tap, the exit paths and
// what the controls see while the set is pending are covered here; the
// function key held down keeps working as before.

// stickyProfile has base bindings for south, east, west (tap and hold),
// north (tap and double tap), dpad.up, back and rightshoulder, which holds the
// key hints, and a function set that rebinds south, west and north, blocks
// dpad.up, binds back, and leaves east alone.
const stickyProfile = `{"schemaVersion":1,"name":"sticky","layers":{
 "base":{
  "south":{"label":"Undo","press":{"type":"keys","keys":"A","mode":"hold"}},
  "east":{"label":"Space","press":{"type":"keys","keys":"B","mode":"hold"}},
  "west":{"tap":{"type":"keys","keys":"C","mode":"tap"},"hold":{"type":"keys","keys":"D","mode":"hold"}},
  "north":{"tap":{"type":"keys","keys":"N","mode":"tap"},"doubleTap":{"type":"keys","keys":"M","mode":"tap"}},
  "dpad.up":{"press":{"type":"keys","keys":"U","mode":"hold"}},
  "back":{"label":"Paste","press":{"type":"keys","keys":"V","mode":"hold"}},
  "rightshoulder":{"press":{"type":"hud","op":"hints"}},
  "start":{"press":{"type":"keys","keys":"S","mode":"hold"}}
 }},
 "functionSet":{
  "south":{"label":"Redo","press":{"type":"keys","keys":"F1","mode":"hold"}},
  "west":{"tap":{"type":"keys","keys":"F2","mode":"tap"},"hold":{"type":"keys","keys":"F3","mode":"hold"}},
  "north":{"tap":{"type":"keys","keys":"F5","mode":"tap"},"doubleTap":{"type":"keys","keys":"F6","mode":"tap"}},
  "dpad.up":{"block":true},
  "back":{"label":"Copy","press":{"type":"keys","keys":"F7","mode":"hold"}}
 }}`

const stickyTimeout = 2 * time.Second

// stickyOut is a recorder that also counts what is held, so that a test can
// check that nothing is left down.
type stickyOut struct {
	*recorder
	held map[string]int
}

func (o *stickyOut) Down(own engine.OwnerID, c keys.Chord, minPress time.Duration) {
	o.held[own.String()+" "+c.String()]++
	o.recorder.Down(own, c, minPress)
}

func (o *stickyOut) Up(own engine.OwnerID, c keys.Chord) {
	k := own.String() + " " + c.String()
	if o.held[k] == 0 {
		panic("Up of " + k + ", which is not held")
	}
	if o.held[k]--; o.held[k] == 0 {
		delete(o.held, k)
	}
	o.recorder.Up(own, c)
}

// stickyRig is an Engine with the sticky function key on, whose output and
// decisions are recorded.
type stickyRig struct {
	t   *testing.T
	e   *engine.Engine
	out *stickyOut
	ds  []engine.Decision
}

// newSticky compiles src with function key fn and sets the sticky timeout. At
// the end of the test nothing may be held, and CancelAll leaves nothing
// pending and no deadline.
func newSticky(t *testing.T, src string, fn control.Control, timeout time.Duration) *stickyRig {
	t.Helper()
	s := &stickyRig{t: t, out: &stickyOut{recorder: &recorder{}, held: map[string]int{}}}
	s.e = engine.New(compileFn(t, src, fn), s.out, engine.Options{Trace: func(d engine.Decision) { s.ds = append(s.ds, d) }})
	s.e.SetFunctionKeySticky(0, timeout)
	t.Cleanup(func() {
		if len(s.out.held) != 0 {
			t.Errorf("%v held at the end", s.out.held)
		}
		s.e.CancelAll(clock.Time(time.Hour))
		if s.e.FunctionPending() {
			t.Error("the function set is pending after CancelAll")
		}
		if d, ok := s.e.NextDeadline(); ok {
			t.Errorf("deadline %v after CancelAll", d)
		}
	})
	return s
}

func (s *stickyRig) run(script string) {
	s.t.Helper()
	runJoyCon(s.t, s.e, s.out.recorder, script)
}

// take returns what was sent since the last call.
func (s *stickyRig) take() string {
	got := s.out.String()
	s.out.out = nil
	return got
}

// briefs returns the decisions since the last call, as brief writes them.
func (s *stickyRig) briefs() []string {
	var out []string
	for _, d := range s.ds {
		out = append(out, brief(d))
	}
	s.ds = nil
	return out
}

func (s *stickyRig) wantPending(when string, want bool) {
	s.t.Helper()
	if got := s.e.FunctionPending(); got != want {
		s.t.Errorf("%s: FunctionPending() = %t; want %t", when, got, want)
	}
	if got := s.e.View().FunctionPending; got != want {
		s.t.Errorf("%s: View().FunctionPending = %t; want %t", when, got, want)
	}
}

// The first press of another control after a tap of the function key uses the
// function set, with every gesture, and only that one.
func TestFunctionKeySticky(t *testing.T) {
	const tapKey = "+start@0 -start@10 "
	for _, tc := range []struct{ name, steps, want string }{
		{"press", tapKey + "+south@100 -south@110", "@100 down decl/1 F1, @110 up decl/1 F1"},
		{"the key held long before it is let go", "+start@0 -start@1000 +south@1100 -south@1110", "@1100 down decl/1 F1, @1110 up decl/1 F1"},
		{"tap", tapKey + "+west@100 -west@110 wait@500", "@110 tap decl/1 F2 20ms"},
		{"hold", tapKey + "+west@100 wait@500 -west@600", "@350 down decl/1 F3, @600 up decl/1 F3"},
		{"double tap, the second tap is in the set too", tapKey + "+north@100 -north@110 +north@200 -north@210 wait@600", "@210 tap decl/1 F6 20ms"},
		{"a single tap waiting for a double tap", tapKey + "+north@100 -north@110 wait@600", "@330 tap decl/1 F5 20ms"},
		{"only the next key", tapKey + "+south@100 -south@110 +south@200 -south@210", "@100 down decl/1 F1, @110 up decl/1 F1, @200 down decl/2 A, @210 up decl/2 A"},
		{"a double tap is not followed by a second one in the set", tapKey + "+north@100 -north@110 +north@200 -north@210 wait@600 +north@700 -north@710 wait@1000", "@210 tap decl/1 F6 20ms, @930 tap decl/2 N 20ms"},
		{"a control the set lacks uses up the pending set", tapKey + "+east@100 -east@110 +south@200 -south@210", "@100 down decl/1 B, @110 up decl/1 B, @200 down decl/2 A, @210 up decl/2 A"},
		{"a block binding uses it up too", tapKey + "+dpad.up@100 -dpad.up@110 +south@200 -south@210", "@200 down decl/2 A, @210 up decl/2 A"},
		{"another center key is an ordinary control", tapKey + "+back@100 -back@110 +south@200 -south@210", "@100 down decl/1 F7, @110 up decl/1 F7, @200 down decl/2 A, @210 up decl/2 A"},
		{"the release of a key pressed before does not use it", "+east@0 +start@10 -east@20 -start@30 +south@40 -south@50", "@0 down decl/1 B, @20 up decl/1 B, @40 down decl/2 F1, @50 up decl/2 F1"},
		{"the release of the key pressed under it keeps the set", tapKey + "+south@100 +east@110 -south@120 -east@130", "@100 down decl/1 F1, @110 down decl/2 B, @120 up decl/1 F1, @130 up decl/2 B"},
		{"no tap before the next press", "+south@0 -south@10 +south@20 -south@30", "@0 down decl/1 A, @10 up decl/1 A, @20 down decl/2 A, @30 up decl/2 A"},
		{"two taps in a row cancel, a third one sets it again", tapKey + "+start@20 -start@30 +start@40 -start@50 +south@60 -south@70", "@60 down decl/1 F1, @70 up decl/1 F1"},
		{"the timeout counts from the release", "+start@0 -start@1500 +south@3000 -south@3010", "@3000 down decl/1 F1, @3010 up decl/1 F1"},
		{"the timeout is over", tapKey + "+south@2010 -south@2020", "@2010 down decl/1 A, @2020 up decl/1 A"},
		{"the timeout is over, long after", tapKey + "wait@5000 +south@6000 -south@6010", "@6000 down decl/1 A, @6010 up decl/1 A"},
		{"just before the timeout", tapKey + "+south@2009 -south@2020", "@2009 down decl/1 F1, @2020 up decl/1 F1"},
		{"a tap after a timeout sets it again", tapKey + "wait@3000 +start@3100 -start@3110 +south@3200 -south@3210", "@3200 down decl/1 F1, @3210 up decl/1 F1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
			s.run(tc.steps)
			if got := s.take(); got != tc.want {
				t.Errorf("sent %q; want %q", got, tc.want)
			}
		})
	}
}

// Holding the function key works as it always did: what is pressed while it is
// down uses the set, and letting it go leaves nothing pending.
func TestFunctionKeyStickyHeldKeyIsUnchanged(t *testing.T) {
	for _, tc := range []struct{ name, steps, want string }{
		{"held across a press", "+start@0 +south@10 -south@20 -start@30 +south@40 -south@50", "@10 down decl/1 F1, @20 up decl/1 F1, @40 down decl/2 A, @50 up decl/2 A"},
		{"held across a press that is let go after the key", "+start@0 +south@10 -start@20 -south@30 +south@40 -south@50", "@10 down decl/1 F1, @30 up decl/1 F1, @40 down decl/2 A, @50 up decl/2 A"},
		{"a press of a control the set lacks ends the tap", "+start@0 +east@10 -east@20 -start@30 +south@40 -south@50", "@10 down decl/1 B, @20 up decl/1 B, @40 down decl/2 A, @50 up decl/2 A"},
		{"pending, the key pressed again and then another control: the old use", "+start@0 -start@10 +start@20 +south@30 -south@40 -start@50 +south@60 -south@70", "@30 down decl/1 F1, @40 up decl/1 F1, @60 down decl/2 A, @70 up decl/2 A"},
		{"pending, the key pressed again and held long", "+start@0 -start@10 +start@20 wait@3000 -start@3010 +south@3020 -south@3030", "@3020 down decl/1 A, @3030 up decl/1 A"},
		{"pending, the key pressed again, a press of a control the set lacks", "+start@0 -start@10 +start@20 +east@30 -east@40 -start@50 +south@60 -south@70", "@30 down decl/1 B, @40 up decl/1 B, @60 down decl/2 A, @70 up decl/2 A"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
			s.run(tc.steps)
			if got := s.take(); got != tc.want {
				t.Errorf("sent %q; want %q", got, tc.want)
			}
			s.wantPending("at the end", false)
		})
	}
}

// With the setting off a tap of the function key does what it always did:
// nothing pends, no deadline is set and the decisions are the function ones.
func TestFunctionKeyStickyOff(t *testing.T) {
	for name, set := range map[string]func(s *stickyRig){
		"never on":       func(*stickyRig) {},
		"turned off":     func(s *stickyRig) { s.e.SetFunctionKeySticky(0, 0) },
		"a negative one": func(s *stickyRig) { s.e.SetFunctionKeySticky(0, -time.Second) },
	} {
		t.Run(name, func(t *testing.T) {
			s := newSticky(t, stickyProfile, control.Start, 0)
			set(s)
			if got := s.e.FunctionKeySticky(); got != 0 {
				t.Errorf("FunctionKeySticky() = %v", got)
			}
			s.run("+start@0 -start@10")
			s.wantPending("after a tap", false)
			if d, ok := s.e.NextDeadline(); ok {
				t.Errorf("deadline %v after a tap", d)
			}
			s.run("+south@100 -south@110")
			if got, want := s.take(), "@100 down decl/1 A, @110 up decl/1 A"; got != want {
				t.Errorf("sent %q; want %q", got, want)
			}
			want := []string{"@0 start down function", "@10 start up function", "@100 south down dispatch A Undo", "@110 south up release A Undo"}
			if got := s.briefs(); !slices.Equal(got, want) {
				t.Errorf("decisions\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
	t.Run("held", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, 0)
		s.run("+start@0 +south@10 -south@20 -start@30")
		if got, want := s.take(), "@10 down decl/1 F1, @20 up decl/1 F1"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
}

// The decisions of a sticky function key: the key's own edges, the end of a
// pending set, and the press that uses it up (level function:start).
func TestFunctionKeyStickyDecisions(t *testing.T) {
	t.Run("used", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10 +south@100 -south@110 +south@200 -south@210")
		want := []string{
			"@0 start down function",
			"@10 start up sticky",
			"@100 south down dispatch F1 Redo",
			"@110 south up release F1 Redo",
			"@200 south down dispatch A Undo",
			"@210 south up release A Undo",
		}
		if got := s.briefs(); !slices.Equal(got, want) {
			t.Fatalf("decisions\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})
	t.Run("fields", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10 +south@100 -south@110")
		if len(s.ds) != 4 {
			t.Fatalf("%d decisions", len(s.ds))
		}
		up, press := s.ds[1], s.ds[2]
		if up.Reason != engine.ReasonSticky || up.Edge != engine.EdgeUp || up.Control != control.Start || up.T != timeAt(10) ||
			up.Cycle != 0 || up.Level != "" || up.Binding != nil || up.Action != nil || up.Owner != (engine.OwnerID{}) {
			t.Errorf("sticky decision %+v", up)
		}
		if j := up.String(); j != `{"t":10,"control":"start","edge":"up","cycle":0,"reason":"sticky"}` {
			t.Errorf("JSON %s", j)
		}
		if press.Level != "function:start" || press.Binding == nil || press.Binding.ID != "/functionSet/south" || press.Reason != engine.ReasonDispatch {
			t.Errorf("press decision %+v", press)
		}
	})
	t.Run("timeout", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10 wait@5000")
		want := []string{"@0 start down function", "@10 start up sticky", "@2010 start sticky"}
		if got := s.briefs(); !slices.Equal(got, want) {
			t.Fatalf("decisions\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		s.wantPending("after the timeout", false)
		if d, ok := s.e.NextDeadline(); ok {
			t.Errorf("deadline %v after the timeout", d)
		}
	})
	t.Run("timeout decision", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10 wait@5000")
		d := s.ds[2]
		if d.T != timeAt(2010) || d.Edge != engine.EdgeNone || d.Control != control.Start || d.Reason != engine.ReasonSticky || d.Cycle != 0 {
			t.Errorf("timeout decision %+v", d)
		}
		if j := d.String(); j != `{"t":2010,"control":"start","cycle":0,"reason":"sticky"}` {
			t.Errorf("JSON %s", j)
		}
	})
	t.Run("a second tap cancels", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10 +start@20 -start@30 wait@5000")
		want := []string{"@0 start down function", "@10 start up sticky", "@20 start down function", "@30 start up function"}
		if got := s.briefs(); !slices.Equal(got, want) {
			t.Fatalf("decisions\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})
	t.Run("held across a press", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 +south@10 -south@20 -start@30 wait@5000")
		want := []string{"@0 start down function", "@10 south down dispatch F1 Redo", "@20 south up release F1 Redo", "@30 start up function"}
		if got := s.briefs(); !slices.Equal(got, want) {
			t.Fatalf("decisions\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})
	t.Run("pause", func(t *testing.T) {
		// A tap while paused is a function edge, not a sticky one.
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("pause@0 +start@5 -start@10 resume@20 wait@5000")
		for _, d := range s.ds {
			if d.Reason == engine.ReasonSticky {
				t.Errorf("sticky decision %s while paused", d)
			}
		}
	})
}

// A press that arrives at or after the deadline, before Apply ran for it, finds
// the set over (the clock is only moved by Apply in the daemon, but a press
// can be stepped first), and one 1 ns before it still finds it pending.
func TestFunctionKeyStickyDeadlineBoundary(t *testing.T) {
	step := func(s *stickyRig, c control.Control, down bool, at clock.Time) {
		s.out.now = at
		s.e.Step(engine.Input{T: at, Kind: engine.InputButton, Control: c, Down: down})
	}
	for _, tc := range []struct {
		name   string
		offset time.Duration // from the deadline
		want   string
		level  string
		sticky bool // a sticky decision for the timeout comes first
	}{
		{"1 ns before", -1, "F1", "function:start", false},
		{"at the deadline", 0, "A", "base", true},
		{"1 ns after", 1, "A", "base", true},
		{"long after", time.Minute, "A", "base", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
			s.run("+start@0 -start@10")
			s.ds = nil
			dl, ok := s.e.NextDeadline()
			if !ok || dl != timeAt(10).Add(stickyTimeout) {
				t.Fatalf("NextDeadline() = %v, %t; want the release plus the timeout", dl, ok)
			}
			at := dl.Add(tc.offset)
			step(s, control.South, true, at)
			step(s, control.South, false, at.Add(time.Millisecond))
			if got := s.take(); !strings.Contains(got, "down decl/1 "+tc.want) {
				t.Errorf("sent %q; want %s", got, tc.want)
			}
			var press *engine.Decision
			var sticky []engine.Decision
			for i, d := range s.ds {
				switch {
				case d.Reason == engine.ReasonSticky:
					sticky = append(sticky, d)
				case d.Reason == engine.ReasonDispatch && press == nil:
					press = &s.ds[i]
				}
			}
			if press == nil || press.Level != tc.level {
				t.Errorf("press decision %+v; want level %q", press, tc.level)
			}
			if tc.sticky {
				// The timeout is decided when the press finds it over, at its deadline.
				if len(sticky) != 1 || sticky[0].T != dl || sticky[0].Edge != engine.EdgeNone {
					t.Errorf("sticky decisions %v; want one at %v", sticky, dl)
				}
			} else if len(sticky) != 0 {
				t.Errorf("sticky decisions %v", sticky)
			}
			s.wantPending("after the press", false)
			// Apply after it finds nothing more to do.
			n := len(s.ds)
			s.e.Apply(dl.Add(time.Hour))
			if len(s.ds) != n {
				t.Errorf("Apply decided %d more", len(s.ds)-n)
			}
			if d, ok := s.e.NextDeadline(); ok {
				t.Errorf("deadline %v left", d)
			}
		})
	}
}

// The deadline is the one the engine reports: it is in NextDeadline while
// the set is pending, and the Apply of it ends the set.
func TestFunctionKeyStickyDeadline(t *testing.T) {
	s := newSticky(t, stickyProfile, control.Start, 700*time.Millisecond)
	if got := s.e.FunctionKeySticky(); got != 700*time.Millisecond {
		t.Errorf("FunctionKeySticky() = %v", got)
	}
	if d, ok := s.e.NextDeadline(); ok {
		t.Fatalf("deadline %v before any tap", d)
	}
	s.run("+start@0")
	if d, ok := s.e.NextDeadline(); ok {
		t.Fatalf("deadline %v with the key down", d)
	}
	s.wantPending("key down", false)
	s.run("-start@100")
	s.wantPending("tapped", true)
	if d, ok := s.e.NextDeadline(); !ok || d != timeAt(800) {
		t.Fatalf("NextDeadline() = %v, %t; want 800 ms", d, ok)
	}
	// An earlier deadline of another control comes first.
	s.run("+west@200")
	s.wantPending("a press uses it", false)
	if d, ok := s.e.NextDeadline(); !ok || d != timeAt(450) {
		t.Fatalf("NextDeadline() = %v, %t; want west's hold at 450 ms", d, ok)
	}
	s.run("-west@210 wait@1000")
	s.take()
	s.run("+start@2000 -start@2010")
	s.e.Apply(timeAt(2709))
	s.wantPending("1 ms before", true)
	s.e.Apply(timeAt(2710))
	s.wantPending("at the deadline", false)
	if got := s.briefs(); got[len(got)-1] != "@2710 start sticky" {
		t.Errorf("decisions %q", got)
	}
}

// Another timeout: the setting follows SetFunctionKeySticky.
func TestSetFunctionKeySticky(t *testing.T) {
	t.Run("same value does nothing", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10")
		s.e.SetFunctionKeySticky(timeAt(20), stickyTimeout)
		s.wantPending("same value", true)
		s.run("+south@30 -south@40")
		if got, want := s.take(), "@30 down decl/1 F1, @40 up decl/1 F1"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("another value clears it", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10")
		s.e.SetFunctionKeySticky(timeAt(20), 5*time.Second)
		s.wantPending("another value", false)
		if d, ok := s.e.NextDeadline(); ok {
			t.Errorf("deadline %v", d)
		}
		s.run("+south@30 -south@40")
		if got, want := s.take(), "@30 down decl/1 A, @40 up decl/1 A"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
		// The new timeout is used.
		s.run("+start@100 -start@110 +south@4000 -south@4010")
		if got, want := s.take(), "@4000 down decl/2 F1, @4010 up decl/2 F1"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("off clears it", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10")
		s.e.SetFunctionKeySticky(timeAt(20), 0)
		s.wantPending("off", false)
		if got := s.e.FunctionKeySticky(); got != 0 {
			t.Errorf("FunctionKeySticky() = %v", got)
		}
		s.run("+south@30 -south@40 +start@50 -start@60 +south@70 -south@80")
		if got, want := s.take(), "@30 down decl/1 A, @40 up decl/1 A, @70 down decl/2 A, @80 up decl/2 A"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("off while the key is down, a tap in progress", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0")
		s.e.SetFunctionKeySticky(timeAt(5), 0)
		s.run("-start@10 +south@20 -south@30")
		if got, want := s.take(), "@20 down decl/1 A, @30 up decl/1 A"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
		s.wantPending("after the release", false)
	})
	t.Run("changed while the key is down", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0")
		s.e.SetFunctionKeySticky(timeAt(5), time.Second)
		s.run("-start@10 +south@20 -south@30")
		if got, want := s.take(), "@20 down decl/1 A, @30 up decl/1 A"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("on while the key is down", func(t *testing.T) {
		// The tap was not counted from the key going down: it leaves nothing.
		s := newSticky(t, stickyProfile, control.Start, 0)
		s.run("+start@0")
		s.e.SetFunctionKeySticky(timeAt(5), stickyTimeout)
		s.run("-start@10")
		s.wantPending("on while down", false)
		s.run("+start@20 -start@30 +south@40 -south@50")
		if got, want := s.take(), "@40 down decl/1 F1, @50 up decl/1 F1"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
}

// Every path that ends what is held also ends a pending set and a tap in
// progress.
func TestFunctionKeyStickyExitPaths(t *testing.T) {
	back := compileFn(t, stickyProfile, control.Back)
	same := compileFn(t, stickyProfile, control.Start)
	for _, tc := range []struct {
		name string
		exit func(e *engine.Engine)
	}{
		{"CancelAll", func(e *engine.Engine) { e.CancelAll(timeAt(15)) }},
		{"Pause and Resume", func(e *engine.Engine) { e.Pause(timeAt(15)); e.Resume() }},
		{"Reload of the same function key", func(e *engine.Engine) { e.Reload(timeAt(15), same) }},
		{"Reload with another function key", func(e *engine.Engine) { e.Reload(timeAt(15), back) }},
		{"Reset", func(e *engine.Engine) { e.Reset(timeAt(15)) }},
		{"SetFunctionKeySticky of another time", func(e *engine.Engine) { e.SetFunctionKeySticky(timeAt(15), time.Second) }},
		{"SetFunctionKeySticky off", func(e *engine.Engine) { e.SetFunctionKeySticky(timeAt(15), 0) }},
	} {
		t.Run(tc.name+"/pending", func(t *testing.T) {
			s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
			s.run("+start@0 -start@10")
			s.wantPending("after the tap", true)
			tc.exit(s.e)
			s.wantPending("after the exit", false)
			if d, ok := s.e.NextDeadline(); ok {
				t.Errorf("deadline %v after the exit", d)
			}
			s.out.now = timeAt(30)
			s.run("+south@30 -south@35")
			if got, want := s.take(), "@30 down decl/1 A, @35 up decl/1 A"; got != want {
				t.Errorf("sent %q; want %q", got, want)
			}
			if got := s.e.View().FunctionKey; got != control.Invalid {
				t.Errorf("function key held %v", got)
			}
		})
		t.Run(tc.name+"/key down", func(t *testing.T) {
			// The key is down, a tap in progress: its release leaves nothing.
			s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
			s.run("+start@0")
			tc.exit(s.e)
			s.run("-start@20")
			s.wantPending("after the release", false)
			if d, ok := s.e.NextDeadline(); ok {
				t.Errorf("deadline %v after the release", d)
			}
			s.run("+south@30 -south@35")
			if got, want := s.take(), "@30 down decl/1 A, @35 up decl/1 A"; got != want {
				t.Errorf("sent %q; want %q", got, want)
			}
		})
		t.Run(tc.name+"/pending, the key down again", func(t *testing.T) {
			// A second tap in progress that cancels: no set after the exit.
			s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
			s.run("+start@0 -start@10 +start@12")
			tc.exit(s.e)
			s.run("-start@20 +south@30 -south@35")
			if got, want := s.take(), "@30 down decl/1 A, @35 up decl/1 A"; got != want {
				t.Errorf("sent %q; want %q", got, want)
			}
		})
	}
	t.Run("a multi-tap window opened by a sticky press is dropped", func(t *testing.T) {
		for name, exit := range map[string]func(e *engine.Engine){
			"CancelAll": func(e *engine.Engine) { e.CancelAll(timeAt(150)) },
			"Reload":    func(e *engine.Engine) { e.Reload(timeAt(150), same) },
			"Reset":     func(e *engine.Engine) { e.Reset(timeAt(150)) },
		} {
			t.Run(name, func(t *testing.T) {
				s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
				s.run("+start@0 -start@10 +north@100 -north@110")
				exit(s.e)
				s.take()
				// north is a plain control again: a single tap, then another one.
				s.run("+north@200 -north@210 wait@1000")
				if got, want := s.take(), "@430 tap decl/2 N 20ms"; got != want {
					t.Errorf("sent %q; want %q", got, want)
				}
			})
		}
	})
	t.Run("a pending set is not a held key", func(t *testing.T) {
		// The exit paths have nothing to release for it.
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10")
		if got := s.take(); got != "" || len(s.out.held) != 0 {
			t.Errorf("a pending set sent %q and holds %v", got, s.out.held)
		}
	})
}

// A press that uses the pending set up keeps the set's binding for the whole
// cycle: the release goes to the binding the press chose, through every exit.
func TestFunctionKeyStickyCycleKeepsItsSet(t *testing.T) {
	s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
	s.run("+start@0 -start@10 +south@20")
	s.e.CancelAll(timeAt(25))
	for k := range s.out.held {
		delete(s.out.held, k)
	}
	s.run("-south@30")
	if got, want := s.take(), "@20 down decl/1 F1"; got != want {
		t.Errorf("sent %q; want %q", got, want)
	}
	s.run("+south@40 -south@50")
	if got, want := s.take(), "@40 down decl/2 A, @50 up decl/2 A"; got != want {
		t.Errorf("sent %q; want %q", got, want)
	}
}

// guide is never mapped, a stick that moves no control, and the release of any
// control, do not use the pending set up.
func TestFunctionKeyStickyOnlyPressesOfControlsUseIt(t *testing.T) {
	t.Run("guide", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10 +guide@50 -guide@60")
		s.wantPending("after guide", true)
		s.run("+south@100 -south@110")
		if got, want := s.take(), "@100 down decl/1 F1, @110 up decl/1 F1"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("guide while the key is down", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 +guide@5 -guide@6 -start@10 +south@100 -south@110")
		if got, want := s.take(), "@100 down decl/1 F1, @110 up decl/1 F1"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("a stick with no binding", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10")
		for i, v := range []int16{100, 20000, 32767, 0} {
			s.e.Step(engine.Input{T: timeAt(20 + i), Kind: engine.InputAxis, Axis: control.LeftX, Value: v})
		}
		s.wantPending("after the stick", true)
		s.run("+south@100 -south@110")
		if got, want := s.take(), "@100 down decl/1 F1, @110 up decl/1 F1"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("a release", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		// A release of a control that is not down is spurious and uses nothing.
		s.run("+start@0 -start@10 -east@20")
		s.wantPending("after a stray release", true)
	})
}

// The set is pending as far as everything that reads the lookup is
// concerned: View, InputScope and the key hints.
func TestFunctionKeyStickyView(t *testing.T) {
	t.Run("View and InputScope", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		scopes := func() string {
			return strings.Join([]string{s.e.InputScope(control.South), s.e.InputScope(control.East)}, ",")
		}
		if got := scopes(); got != "base,base" {
			t.Errorf("scopes %s before the tap", got)
		}
		s.run("+start@0")
		s.wantPending("key down", false)
		if got := s.e.View().FunctionKey; got != control.Start {
			t.Errorf("FunctionKey = %v with the key down", got)
		}
		if got := scopes(); got != "global,base" {
			t.Errorf("scopes %s with the key down", got)
		}
		s.run("-start@10")
		s.wantPending("tapped", true)
		if got := s.e.View().FunctionKey; got != control.Invalid {
			t.Errorf("FunctionKey = %v while pending", got)
		}
		if got := s.e.ActiveFunctionKey(); got != control.Invalid {
			t.Errorf("ActiveFunctionKey() = %v while pending", got)
		}
		if got := scopes(); got != "global,base" {
			t.Errorf("scopes %s while pending", got)
		}
		if got := s.e.View().ProgramFunctionKey; got != control.Start {
			t.Errorf("ProgramFunctionKey = %v", got)
		}
		s.run("+south@100")
		s.wantPending("used", false)
		if got := scopes(); got != "base,base" {
			t.Errorf("scopes %s once it is used", got)
		}
		s.run("-south@110 +start@200 -start@210 wait@5000")
		s.wantPending("timed out", false)
		if got := scopes(); got != "base,base" {
			t.Errorf("scopes %s after the timeout", got)
		}
	})
	t.Run("cancel", func(t *testing.T) {
		s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
		s.run("+start@0 -start@10")
		s.run("+start@20")
		s.wantPending("the key pressed again", false)
		if got := s.e.InputScope(control.South); got != "global" {
			t.Errorf("InputScope(south) = %q with the key held", got)
		}
		s.run("-start@30")
		s.wantPending("canceled", false)
		if got := s.e.InputScope(control.South); got != "base" {
			t.Errorf("InputScope(south) = %q after the cancel", got)
		}
	})
}

// The key hints show the function set while it is pending and the normal
// lists again once it is used up, canceled or over.
func TestFunctionKeyStickyHints(t *testing.T) {
	const (
		normal   = "on:south=Undo | east=Space | west=C | north=N | back=Paste | dpad.up=U"
		underSet = "on:south=Redo | east=Space | west=F2 | north=F5 | back=Copy"
	)
	newHints := func(t *testing.T) *hsim {
		h := newHsim(t, stickyProfile)
		h.e.SetFunctionKeySticky(0, stickyTimeout)
		return h
	}
	t.Run("used", func(t *testing.T) {
		h := newHints(t)
		h.press("rightshoulder")
		h.wantShown("hints on", normal)
		h.press("start")
		h.wantShown("the key down", underSet)
		h.release("start")
		h.wantShown("tapped", underSet)
		h.press("south")
		h.wantShown("used", normal)
		h.release("south")
		h.press("start")
		h.release("start")
		h.press("east")
		h.wantShown("used by a control the set lacks", normal)
		h.release("east")
		h.release("rightshoulder")
		h.wantShown("hints let go", "off")
		if got, want := h.out.String(), "@4 down decl/2 F1, @5 up decl/2 F1, @8 down decl/3 B, @9 up decl/3 B"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("timeout", func(t *testing.T) {
		h := newHints(t)
		h.press("rightshoulder")
		h.press("start")
		h.release("start")
		h.wantShown("tapped", underSet)
		h.step(stickyTimeout - 100*time.Millisecond)
		h.wantShown("before the timeout", underSet)
		h.step(200 * time.Millisecond)
		h.wantShown("after the timeout", normal)
	})
	t.Run("cancel", func(t *testing.T) {
		h := newHints(t)
		h.press("rightshoulder")
		h.press("start")
		h.release("start")
		h.press("start")
		h.wantShown("the key down again", underSet)
		h.release("start")
		h.wantShown("canceled", normal)
	})
	t.Run("held key does not stay", func(t *testing.T) {
		h := newHints(t)
		h.press("rightshoulder")
		h.press("start")
		h.press("south")
		h.release("south")
		h.release("start")
		h.wantShown("let go after a press", normal)
	})
	t.Run("hints held first, then an exit", func(t *testing.T) {
		// CancelAll and Pause end the hints action too, the setting does not.
		for _, tc := range []struct {
			name, after string
			exit        func(h *hsim)
		}{
			{"CancelAll", "off", func(h *hsim) { h.e.CancelAll(h.now) }},
			{"Pause", "off", func(h *hsim) { h.e.Pause(h.now); h.e.Resume() }},
			{"Setting off", normal, func(h *hsim) { h.e.SetFunctionKeySticky(h.now, 0) }},
			{"Setting changed", normal, func(h *hsim) { h.e.SetFunctionKeySticky(h.now, time.Second) }},
		} {
			h := newHints(t)
			h.press("rightshoulder")
			h.press("start")
			h.release("start")
			h.wantShown(tc.name+": pending", underSet)
			tc.exit(h)
			h.wantShown(tc.name+": after the exit", tc.after)
		}
	})
}

// A trigger or a shoulder as the function key (a single Joy-Con held upright,
// ADR-0017) is sticky too.
func TestFunctionKeyStickyJoyCon(t *testing.T) {
	for _, fn := range joyConKeys {
		name := fn.String()
		t.Run(name, func(t *testing.T) {
			tap := "+" + name + "@0 -" + name + "@10 "
			s := newSticky(t, joyConProfile, fn, stickyTimeout)
			s.run(tap + "+south@100 -south@110 +south@200 -south@210")
			if got, want := s.take(), "@100 down decl/1 F1, @110 up decl/1 F1, @200 down decl/2 A, @210 up decl/2 A"; got != want {
				t.Errorf("sent %q; want %q", got, want)
			}
			want := []string{"@0 " + name + " down function", "@10 " + name + " up sticky"}
			if got := s.briefs()[:2]; !slices.Equal(got, want) {
				t.Errorf("decisions %q; want %q", got, want)
			}
			// A second tap cancels.
			s.run("+" + name + "@300 -" + name + "@310 +" + name + "@320 -" + name + "@330 +south@340 -south@350")
			if got, want := s.take(), "@340 down decl/3 A, @350 up decl/3 A"; got != want {
				t.Errorf("after a cancel sent %q; want %q", got, want)
			}
			// The timeout.
			s.run("+" + name + "@400 -" + name + "@410 wait@3000 +south@3500 -south@3510")
			if got, want := s.take(), "@3500 down decl/4 A, @3510 up decl/4 A"; got != want {
				t.Errorf("after the timeout sent %q; want %q", got, want)
			}
			// Held: the old use.
			s.run("+" + name + "@4000 +south@4010 -south@4020 -" + name + "@4030 +south@4040 -south@4050")
			if got, want := s.take(), "@4010 down decl/5 F1, @4020 up decl/5 F1, @4040 down decl/6 A, @4050 up decl/6 A"; got != want {
				t.Errorf("held sent %q; want %q", got, want)
			}
			// The other controls that can be a function key use the set.
			for _, other := range []control.Control{control.LT, control.RT, control.LeftShoulder, control.RightShoulder} {
				if other == fn {
					continue
				}
				on := other.String()
				s := newSticky(t, joyConProfile, fn, stickyTimeout)
				s.run(tap + "+" + on + "@100 -" + on + "@110")
				plain := map[control.Control]string{control.LT: "F11", control.RT: "F12", control.LeftShoulder: "F13", control.RightShoulder: "F14"}[other]
				if got, want := s.take(), "@100 down decl/1 "+plain+", @110 up decl/1 "+plain; got != want {
					t.Errorf("%s: sent %q; want %q", on, got, want)
				}
			}
		})
	}
	t.Run("a trigger pressed deep", func(t *testing.T) {
		// Pulling the function trigger through its second stage is still a tap.
		s := newSticky(t, joyConProfile, control.LT, stickyTimeout)
		s.e.Step(engine.Input{T: timeAt(0), Kind: engine.InputAxis, Axis: control.LeftTrigger, Value: trigFull})
		s.e.Step(engine.Input{T: timeAt(10), Kind: engine.InputAxis, Axis: control.LeftTrigger, Value: 0})
		s.wantPending("after a full pull", true)
		s.run("+south@100 -south@110")
		if got, want := s.take(), "@100 down decl/1 F1, @110 up decl/1 F1"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("a full pull of the function trigger is a tap that cancels", func(t *testing.T) {
		s := newSticky(t, joyConProfile, control.LT, stickyTimeout)
		s.run("+lt@0 -lt@10")
		s.wantPending("tapped", true)
		s.e.Step(engine.Input{T: timeAt(20), Kind: engine.InputAxis, Axis: control.LeftTrigger, Value: trigFull})
		s.e.Step(engine.Input{T: timeAt(30), Kind: engine.InputAxis, Axis: control.LeftTrigger, Value: 0})
		if got := s.take(); got != "" {
			t.Errorf("sent %q", got)
		}
		s.wantPending("after the second pull", false)
		s.run("+south@100 -south@110")
		if got, want := s.take(), "@100 down decl/1 A, @110 up decl/1 A"; got != want {
			t.Errorf("sent %q; want %q", got, want)
		}
	})
	t.Run("hints", func(t *testing.T) {
		// The set of a trigger key is shown while pending, as for any key.
		s := newSticky(t, joyConProfile, control.RT, stickyTimeout)
		s.run("+rt@0 -rt@10")
		if got := s.e.InputScope(control.South); got != "global" {
			t.Errorf("InputScope(south) = %q while pending", got)
		}
	})
}

// Time only comes from the steps the engine is given: a tap and its timeout
// end at their virtual times.
func TestFunctionKeyStickyVirtualTime(t *testing.T) {
	s := newSticky(t, stickyProfile, control.Start, stickyTimeout)
	s.run("+start@0 -start@10 wait@100000")
	want := []string{"@0 start down function", "@10 start up sticky", "@2010 start sticky"}
	if got := s.briefs(); !slices.Equal(got, want) {
		t.Errorf("decisions %q; want %q", got, want)
	}
}

// A script's button handler that consumes a press (Options.Button) is a press
// of a control, and uses the set up like any press does; one that consumes the
// function key's edges is never asked.
func TestFunctionKeyStickyButtonCallback(t *testing.T) {
	var asked []control.Control
	r := &recorder{}
	e := engine.New(compileFn(t, stickyProfile, control.Start), r, engine.Options{Button: func(ev engine.ButtonEvent) bool {
		asked = append(asked, ev.Control)
		return false
	}})
	e.SetFunctionKeySticky(0, stickyTimeout)
	runDeadlines(t, e, r, "+start@0 -start@10 +south@100 -south@110")
	if slices.Contains(asked, control.Start) {
		t.Errorf("Button was asked about the function key: %v", asked)
	}
	if got, want := r.String(), "@100 down decl/1 F1, @110 up decl/1 F1"; got != want {
		t.Errorf("sent %q; want %q", got, want)
	}
}

// The sticky function key allocates nothing: its taps, the press that uses the
// set up, a cancel and the timeout, with and without a trace, paused or not.
func TestNoAllocsFunctionKeySticky(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector may allocate; the other CI jobs run this")
	}
	btn := func(c control.Control, down bool) engine.Input {
		return engine.Input{Kind: engine.InputButton, Control: c, Down: down}
	}
	steps := map[string][]engine.Input{
		"tap and use":    {btn(control.Start, true), btn(control.Start, false), btn(control.South, true), btn(control.South, false)},
		"tap and cancel": {btn(control.Start, true), btn(control.Start, false), btn(control.Start, true), btn(control.Start, false), btn(control.South, true), btn(control.South, false)},
		"held":           {btn(control.Start, true), btn(control.South, true), btn(control.South, false), btn(control.Start, false)},
		"tap, unbound":   {btn(control.Start, true), btn(control.Start, false), btn(control.East, true), btn(control.East, false)},
		"tap, guide":     {btn(control.Start, true), btn(control.Start, false), btn(control.Guide, true), btn(control.Guide, false), btn(control.South, true), btn(control.South, false)},
	}
	var decisions int
	for _, trace := range []func(engine.Decision){nil, func(engine.Decision) { decisions++ }} {
		name := map[bool]string{true: "no trace", false: "trace"}[trace == nil]
		out := &counter{}
		e := engine.New(compileLayers(t, stickyProfile), out, engine.Options{Trace: trace})
		e.SetFunctionKeySticky(0, stickyTimeout)
		var now clock.Time
		for _, paused := range []bool{false, true} {
			if paused {
				e.Pause(now)
			}
			for s, ins := range steps {
				if n := testing.AllocsPerRun(100, func() {
					for _, in := range ins {
						now = now.Add(time.Millisecond)
						in.T = now
						e.Step(in)
					}
					e.CancelAll(now)
				}); n != 0 {
					t.Errorf("%s: Step %s (paused %t): %v allocations", name, s, paused, n)
				}
			}
		}
		e.Resume()
		// The timeout, by Apply, and a press that comes after the deadline.
		if n := testing.AllocsPerRun(100, func() {
			now = now.Add(time.Millisecond)
			e.Step(btn(control.Start, true))
			now = now.Add(time.Millisecond)
			e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: control.Start, Down: false})
			if dl, ok := e.NextDeadline(); ok {
				now = max(now, dl)
				e.Apply(now)
			}
			e.CancelAll(now)
		}); n != 0 {
			t.Errorf("%s: the timeout: %v allocations", name, n)
		}
		if n := testing.AllocsPerRun(100, func() {
			now = now.Add(time.Millisecond)
			e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: control.Start, Down: true})
			now = now.Add(time.Millisecond)
			e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: control.Start, Down: false})
			now = now.Add(stickyTimeout)
			e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: control.South, Down: true})
			e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: control.South, Down: false})
		}); n != 0 {
			t.Errorf("%s: a press after the deadline: %v allocations", name, n)
		}
		if out.downs == 0 || out.ups == 0 {
			t.Errorf("%s: output %+v: the steps did not run", name, out)
		}
	}
	if decisions == 0 {
		t.Error("the trace saw no decisions")
	}
}
