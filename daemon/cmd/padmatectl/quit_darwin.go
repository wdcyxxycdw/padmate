package main

import (
	"context"
	"path/filepath"
	"time"

	"github.com/wdcyxxycdw/padmate/daemon/internal/ownwindow"
)

type macProcess struct {
	pid     uint32
	created uint64
	path    string
}

func openQuitProcess(pid uint32) (quitProcess, error) {
	created, err := ownwindow.Instance(pid)
	if err != nil {
		return nil, errProcessGone
	}
	path := ownwindow.Image(pid)
	if filepath.Base(path) != "padmated" {
		return nil, errProcessGone
	}
	return macProcess{pid, created, path}, nil
}
func (p macProcess) Name() string { return filepath.Base(p.path) }
func (p macProcess) Path() string { return p.path }
func (p macProcess) Close()       {}
func (p macProcess) Wait(ctx context.Context) error {
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for ownwindow.Alive(p.pid, p.path, p.created) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
	return nil
}
func quitLongPath(path string) string {
	if result, err := filepath.EvalSymlinks(path); err == nil {
		return result
	}
	return path
}
