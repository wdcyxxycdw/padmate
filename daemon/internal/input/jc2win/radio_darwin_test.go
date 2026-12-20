//go:build darwin && cgo

package jc2win

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/wdcyxxycdw/padmate/daemon/internal/input/jc2"
)

func TestMacNoScan(t *testing.T) {
	m := NewMac(nil)
	defer m.Close()
	for _, s := range []jc2.Side{0, jc2.SideL, jc2.SideR} {
		id := m.Connect(1, s, 1)
		select {
		case e := <-m.Events():
			if e.Kind != Failed || e.Link != id || e.Err == nil {
				t.Fatal(e)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("missing terminal event")
		}
	}
	m.Close()
	if m.Connect(1, jc2.SideL, 1) != 0 {
		t.Fatal("reopened")
	}
}

func TestMacGuard(t *testing.T) {
	data, err := os.ReadFile("radio_darwin.m")
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	for _, uuid := range []string{jc2.UUIDService, jc2.UUIDCommand, jc2.UUIDCommandResp, jc2.UUIDSideInputL, jc2.UUIDSideInputR} {
		if strings.Count(src, uuid) != 1 {
			t.Fatalf("missing or duplicate %s", uuid)
		}
	}
	if strings.Count(src, "writeValue:") != 1 || strings.Count(src, "type:CBCharacteristicWriteWithoutResponse") != 1 || strings.Count(src, "setNotifyValue:") != 2 {
		t.Fatal("unexpected CoreBluetooth writes")
	}
	goSrc := sources(t)["radio_darwin.go"]
	if strings.Count(goSrc, "C.radioWrite(") != 1 || !strings.Contains(goSrc, "jc2.CheckRequest(b)") || strings.Index(goSrc, "jc2.CheckRequest(b)") > strings.Index(goSrc, "C.radioWrite(") {
		t.Fatal("unchecked command")
	}
}
