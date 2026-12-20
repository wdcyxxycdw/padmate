package mackey

import "testing"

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
