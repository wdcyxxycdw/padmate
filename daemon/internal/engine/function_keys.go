package engine

import (
	"time"

	"github.com/wdcyxxycdw/padmate/daemon/internal/clock"
	"github.com/wdcyxxycdw/padmate/daemon/internal/control"
	"github.com/wdcyxxycdw/padmate/daemon/internal/profile"
)

// The function key (ADR-0012, ADR-0017): back (View), start (Menu) or, on a
// Joy-Con held upright, a shoulder button (L, R) or a trigger (ZL, ZR: LT,
// RT) is the function key, the same in every profile; the controller's
// settings in config.json choose it
// (WithFunctionKey of Compile; start by default; Program.ForFunctionKey for
// the controllers that have another). guide (the Xbox, PS or Home
// button) cannot be: padmate never maps it, and lookupWith finds nothing on it. It sends nothing and is not bindable: a binding
// on it in a layer, in common or in the function set is left out by Compile
// (Program.IgnoredFunctionKeyBindings). Its edges never enter gesture
// recognition: they start no cycle, are not buffered, are not seen by a
// script's handlers, and do not interrupt the pending gesture of another
// control, so they add no delay to anything. All they do is tell the presses
// that come after them which set of bindings to look at first.
//
// While the key is held, a press looks its control up in the profile's
// function set before every layer (lookupWith); a control the set does not
// bind falls through to the normal lookup. The set is chosen when the press
// arrives, not when a buffered press is replayed (Input.fn), and the release
// goes to the binding the press chose (press-owner, ARCHITECTURE §7.4): a key
// that is down when the function key goes down keeps its normal binding, and
// one pressed under it keeps the set's after the function key is let go.
//
// The function key is physical state, like any button: CancelAll, Pause and
// Reload (with the same function key) leave it as it is (they send nothing to
// undo), Reset, for a controller that went away, clears it. A Reload that
// changes the function key clears it too: the new key is a control like any
// other until it is pressed again (Reload). The function key has no feedback
// of its own: no pulse, color, layer or HUD.
//
// A trigger as the function key (LT, RT) is the virtual button of the trigger
// axis, pressed and released at the profile's trigger thresholds like any
// trigger. Its second stage (lt.full, rt.full) and half axis are never pressed
// while it is the key (onFunctionKey), and the trigger still holds no output.

// The sticky function key (ADR-0012): a setting of the controller, off by
// default (SetFunctionKeySticky). While it is on, a tap of the function key
// (pressed and released with no other control pressed in between, however
// long it was down) leaves its set pending: the first press of another control
// within the timeout looks its control up in the function set, as if the key
// were held, and uses the pending set up. Its whole cycle keeps that binding,
// as a press under a held key does (press-owner), and so do the next taps of
// the multi-tap window it opens (ctlState.sticky). A tap while the set is
// pending cancels it, and the timeout ends it unused (Apply, ReasonSticky).
// Holding the key works as before: a key held while another control is
// pressed leaves nothing pending when it is let go. Pending holds no key and
// sends nothing; CancelAll, and so Pause, Reload and Reset, clear it, and
// SetFunctionKeySticky clears it when the setting changes. Only presses of
// controls use it up: guide, an axis that presses no control and the
// releases do not. While it is pending the key hints, InputScope and the
// lookup of virtual controls see the function set, as while the key is held,
// and View reports it (FunctionPending).

// fnSticky is the state of the sticky function key.
type fnSticky struct {
	timeout  time.Duration // how long a tap keeps the set pending; 0 is off
	tap      bool          // the key is down, and no other control was pressed since it went down
	cancel   bool          // the key went down while the set was pending: its tap cancels it
	pending  bool          // the key was tapped: the next press looks up its set
	deadline clock.Time    // when a pending set ends unused
}

// SetFunctionKeySticky sets the sticky function key of the controller at now:
// timeout is how long a tap of the function key keeps the function set
// pending for the next press, 0 (or less) to turn it off. A change of the
// setting ends a pending set and a tap in progress; setting the same timeout
// again does nothing. Nothing is held while a set is pending, so there is
// nothing to release.
func (e *Engine) SetFunctionKeySticky(now clock.Time, timeout time.Duration) {
	timeout = max(timeout, 0)
	if timeout == e.sticky.timeout {
		return
	}
	was := e.functionFor()
	e.sticky = fnSticky{timeout: timeout}
	e.functionChanged(was)
}

// FunctionKeySticky returns the timeout SetFunctionKeySticky set, 0 when the
// sticky function key is off.
func (e *Engine) FunctionKeySticky() time.Duration { return e.sticky.timeout }

// FunctionPending reports whether a tap of the function key left its set
// pending for the next press.
func (e *Engine) FunctionPending() bool { return e.sticky.pending }

// functionFor returns the function key whose set a press that arrives now
// looks up first: the key while it is held, or while its set is pending after
// a tap; control.Invalid otherwise.
func (e *Engine) functionFor() control.Control {
	if e.fnActive != control.Invalid {
		return e.fnActive
	}
	if e.sticky.pending {
		return e.prog.fnKey
	}
	return control.Invalid
}

// functionChanged updates the key hints, which show the set that a press
// would use now, when that set is no longer the one of was.
func (e *Engine) functionChanged(was control.Control) {
	if e.functionFor() != was && e.hints.on {
		e.hints.list = e.hintList()
	}
}

// pressFunction returns the function key whose set a press of another control
// that arrives at t looks up, and whether it is a pending one, which the
// press uses up. Any press ends the tap of a function key that is down.
func (e *Engine) pressFunction(t clock.Time) (control.Control, bool) {
	s := &e.sticky
	s.tap = false
	if e.fnActive != control.Invalid || !s.pending {
		return e.fnActive, false
	}
	if t >= s.deadline {
		// Over before the press came; Apply had not run yet.
		e.expireSticky()
		return control.Invalid, false
	}
	s.pending = false
	e.functionChanged(e.prog.fnKey)
	return e.prog.fnKey, true
}

// expireSticky ends a pending set unused, at its deadline.
func (e *Engine) expireSticky() {
	s := &e.sticky
	s.pending = false
	if e.trace != nil {
		e.trace(Decision{T: s.deadline, Control: e.prog.fnKey, Reason: ReasonSticky})
	}
	e.functionChanged(e.prog.fnKey)
}

// ActiveFunctionKey returns the function key when it is held, and
// control.Invalid when it is not.
func (e *Engine) ActiveFunctionKey() control.Control { return e.fnActive }

// stepFunctionKey handles an edge of the function key, whose physical state is
// already updated. It records a decision (ReasonFunction, or ReasonSticky for
// the release of a tap that leaves the set pending) and tells the presses to
// come which set to look up.
func (e *Engine) stepFunctionKey(t clock.Time, down bool) {
	was := e.functionFor()
	s := &e.sticky
	reason := ReasonFunction
	if down {
		e.fnActive = e.prog.fnKey
		s.tap = s.timeout > 0 && !e.paused
		s.cancel = s.pending
		s.pending = false // the held key takes over
	} else {
		e.fnActive = control.Invalid
		if s.tap && !s.cancel {
			s.pending, s.deadline = true, t.Add(s.timeout)
			reason = ReasonSticky
		}
		s.tap, s.cancel = false, false
	}
	if e.trace != nil {
		e.trace(Decision{T: t, Control: e.prog.fnKey, Edge: edgeOf(down), Reason: reason})
	}
	e.functionChanged(was)
}

// functionSet returns the function set and its level name when fn, the
// function key held, is one: nil when there is none held or the profile has
// no set.
func (p *Program) functionSet(fn control.Control) (*profile.Layer, string) {
	if fn == control.Invalid || p.fnSet == nil {
		return nil, ""
	}
	return p.fnSet, p.fnLevel
}

// isFunctionLevel reports whether level is the name of the function set of p.
func (p *Program) isFunctionLevel(level string) bool { return level != "" && level == p.fnLevel }

// onFunctionKey reports whether c is the function key of p or sits on the same
// physical control: when the function key is a trigger, its second stage
// (lt.full, rt.full) and its half axis (lefttrigger+, righttrigger+) are the
// same trigger, so a binding on them is left out by Compile like one on the
// key, and the engine never presses them (stepTrigger, stepHalfAxis).
func (p *Program) onFunctionKey(c control.Control) bool {
	if c == p.fnKey {
		return true
	}
	switch p.fnKey {
	case control.LT:
		return c == control.LTFull || c == control.LeftTriggerPositive
	case control.RT:
		return c == control.RTFull || c == control.RightTriggerPositive
	}
	return false
}
