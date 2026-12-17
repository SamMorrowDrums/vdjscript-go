package scratch

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// LeadSample is one position read-back. At is wall time relative to
// the expected curve's origin; MS is record time relative to its origin.
type LeadSample struct {
	At time.Duration
	MS float64
}

// MeasureLead fits a pure delay from -50 to +200 ms in 1 ms steps.
// expected returns record position in ms at a wall-time offset, including
// offsets outside the score (typically clamped to its endpoints).
// A positive delay means the measurements trail the curve and suggests a
// positive JogLead. RMS is the remaining error in ms of record time.
// Ties favor the delay closest to zero.
func MeasureLead(samples []LeadSample, expected func(time.Duration) float64) (delay time.Duration, rms float64, err error) {
	if len(samples) == 0 || expected == nil {
		return 0, 0, errors.New("scratch: lead fitting requires samples and an expected curve")
	}
	for i, s := range samples {
		if math.IsNaN(s.MS) || math.IsInf(s.MS, 0) ||
			s.At < time.Duration(math.MinInt64)+200*time.Millisecond ||
			s.At > time.Duration(math.MaxInt64)-50*time.Millisecond {
			return 0, 0, fmt.Errorf("scratch: invalid lead sample %d", i)
		}
	}
	rms = math.Inf(1)
	scale := math.Sqrt(float64(len(samples)))
	for d := -50 * time.Millisecond; d <= 200*time.Millisecond; d += time.Millisecond {
		var errorNorm float64
		for _, s := range samples {
			want := expected(s.At - d)
			diff := s.MS - want
			if math.IsNaN(diff) || math.IsInf(diff, 0) {
				return 0, 0, fmt.Errorf("scratch: non-finite lead residual at %v for delay %v", s.At, d)
			}
			errorNorm = math.Hypot(errorNorm, diff/scale)
		}
		if errorNorm < rms || (errorNorm == rms && d.Abs() < delay.Abs()) {
			delay, rms = d, errorNorm
		}
	}
	return delay, rms, nil
}
