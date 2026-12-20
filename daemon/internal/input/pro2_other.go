//go:build !darwin || !cgo

package input

func readPro(r *proInputs) { close(r.done) }
