package engine

import (
	"time"

	"github.com/wdcyxxycdw/padmate/daemon/internal/clock"
	"github.com/wdcyxxycdw/padmate/daemon/internal/control"
	"github.com/wdcyxxycdw/padmate/daemon/internal/profile"
)

// The temporary modifier hold has a separate owner. Acquiring the full
// chord before lifting that hold transfers the modifiers without a gap.
type modifierLead struct {
	at               clock.Time
	control          control.Control
	owner, temporary OwnerID
	action           *profile.Action
	binding          *profile.Binding
	releasing        bool
}

func (e *Engine) beginLead(now clock.Time, c control.Control, st *ctlState, a *profile.Action, owner OwnerID) {
	// Coalesce rapid taps while this action is still waiting for its main key.
	for _, l := range e.leads {
		if l.control == c && l.action == a {
			return
		}
	}
	e.cycle++
	temp := OwnerID{Source: SourceDecl, Cycle: e.cycle}
	e.out.Down(temp, a.Keys.ModifierChord(), 0)
	e.leads = append(e.leads, modifierLead{at: now.Add(time.Duration(a.ModifierLeadMs) * time.Millisecond), control: c, owner: owner, temporary: temp, action: a, binding: st.binding})
}
func (e *Engine) endLead(l modifierLead) {
	if l.releasing {
		e.out.Up(l.temporary, l.action.Keys)
	} else {
		e.out.Up(l.temporary, l.action.Keys.ModifierChord())
	}
}

func (e *Engine) applyLeads(now clock.Time) {
	remaining := e.leads[:0]
	for _, l := range e.leads {
		if l.at > now {
			remaining = append(remaining, l)
			continue
		}
		if l.releasing {
			e.endLead(l)
			continue
		}
		if l.action.Mode == profile.ModeTap {
			// Tap skips already-held modifiers. Transfer the hold to a full
			// chord instead, so even a queued release lifts the main key first.
			hold := e.tapPressDuration(l.binding)
			e.out.Down(l.temporary, l.action.Keys, hold)
			e.endLead(l)
			l.releasing = true
			if hold > 0 {
				l.at = now.Add(hold)
				remaining = append(remaining, l)
			} else {
				e.endLead(l)
			}
			continue
		}
		if st := &e.ctl[l.control]; st.down && !st.canceled && st.cycle == l.owner.Cycle {
			e.runChordAction(st, l.action, l.owner, l.action.Keys)
		}
		e.endLead(l)
	}
	clear(e.leads[len(remaining):])
	e.leads = remaining
}

func (e *Engine) cancelSyncLead(c control.Control, o OwnerID) {
	remaining := e.leads[:0]
	for _, l := range e.leads {
		if l.control == c && l.owner == o && l.action.Mode == profile.ModeHold {
			e.endLead(l)
			continue
		}
		remaining = append(remaining, l)
	}
	clear(e.leads[len(remaining):])
	e.leads = remaining
}
