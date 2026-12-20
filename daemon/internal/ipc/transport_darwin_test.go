package ipc

import (
	"os"
	"testing"
)

func TestSocketCredentials(t *testing.T) {
	dir := t.TempDir()
	l, err := Listen("", dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			_ = c.Close()
		}
	}()
	c, d, err := Dial(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	st, err := os.Stat(l.Listener.(*localListener).folder)
	if err != nil || st.Mode().Perm() != 0700 {
		t.Fatal(st, err)
	}
	d.PID++
	if err = writeDiscovery(dir, d); err != nil {
		t.Fatal(err)
	}
	if c, _, err = Dial(t.Context(), dir); err == nil {
		_ = c.Close()
		t.Fatal("accepted wrong process")
	}
}
