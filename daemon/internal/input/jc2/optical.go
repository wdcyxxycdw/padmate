package jc2

import (
	"encoding/binary"
	"math"
)

// Optical is the motion in one native report with feature bit 0x10 enabled.
type Optical struct {
	X, Y    int16
	Surface byte
}

func OpticalOf(b [ReportLen]byte) Optical {
	return Optical{int16(binary.LittleEndian.Uint16(b[9:11])), int16(binary.LittleEndian.Uint16(b[11:13])), b[13]}
}

// Pointer keeps subpixel remainders and contact hysteresis per physical hand.
type Pointer struct {
	x, y    float64
	contact bool
}

func (p *Pointer) Step(r Optical, speed float64) (int32, int32) {
	if r.Surface >= 100 {
		*p = Pointer{}
		return 0, 0
	}
	if !p.contact {
		p.contact = r.Surface < 70
		return 0, 0
	}
	if r.X <= -4096 || r.X >= 4096 || r.Y <= -4096 || r.Y >= 4096 {
		return 0, 0
	}
	p.x += float64(r.X) * speed
	p.y += float64(r.Y) * speed
	x, y := math.Round(p.x), math.Round(p.y)
	p.x -= x
	p.y -= y
	return int32(x), int32(y)
}
