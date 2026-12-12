package engine_test

import (
	"strings"
	"testing"
	"time"

	"github.com/wdcyxxycdw/padmate/daemon/internal/clock"
	"github.com/wdcyxxycdw/padmate/daemon/internal/control"
	"github.com/wdcyxxycdw/padmate/daemon/internal/engine"
	"github.com/wdcyxxycdw/padmate/daemon/internal/keys"
	"github.com/wdcyxxycdw/padmate/daemon/internal/profile"
)

// fuzzProfile has every kind of action the rules allow (ARCHITECTURE
// §7.7) on the eight controls of fuzzControls: tap-mode taps and
// multi-taps, with and without a hold, press in hold and tap mode, press
// and hold holding the same chord, a press action next to a timeOnly tap
// and hold (so its release, a tap too, has an edge decision), typematic
// repeat on press and on hold, release, a tap-mode sequence, a sequence action
// and a text action (they hold nothing), a latch, the
// three interrupt policies, and layer hold and toggle of the overlay fn,
// which rebinds some of the controls. The function set rebinds more
// of them, with every kind of action it may hold.
const fuzzProfile = `{"schemaVersion": 0, "name": "fuzz", "layers": {
  "base": {
    "west": {"tap": {"type": "keys", "keys": "F13"}, "doubleTap": {"type": "keys", "keys": "F14"},
      "tripleTap": {"type": "keys", "keys": "F15"}, "quadTap": {"type": "keys", "keys": "F16"},
      "hold": {"type": "keys", "keys": "E", "mode": "hold"}},
    "north": {"press": {"type": "keys", "keys": "Shift"}, "tap": {"type": "keys", "keys": "B"},
      "hold": {"type": "keys", "keys": "Shift"}},
    "east": {"press": {"type": "keys", "keys": "A", "repeat": {"delayMs": 30, "rateHz": 50}}},
    "south": {"press": {"type": "keys", "keys": "Ctrl+Z", "mode": "tap"}, "doubleTap": {"type": "keys", "keys": "F24"},
      "release": {"type": "keys", "keys": "F17"}},
    "leftshoulder": {"press": {"type": "keys", "keys": ["Ctrl+K", "S"], "mode": "tap"}},
    "rightshoulder": {"latch": true, "press": {"type": "keys", "keys": "Ctrl"}, "release": {"type": "text", "text": "x"}},
    "dpad.up": {"policy": "timeOnly", "press": {"type": "keys", "keys": "F12", "mode": "hold"}, "tap": {"type": "keys", "keys": "F18"},
      "hold": {"type": "keys", "keys": "F19", "repeat": {"delayMs": 5, "rateHz": 100}}},
    "dpad.down": {"press": {"type": "sequence", "steps": [{"keys": "Ctrl+Y"}, {"wait": 5}, {"text": "ok"}]},
      "tap": {"type": "layer", "layer": "fn", "op": "toggle"}, "hold": {"type": "layer", "layer": "fn", "op": "hold"}}
  },
  "fn": {
    "west": {"press": {"type": "keys", "keys": "F20", "mode": "hold"}, "release": {"type": "keys", "keys": "F21"}},
    "south": {"doubleTap": {"type": "keys", "keys": "F22"}, "hold": {"type": "keys", "keys": "F23", "mode": "tap"}},
    "east": {"press": {"type": "keys", "keys": "A", "repeat": {"style": "tap", "delayMs": 0, "rateHz": 1000}},
      "doubleTap": {"type": "text", "text": "dt"}}
  }
}, "functionSet": {
  "west": {"press": {"type": "keys", "keys": "Shift"}},
  "east": {"press": {"type": "keys", "keys": "A", "repeat": {"delayMs": 20, "rateHz": 60}}},
  "north": {"tap": {"type": "keys", "keys": "F11"}, "hold": {"type": "keys", "keys": "F12", "mode": "hold"},
    "tripleTap": {"type": "sequence", "steps": [{"text": "t"}, {"wait": 1}]}},
  "south": {"press": {"type": "keys", "keys": ["Ctrl+K", "S"], "mode": "tap"}, "doubleTap": {"type": "keys", "keys": "F13"}},
  "dpad.up": {"policy": "timeOnly", "tap": {"type": "keys", "keys": "F18"}, "hold": {"type": "keys", "keys": "F19", "mode": "hold"}},
  "dpad.down": {"press": {"type": "layer", "layer": "fn", "op": "hold"}},
  "leftshoulder": {"press": {"type": "layer", "layer": "fn", "op": "toggle"}},
  "rightshoulder": {"block": true}
}}`

// fuzzStickies are the timeouts of the sticky function key that the operation
// 9 with a high nibble sets, by that nibble; index 0 is not used, and 0 turns
// it off.
var fuzzStickies = [16]time.Duration{
	0, time.Millisecond, 10 * time.Millisecond, 50 * time.Millisecond, 100 * time.Millisecond,
	200 * time.Millisecond, 250 * time.Millisecond, 400 * time.Millisecond, 500 * time.Millisecond,
	time.Second, 2 * time.Second, 5 * time.Second, 0, 3 * time.Millisecond, 30 * time.Millisecond, 0,
}

// fuzzControls are the controls FuzzGestures presses, by operation code.
var fuzzControls = [8]control.Control{
	control.West, control.North, control.East, control.South,
	control.LeftShoulder, control.RightShoulder, control.DpadUp, control.DpadDown,
}

// fuzzLatched is the chord of the latch binding, the only one that stays
// held after every control is released.
var fuzzLatched = keys.MustParse("Ctrl")

// FuzzGestures drives an Engine over fuzzProfile with random edges, waits,
// pauses, cancels, resets and reloads, and checks with a ledger that it
// never leaves a key held (invariant 1). Each byte is one
// operation: its low 4 bits select it.
//
//	0–7   press the control fuzzControls[op] if it is up, else release it;
//	      with the high bit set, Options.Button consumes the edge, as a
//	      script does: a consumed press leaves the control up in
//	      the engine, so its release is stale, and a consumed release ends
//	      the cycle without its tap or release action; with bit 6 set
//	      (0x40) it is a center key instead: start for an even op, back for
//	      an odd one, pressed if up, else released. The first program's
//	      function key is start and the second's back (ADR-0012), so
//	      the other one is an ordinary control that nothing binds
//	8     wait max(1, next byte) ms
//	9     wait until the next deadline; with a high nibble n other than 0 it
//	      sets the sticky function key instead, to fuzzStickies[n] (0 is off)
//	10    wait until 1 ms before the next deadline
//	11    wait (byte>>4)+1 ms
//	12    Pause, or Resume when paused
//	13    CancelAll
//	14    Reset (all controls are up again)
//	15    Reload, switching between two programs
//
// Waits run every deadline on the way at its time, as slot.Replay does.
// The ledger fails at an Up without a Down, a Repeat of a chord that is not
// held, a Repeat of a cycle whose control is physically up (the
// control of a cycle comes from the decisions), a Down, Tap or Repeat while
// paused, and a negative tap hold. After CancelAll, Pause, Reset and Reload
// it forgets what is held, as the slot's ReleaseOwners does. It also fails
// when the decisions about the edges themselves, the press decision of
// each press and the up decision of each release, do not come in the order
// the edges were stepped (ARCHITECTURE §7.7): a release that goes
// ahead of an earlier buffered press lets the keys and layers its cycle
// holds go before that press replays. Only the gesture decisions (tap,
// hold, multi-tap and release actions) may come earlier; an edge the
// engine drops, such as a buffered one at CancelAll, has none. At the end
// every control is released and every deadline run: then no further
// command may come, only the latch may hold a chord, and after CancelAll
// nothing is held and no deadline is left.
func FuzzGestures(f *testing.F) {
	// The programs differ in the function key too: start for the first, back for
	// the second, so a Reload changes it.
	progs := [2]*engine.Program{compileProfile(f, fuzzProfile), compileProfileFn(f, strings.Replace(fuzzProfile, `"name": "fuzz",`, `"name": "fuzz", "defaultLayer": "fn",`, 1), control.Back)}
	f.Add([]byte{0, 1, 2, 3, 4, 5})
	f.Add([]byte{7, 7, 1, 0, 2, 9, 3})
	f.Add([]byte{0, 8, 10, 0, 8, 240})                                    // the window of a single tap expires
	f.Add([]byte{0, 8, 10, 0, 8, 50, 0, 8, 10, 0, 8, 50, 0, 8, 10, 0, 9}) // triple tap, then its window
	f.Add([]byte{0, 8, 10, 0, 3, 8, 10, 3})                               // another press commits the tap
	f.Add([]byte{0, 8, 30, 3, 8, 20, 3, 8, 30, 0})                        // balanced: nested interrupt, replayed
	f.Add([]byte{0, 8, 30, 3, 8, 20, 0, 8, 30, 3})                        // balanced: rolling interrupt
	f.Add([]byte{1, 8, 10, 2, 8, 100, 2, 1})                              // holdPreferred: press Shift, hold Shift
	f.Add([]byte{6, 8, 10, 3, 3, 8, 50, 6, 9, 9})                         // timeOnly buffers both edges
	f.Add([]byte{6, 9, 9, 9, 9, 6})                                       // hold with repeat
	f.Add([]byte{5, 5, 8, 10, 5, 5, 5})                                   // latch, unlatch, latch
	f.Add([]byte{7, 9, 0, 0, 3, 9, 9, 3, 7, 7, 0, 0})                     // layer hold, then toggle
	f.Add([]byte{0, 8, 10, 12, 0, 12, 0, 0})                              // pause while pending
	f.Add([]byte{2, 8, 200, 13, 2, 2, 5, 5, 13})                          // cancel a repeat and a latch
	f.Add([]byte{2, 0, 14, 15, 2, 0, 15, 3, 3, 10, 9})                    // reset and reload
	f.Add([]byte("01&110"))                                               // a buffered release behind timeOnly
	f.Add([]byte{6, 0x81, 1, 1, 6, 1})                                    // consumed press: its stale release waits behind timeOnly
	f.Add([]byte{1, 8, 250, 6, 0x81, 9, 9, 6})                            // consumed release of a hold while timeOnly is pending
	f.Add([]byte{'0', '1', '&', 0xB1, '1', '0'})                          // the replay-in-order input, north's buffered release consumed
	f.Add([]byte{0x86, 1, 0x81, 1, 6})                                    // consumed press of the timeOnly control, consumed release of north
	f.Add([]byte{3, 6, 3, 3, 3, 9, 6})                                    // south's window waits for its press, buffered behind timeOnly
	f.Add([]byte{6, 3, 3, 8, 240, 3, 3, 9, 6})                            // a replayed release opens a window that is over already
	f.Add([]byte{6, 0, 8, 10, 0, 9, 6})                                   // a replayed press past its deadline, released before it
	f.Add([]byte{2, 8, 100, 0, 8, 5, 3, 8, 15, 2, 8, 250, 3, 0})          // east's release waits behind south's press: its repeat stops
	f.Add([]byte{6, 2, 8, 40, 0, 2, 8, 255, 6, 0})                        // east's press replayed with its release buffered: no repeat
	f.Add([]byte{0, 0x9B, 2, 0x9B, 0, 0x9B, 0, 0x9B, 0, 0x9B, 2, 9, 9})   // west's double tap across east's earlier press
	f.Add([]byte{0x40, 0, 0, 0x40, 2, 2})                                 // start held: west and east use the set
	f.Add([]byte{0, 0x40, 0, 0, 0x40})                                    // west goes down before start, is released under it
	f.Add([]byte{0x40, 0x41, 3, 3, 0x40, 3, 3, 0x41})                     // the function key and back, an ordinary control; the function key let go under south
	f.Add([]byte{0x40, 7, 7, 0x40, 7, 7})                                 // the set holds the layer fn
	f.Add([]byte{0x40, 4, 4, 0x40, 6, 8, 20, 6})                          // the set toggles fn, dpad.up has a timeOnly pair
	f.Add([]byte{6, 3, 0x40, 3, 0x40, 6, 9})                              // the function key under a pending timeOnly gesture, south buffered
	f.Add([]byte{0, 3, 0x40, 3, 0x40, 0, 0x41, 3, 3, 9, 9, 0x41})         // west pending, south buffered under start, back pressed
	f.Add([]byte{0x40, 2, 8, 100, 13, 2, 0x40, 2, 8, 50, 14, 2, 2})       // cancel and reset with start held and east repeating
	f.Add([]byte{0x40, 12, 0, 0, 12, 0x40, 0, 0, 15, 0x40, 0, 0})         // pause and reload with start held
	f.Add([]byte{0x40, 3, 15, 3, 0x40, 3, 0x41, 3, 3, 0x41})              // reload to back as the function key with start held
	f.Add([]byte{0x41, 0x40, 0, 15, 0x41, 0, 0, 0x40, 0})                 // back down as an ordinary control, a reload makes it the function key
	f.Add([]byte{0x40, 0x41, 15, 3, 0x41, 3, 0x40, 3})                    // both held across a reload that changes the function key
	f.Add([]byte{6, 3, 6, 9, 3})                                          // dpad.up's tap is decided ahead of south's press, its release is not
	f.Add([]byte{0, 2, 0, 9, 2})                                          // west's window opens after east's earlier press replays
	f.Add([]byte{3, 3, 8, 240})                                           // south's single tap: its press action answered the cycle, so the window ends with nothing more
	f.Add([]byte{3, 3, 0, 9, 0})                                          // ... ended by the press of west, the same
	f.Add([]byte{'&', '1', '1', 0x81, '0'})                               // a consumed press is decided on arrival, ahead of an earlier press that waits in the buffer
	f.Add([]byte{7, 9, 3, 3, 9, 9})                                       // fn holds: its south has a double tap only, tapped once, and nothing answered the press
	f.Add([]byte{0x40, 1, 1, 1, 1, 9, 0x40})                              // back holds: its north has a tap and a triple tap, tapped twice, and nothing answered the press
	f.Add([]byte{0, 8, 10, 0x80, 9, 9})                                   // west's release is consumed: the waiting press is answered by the script
	f.Add([]byte{0, 8, 10, 0, 12, 12, 9})                                 // pause while west's window is open: it is canceled
	f.Add([]byte{0, 8, 10, 0, 13, 0, 8, 10, 0, 15, 9})                    // cancel and reload while west's window is open
	// The sticky function key: 0xA9 sets 2 s, 0x69 250 ms, 0x99 1 s, 0x19 1 ms,
	// 0xC9 turns it off; 0x40 is start, the function key of the first program.
	f.Add([]byte{0xA9, 0x40, 0x40, 3, 3})                           // a tap, then south uses the set
	f.Add([]byte{0x69, 0x40, 0x40, 8, 200, 3, 3})                   // south is just in time
	f.Add([]byte{0x69, 0x40, 0x40, 8, 255, 3, 3})                   // the timeout is over
	f.Add([]byte{0x99, 0x40, 0x40, 0x40, 0x40, 3, 3})               // a second tap cancels
	f.Add([]byte{0xC9, 0x40, 0x40, 3, 3})                           // off
	f.Add([]byte{0xA9, 0x40, 0x40, 13, 3, 3})                       // CancelAll
	f.Add([]byte{0xA9, 0x40, 0x40, 12, 3, 12, 3})                   // Pause
	f.Add([]byte{0xA9, 0x40, 0x40, 15, 3, 3, 0x41, 0x41})           // Reload, back is the function key now
	f.Add([]byte{0xA9, 0x40, 0x40, 14, 3, 3})                       // Reset
	f.Add([]byte{0xA9, 0x40, 0x40, 0x99, 3, 3})                     // another timeout
	f.Add([]byte{0xA9, 0x40, 3, 13, 0x40, 3, 3})                    // CancelAll while the key is down
	f.Add([]byte{0xA9, 0x40, 0x40, 6, 6, 3, 9})                     // dpad.up's timeOnly gesture, south buffered
	f.Add([]byte{0xA9, 0x40, 0x40, 1, 1, 1, 1, 9, 9})               // north's double tap in the set
	f.Add([]byte{0xA9, 0x40, 0x40, 0, 0, 0, 0, 9, 9})               // west's multi-tap window opened by the pending set
	f.Add([]byte{0x49, 0x40, 0x40, 9, 3, 3})                        // wait for the timeout
	f.Add([]byte{0x19, 0x40, 0x40, 10, 3, 3})                       // 1 ms before the deadline
	f.Add([]byte{0xA9, 0x40, 0x41, 0x40, 3, 3, 0x41})               // back is an ordinary control and uses it
	f.Add([]byte{0xA9, 0x40, 0x40, 4, 4, 5, 5, 4})                  // leftshoulder toggles fn in the set
	f.Add([]byte{0xA9, 0x40, 0x40, 0xC9, 3, 3})                     // off while pending
	f.Add([]byte{0xA9, 0x40, 0x40, 2, 0x40, 0x40, 2, 8, 100, 2, 2}) // east repeats under the set
	f.Fuzz(func(t *testing.T, data []byte) {
		l := &ledger{t: t, held: map[ledgerKey]int{}, ctl: map[uint64]control.Control{}}
		prog := 0
		consume := false
		e := engine.New(progs[prog], l, engine.Options{
			Trace: func(d engine.Decision) {
				l.decisions++
				l.unmatched(d)
				if d.Cycle != 0 {
					l.ctl[d.Cycle] = d.Control
				}
				l.decided(d)
			},
			Button: func(engine.ButtonEvent) bool { return consume },
		})
		l.e = e
		var now clock.Time
		var down [len(fuzzControls)]bool
		// sticky is the timeout of the sticky function key the operations set.
		var sticky time.Duration
		// fnDown are start and back as the operations left them, and active
		// is the function key when it is held, which the engine must report as
		// ActiveFunctionKey: none after a Reload that changes the function key
		// or a Reset, whatever is down then.
		fnKeys := [2]control.Control{control.Start, control.Back}
		var fnDown [2]bool
		active := control.Invalid
		advanceTo := func(target clock.Time) {
			for steps := 0; ; steps++ {
				d, ok := e.NextDeadline()
				if !ok || d > target {
					break
				}
				if steps > 10000 {
					t.Fatalf("deadline %v does not make progress at %v", d, now)
				}
				now = max(now, d)
				e.Apply(now)
			}
			now = max(now, target)
		}
		for i := 0; i < len(data); i++ {
			b := data[i]
			switch op := b & 0x0F; {
			case op < 8 && b&0x40 != 0:
				k := op & 1
				c := fnKeys[k]
				fnDown[k] = !fnDown[k]
				if c != progs[prog].FunctionKey() {
					// An ordinary control that no binding of the profile uses.
					l.down[c] = fnDown[k]
					l.stepped(c, fnDown[k])
					e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: c, Down: fnDown[k]})
					break
				}
				// The function key: no output and no deadline, whatever else
				// is going on.
				active = control.Invalid
				if fnDown[k] {
					active = c
				}
				cmds := l.cmds
				deadline, deadlineSet := e.NextDeadline()
				pending := e.FunctionPending()
				e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: c, Down: fnDown[k]})
				if l.cmds != cmds {
					t.Fatalf("an edge of %s sent %d commands", c, l.cmds-cmds)
				}
				// Only a pending set of the sticky function key moves a deadline.
				if d, ok := e.NextDeadline(); (d != deadline || ok != deadlineSet) && pending == e.FunctionPending() {
					t.Fatalf("an edge of %s moved the next deadline from %v (%t) to %v (%t)", c, deadline, deadlineSet, d, ok)
				} else if e.FunctionPending() && (!ok || d > now.Add(sticky)) {
					t.Fatalf("an edge of %s left the set pending, with the next deadline %v (%t) after %v", c, d, ok, now.Add(sticky))
				}
				if got := e.ActiveFunctionKey(); got != active {
					t.Fatalf("the function key held is %v after an edge of %s; want %v", got, c, active)
				}
			case op < 8:
				down[op] = !down[op]
				l.down[fuzzControls[op]] = down[op]
				l.stepped(fuzzControls[op], down[op])
				consume = b&0x80 != 0
				e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: fuzzControls[op], Down: down[op]})
				consume = false
			case op == 8:
				ms := 1
				if i+1 < len(data) {
					i++
					ms = max(1, int(data[i]))
				}
				advanceTo(now.Add(time.Duration(ms) * time.Millisecond))
			case op == 9 && b>>4 != 0:
				sticky = fuzzStickies[b>>4]
				e.SetFunctionKeySticky(now, sticky)
			case op == 9:
				if d, ok := e.NextDeadline(); ok {
					advanceTo(d)
				}
			case op == 10:
				if d, ok := e.NextDeadline(); ok && d > now+clock.Time(time.Millisecond) {
					advanceTo(d - clock.Time(time.Millisecond))
				}
			case op == 11:
				advanceTo(now.Add(time.Duration(b>>4+1) * time.Millisecond))
			case op == 12:
				if e.Paused() {
					e.Resume()
				} else {
					e.Pause(now)
					l.releaseAll()
				}
			case op == 13:
				e.CancelAll(now)
				l.releaseAll()
			case op == 14:
				e.Reset(now)
				l.releaseAll()
				down = [len(fuzzControls)]bool{}
				fnDown, active = [2]bool{}, control.Invalid
				clear(l.down[:])
				if got := e.ActiveFunctionKey(); got != control.Invalid {
					t.Fatalf("the function key held is %v after Reset", got)
				}
			case op == 15:
				changes := progs[prog].FunctionKey() != progs[1-prog].FunctionKey()
				prog = 1 - prog
				e.Reload(now, progs[prog])
				l.releaseAll()
				if changes {
					active = control.Invalid
				}
				if got := e.ActiveFunctionKey(); got != active {
					t.Fatalf("the function key held is %v after a Reload; want %v", got, active)
				}
			}
			// The sticky function key: a pending set holds nothing and sends
			// nothing, only the key of the program is the one it belongs to, and
			// it has a deadline, so that it cannot be left pending for good.
			if got := e.FunctionKeySticky(); got != sticky {
				t.Fatalf("FunctionKeySticky() = %v after operation %#x; want %v", got, b, sticky)
			}
			if pending := e.FunctionPending(); pending != e.View().FunctionPending {
				t.Fatalf("View().FunctionPending = %t after operation %#x; want %t", !pending, b, pending)
			} else if pending {
				if sticky == 0 {
					t.Fatalf("the set is pending after operation %#x, with the sticky function key off", b)
				}
				if _, ok := e.NextDeadline(); !ok {
					t.Fatalf("the set is pending after operation %#x, with no deadline", b)
				}
				if e.Paused() || e.ActiveFunctionKey() != control.Invalid {
					t.Fatalf("the set is pending after operation %#x, paused or with the key held", b)
				}
			}
			// Pause, CancelAll, Reset and Reload end a pending set.
			if op := b & 0x0F; op >= 12 && e.FunctionPending() {
				t.Fatalf("the set is pending after operation %d, which ends it", op)
			}
		}
		for i, d := range down {
			if d {
				l.down[fuzzControls[i]] = false
				l.stepped(fuzzControls[i], false)
				e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: fuzzControls[i], Down: false})
			}
		}
		for k, d := range fnDown {
			if d {
				l.down[fnKeys[k]] = false
				if fnKeys[k] != progs[prog].FunctionKey() {
					l.stepped(fnKeys[k], false)
				}
				e.Step(engine.Input{T: now, Kind: engine.InputButton, Control: fnKeys[k], Down: false})
			}
		}
		if got := e.ActiveFunctionKey(); got != control.Invalid {
			t.Fatalf("the function key held is %v with both center keys released", got)
		}
		for steps := 0; ; steps++ {
			d, ok := e.NextDeadline()
			if !ok {
				break
			}
			if steps > 10000 {
				t.Fatalf("deadline %v does not make progress at %v", d, now)
			}
			now = max(now, d)
			e.Apply(now)
		}
		cmds := l.cmds
		e.Apply(now.Add(10 * time.Second))
		if l.cmds != cmds {
			t.Fatalf("%d commands after every control was released and every deadline ran", l.cmds-cmds)
		}
		for k, n := range l.held {
			if k.c != fuzzLatched || n != 1 || len(l.held) != 1 {
				t.Fatalf("every control is up, but %s holds %s %d times (%d held in all)", k.o, k.c, n, len(l.held))
			}
		}
		if e.FunctionPending() {
			t.Fatal("the set is pending after every deadline ran")
		}
		e.CancelAll(now)
		if e.FunctionPending() {
			t.Fatal("the set is pending after CancelAll")
		}
		if len(l.held) != 0 {
			t.Fatalf("CancelAll left %v held", l.held)
		}
		if d, ok := e.NextDeadline(); ok {
			t.Fatalf("deadline %v after CancelAll", d)
		}
	})
}

// compileProfile parses and compiles the profile src. Warnings are fine;
// errors fail the test.
func compileProfile(t testing.TB, src string) *engine.Program {
	t.Helper()
	return compileProfileFn(t, src, control.Invalid)
}

// compileProfileFn is compileProfile with function key fn (control.Invalid for
// the default).
func compileProfileFn(t testing.TB, src string, fn control.Control) *engine.Program {
	t.Helper()
	p, ds := profile.Parse([]byte(src))
	if p == nil {
		t.Fatalf("profile.Parse: %v", ds)
	}
	prog, err := engine.Compile(p, engine.WithFunctionKey(fn))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	return prog
}

type ledgerKey struct {
	o engine.OwnerID
	c keys.Chord
}

// ledger is an engine.Output that counts the Downs of each owner and chord
// that no Up has matched yet, a multiset: a binding whose press and hold
// both hold the same chord sends two Downs and two Ups, which the Arbiter
// takes as one key held twice.
type ledger struct {
	t         *testing.T
	e         *engine.Engine
	held      map[ledgerKey]int
	cmds      int
	decisions int
	// ctl is the control of each cycle, from the decisions, and down the
	// physical state of each control, as FuzzGestures steps it.
	ctl  map[uint64]control.Control
	down [control.Count]bool
	// edges are the button edges stepped so far, in order; next is the
	// index after the edge that the last edge decision matched.
	edges []ledgerEdge
	next  int
	// record, when set, makes the ledger list the chord of each Down in sent.
	record bool
	sent   []string
}

type ledgerEdge struct {
	c    control.Control
	down bool
}

func (l *ledger) stepped(c control.Control, down bool) {
	l.edges = append(l.edges, ledgerEdge{c, down})
}

// decided checks that d, when it is the decision about an edge itself,
// comes after the edge decisions of every earlier edge: it matches the
// first edge of its control and direction after the last one matched.
func (l *ledger) decided(d engine.Decision) {
	l.t.Helper()
	edge := d.Edge == engine.EdgeUp || d.Edge == engine.EdgeDown && d.Gesture == engine.GesturePress
	if !edge || d.Reason == engine.ReasonSpurious || d.Reason == engine.ReasonFunction || d.Reason == engine.ReasonSticky {
		return
	}
	want := ledgerEdge{d.Control, d.Edge == engine.EdgeDown}
	if d.Reason == engine.ReasonScript {
		// A press that the script's button handler consumed is decided on
		// arrival: it starts no cycle and never waits in the buffer behind a
		// pending gesture, and it sends and holds nothing, so it need not keep
		// the order of the edges (ADR-0016). Its edge has no other decision,
		// and is the one being stepped, the last.
		if n := len(l.edges); n > l.next && l.edges[n-1] == want {
			l.edges = l.edges[:n-1]
			return
		}
		l.t.Fatalf("decision %s answers no edge being stepped", d)
	}
	for i := l.next; i < len(l.edges); i++ {
		if l.edges[i] == want {
			l.next = i + 1
			return
		}
	}
	l.t.Fatalf("decision %s comes after the decision of a later edge", d)
}

// unmatched checks that d, when it is the end of a multi-tap window with no
// action for its taps (an unbound decision of a gesture that is not the
// press, ADR-0016), is the answer to a press of the same control that came
// earlier: it has that cycle, and it carries no action or owner.
func (l *ledger) unmatched(d engine.Decision) {
	l.t.Helper()
	if d.Reason != engine.ReasonUnbound || d.Gesture == engine.GesturePress || d.Gesture == engine.GestureNone {
		return
	}
	if c, ok := l.ctl[d.Cycle]; !ok || c != d.Control || d.Edge != engine.EdgeDown || d.Action != nil || d.Owner != (engine.OwnerID{}) {
		l.t.Fatalf("decision %s is no answer to an earlier press of %s in cycle %d", d, d.Control, d.Cycle)
	}
}

func (l *ledger) command(what string, o engine.OwnerID, c keys.Chord) {
	l.t.Helper()
	l.cmds++
	if what != "Up" && what != "StopRepeat" && l.e.Paused() {
		l.t.Fatalf("%s %s %s while paused", what, o, c)
	}
}

func (l *ledger) Down(o engine.OwnerID, c keys.Chord, _ time.Duration) {
	l.command("Down", o, c)
	l.held[ledgerKey{o, c}]++
	if l.record {
		l.sent = append(l.sent, c.String())
	}
}

func (l *ledger) Up(o engine.OwnerID, c keys.Chord) {
	l.command("Up", o, c)
	k := ledgerKey{o, c}
	switch n := l.held[k]; n {
	case 0:
		l.t.Fatalf("Up %s %s, which is not held", o, c)
	case 1:
		delete(l.held, k)
	default:
		l.held[k] = n - 1
	}
}

func (l *ledger) Tap(o engine.OwnerID, c keys.Chord, hold time.Duration) {
	l.command("Tap", o, c)
	if hold < 0 {
		l.t.Fatalf("Tap %s %s for %v", o, c, hold)
	}
}

func (l *ledger) Repeat(o engine.OwnerID, c keys.Chord) {
	l.command("Repeat", o, c)
	if l.held[ledgerKey{o, c}] == 0 {
		l.t.Fatalf("Repeat %s %s, which is not held", o, c)
	}
	if ctl, ok := l.ctl[o.Cycle]; ok && !l.down[ctl] {
		l.t.Fatalf("Repeat %s %s after %s was released", o, c, ctl)
	}
}

func (l *ledger) TapSequence(o engine.OwnerID, items []keys.Chord, hold, _ time.Duration) {
	for _, c := range items {
		l.Tap(o, c, hold)
	}
}

// A sequence and a text hold nothing: the ledger only counts them.
func (l *ledger) Sequence(engine.OwnerID, []keys.Step, time.Duration, time.Duration) { l.cmds++ }
func (l *ledger) TypeText(engine.OwnerID, string, time.Duration)                     { l.cmds++ }
func (l *ledger) RepeatTap(o engine.OwnerID, c keys.Chord, hold time.Duration) {
	l.command("RepeatTap", o, c)
	if hold < 0 {
		l.t.Fatal("negative repeat tap hold")
	}
	if ctl, ok := l.ctl[o.Cycle]; ok && !l.down[ctl] {
		l.t.Fatalf("repeat tap after %s released", ctl)
	}
}
func (l *ledger) StopRepeat(o engine.OwnerID, c keys.Chord) { l.command("StopRepeat", o, c) }

// A pointer move or jump holds nothing: the ledger only counts it as a command.
func (l *ledger) Move(engine.OwnerID, int32, int32) { l.cmds++ }
func (l *ledger) Jump(engine.OwnerID, int32, int32) { l.cmds++ }

// releaseAll forgets what is held, as the slot's ReleaseOwners does after
// CancelAll.
func (l *ledger) releaseAll() { clear(l.held) }
