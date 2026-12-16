package dj

import (
	"math"
	"time"
)

// Semitones is the pitch change from playing at ratio of the native speed
// without key lock: 12·log2(ratio). +1 semitone is +5.946%, -1 is -5.613%.
func Semitones(ratio float64) float64 { return 12 * math.Log2(ratio) }

// Ratio is the speed ratio for a pitch change in semitones.
func Ratio(semitones float64) float64 { return math.Pow(2, semitones/12) }

// BeatDuration is the length of one beat at bpm.
func BeatDuration(bpm float64) time.Duration {
	return time.Duration(60 / bpm * float64(time.Second))
}

// Duration is the length of beats at bpm.
func Duration(beats, bpm float64) time.Duration {
	return time.Duration(beats * 60 / bpm * float64(time.Second))
}

// Beats is how many beats d lasts at bpm.
func Beats(d time.Duration, bpm float64) float64 { return d.Seconds() * bpm / 60 }

// TempoMatch is how to bring a record at bpm to target.
type TempoMatch struct {
	Factor float64 // metrical reading of the record: 0.5 half time, 1, or 2 double time
	Ratio  float64 // speed to play it at; 1.0 is native
}

// Percent is the pitch fader move, +3.2 for 3.2% faster.
func (m TempoMatch) Percent() float64 { return 100 * (m.Ratio - 1) }

// MatchTempo picks the reading of bpm (half, same or double time) closest
// to target and the speed ratio to reach it: 70 against 140 is double time
// at ratio 1. Whether half or double time is musical is the caller's call.
func MatchTempo(bpm, target float64) TempoMatch {
	best := TempoMatch{}
	for _, f := range []float64{1, 2, 0.5} {
		r := target / (f * bpm)
		if best.Ratio == 0 || math.Abs(math.Log2(r)) < math.Abs(math.Log2(best.Ratio)) {
			best = TempoMatch{f, r}
		}
	}
	return best
}

// Within reports whether the move stays inside ±pct percent. ±6% is a
// common practical range, ±8% the classic fader's; neither is a law.
// https://mixready.art/research/what-bpm-range-can-you-mix
func (m TempoMatch) Within(pct float64) bool { return math.Abs(m.Percent()) <= pct }
