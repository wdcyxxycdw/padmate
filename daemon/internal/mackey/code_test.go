package mackey

import (
	"testing"

	"github.com/wdcyxxycdw/padmate/daemon/internal/keys"
)

func TestRoundTrip(t *testing.T) {
	for n := range 128 {
		if Main(n) == "" {
			continue
		}
		for bits := range 16 {
			c, ok := Shortcut(0x10000 | bits<<8 | n)
			if !ok {
				t.Fatalf("cannot bind %s with mask %x", Main(n), bits)
			}
			if got, ok := Code(c.Key()); !ok || got != n {
				t.Fatalf("%s: %d -> %d", Main(n), n, got)
			}
		}
	}
	for _, bad := range []int{-1, 0, 0x10037, 0x100ff, 0x11000} {
		if _, ok := Shortcut(bad); ok {
			t.Errorf("accepted %x", bad)
		}
	}
}

func TestOptionPosition(t *testing.T) {
	for spec, want := range map[string]int{"Alt+V": 58, "LAlt+V": 58, "RAlt+V": 61} {
		chord, err := keys.Parse(spec)
		if err != nil {
			t.Fatal(err)
		}
		sequence := chord.Sided().Keys()
		if len(sequence) != 2 {
			t.Fatalf("%s: %v", spec, sequence)
		}
		for i, code := range []int{want, 9} {
			if got, ok := Code(sequence[i]); !ok || got != code {
				t.Fatalf("%s key %d: got %d, want %d", spec, i, got, code)
			}
		}
	}
}
