//go:build !windows && (!darwin || !cgo)

package input

import (
	"errors"
	"log/slog"
)

// startJoyCon2Transport is unavailable on this build.
func startJoyCon2Transport(*slog.Logger) (JoyCon2Transport, error) {
	return nil, errors.New("the Bluetooth LE transport needs Windows or macOS with cgo")
}
