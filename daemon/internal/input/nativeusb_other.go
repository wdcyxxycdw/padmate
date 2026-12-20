//go:build !darwin || !cgo

package input

func readUSB(r *usbInputs) { close(r.done) }
