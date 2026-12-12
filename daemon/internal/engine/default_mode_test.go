package engine_test

import (
	"strings"
	"testing"

	"github.com/wdcyxxycdw/padmate/daemon/internal/engine"
)

// assertNoneHeld fails if the recorded commands leave a key down: every
// "down owner chord" needs a matching "up owner chord".
func assertNoneHeld(t *testing.T, r *recorder) {
	t.Helper()
	held := map[string]int{}
	for _, line := range r.out {
		_, cmd, _ := strings.Cut(line, " ")
		switch {
		case strings.HasPrefix(cmd, "down "):
			held[strings.TrimPrefix(cmd, "down ")]++
		case strings.HasPrefix(cmd, "up "):
			held[strings.TrimPrefix(cmd, "up ")]--
		}
	}
	for k, n := range held {
		if n != 0 {
			t.Errorf("%s is left with balance %d in %s", k, n, r)
		}
	}
}

// TestDefaultModeOfAShortcut runs press and hold actions that write no mode:
// a shortcut with a key beyond the modifiers taps once, and modifiers, Space
// and a mouse button stay down while the control is held. The rule itself is
// profile.DefaultMode (TestDefaultMode).
func TestDefaultModeOfAShortcut(t *testing.T) {
	for _, tc := range []struct {
		name, binding, script, want string
	}{
		{"press Ctrl+Z taps once at the press", `"south":{"press":{"type":"keys","keys":"Ctrl+Z"}}`,
			"+south@0 wait@5000 -south@10000 wait@12000",
			"@0 tap decl/1 Ctrl+Z 20ms"},
		{"press A taps once", `"south":{"press":{"type":"keys","keys":"A"}}`,
			"+south@0 wait@5000 -south@10000 wait@12000",
			"@0 tap decl/1 A 20ms"},
		{"press Shift is held", `"south":{"press":{"type":"keys","keys":"Shift"}}`,
			"+south@0 wait@5000 -south@10000 wait@12000",
			"@0 down decl/1 Shift, @10000 up decl/1 Shift"},
		{"press Space is held", `"south":{"press":{"type":"keys","keys":"Space"}}`,
			"+south@0 wait@5000 -south@10000 wait@12000",
			"@0 down decl/1 Space, @10000 up decl/1 Space"},
		{"press MouseLeft is held", `"south":{"press":{"type":"keys","keys":"MouseLeft"}}`,
			"+south@0 wait@5000 -south@10000 wait@12000",
			"@0 down decl/1 MouseLeft, @10000 up decl/1 MouseLeft"},
		{"press Ctrl+Space taps", `"south":{"press":{"type":"keys","keys":"Ctrl+Space"}}`,
			"+south@0 wait@5000 -south@10000 wait@12000",
			"@0 tap decl/1 Ctrl+Space 20ms"},
		{"hold-only Z taps once", `"south":{"hold":{"type":"keys","keys":"Z"}}`,
			"+south@0 wait@5000 -south@10000 wait@12000",
			"@0 tap decl/1 Z 20ms"},
		{"hold Z taps once at the hold threshold", `"south":{"timing":{"holdMs":400},"tap":{"type":"keys","keys":"B"},"hold":{"type":"keys","keys":"Z"}}`,
			"+south@0 wait@5000 -south@10000 wait@12000",
			"@400 tap decl/1 Z 20ms"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &recorder{}
			e := engine.New(compile(t, tc.binding), r, engine.Options{})
			runDeadlines(t, e, r, tc.script)
			if got := r.String(); got != tc.want {
				t.Fatalf("got %s; want %s", got, tc.want)
			}
			if d, ok := e.NextDeadline(); ok {
				t.Errorf("deadline left after the release: %v", d)
			}
			assertNoneHeld(t, r)
		})
	}
}
