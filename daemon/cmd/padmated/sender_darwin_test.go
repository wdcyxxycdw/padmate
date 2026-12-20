package main

import (
	"testing"

	"github.com/wdcyxxycdw/padmate/daemon/internal/output"
)

func TestOptionShortcutFlags(t *testing.T) {
	var s macSender
	const option = 1 << 19
	for _, step := range []struct {
		code int
		up   bool
		want uint64
	}{
		{58, false, option | 0x20}, {9, false, option | 0x20}, {9, true, option | 0x20}, {58, true, 0},
		{61, false, option | 0x40}, {58, false, option | 0x60}, {58, true, option | 0x40}, {61, true, 0},
	} {
		if got := s.updateFlags(step.code, step.up); got != step.want {
			t.Fatalf("code %d up %v: flags %#x, want %#x", step.code, step.up, got, step.want)
		}
	}
}

func TestMacMenuMaskIsIgnored(t *testing.T) {
	var s macSender
	n, err := s.Send([]output.KeyEvent{output.MenuMaskEvent(false), output.MenuMaskEvent(true)})
	if n != 2 || err != nil {
		t.Fatalf("mask blocked release: %d %v", n, err)
	}
}
