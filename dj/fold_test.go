package dj

import (
	"math"
	"testing"
)

func TestFoldFindsAttackBeforePeak(t *testing.T) {
	var pos, lvl []float64
	for i := 0; i < 64*32; i++ {
		p := float64(i) / 32
		f := p - math.Floor(p)
		// attack at 0.25 beat, peak at 0.375, long tail
		v := 0.0
		switch {
		case f >= 0.25 && f < 0.375:
			v = (f - 0.25) / 0.125
		case f >= 0.375:
			v = math.Max(0, 1-(f-0.375)*2)
		}
		pos, lvl = append(pos, p), append(lvl, v)
	}
	prof := Fold(pos, lvl, 32)
	if on := Onset(prof); math.Abs(on-0.3125) > 0.04 {
		t.Errorf("onset %.3f, want about 0.31 (half-height on the rise)", on)
	}
	if pk := Peak(prof); math.Abs(pk-0.39) > 0.04 {
		t.Errorf("peak %.3f", pk)
	}
}
