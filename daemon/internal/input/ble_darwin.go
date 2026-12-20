//go:build darwin && cgo

package input

import (
	"github.com/wdcyxxycdw/padmate/daemon/internal/input/jc2win"
	"log/slog"
)

func startJoyCon2Transport(log *slog.Logger) (JoyCon2Transport, error) {
	return jc2win.NewMac(log), nil
}
