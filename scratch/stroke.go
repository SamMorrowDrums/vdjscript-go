// Package scratch plays beat-timed scratches on a VirtualDJ deck: platter
// moves (Deck.Touch and Deck.Wheel) and channel-fader cuts
// (Deck.SetVolume), sampled from a score of strokes and anchored to a
// beat on any Timeline, such as another deck's *vdjscript.Clock, so one
// deck can scratch in time with the record playing on another.
//
// A score is plain data: a list of Strokes, each moving the record a
// signed distance or playback rate over a number of beats with an easing curve and
// optional fader cuts. Scores marshal to JSON, so other programs can
// compose and send their own. Pattern returns the named classics (baby,
// forward, chirp, transformer, flare, orbit, crab, twiddle, scribble,
// tear, stab) as scores, and Combo and Build join them into routines.
//
// Scratching sounds smooth only over MIDI (midi.Port, directly or through
// vdjscript.WithFastPath), which applies each sample within a
// millisecond. Over Network Control each call takes about 12 ms, so the
// same score plays as audible 30-80 Hz steps.
package scratch

import (
	"errors"
	"fmt"
	"math"
)

// Ease shapes a stroke's position over its time, and so its speed and
// pitch: the platter's speed is the curve's slope.
type Ease string

const (
	Linear Ease = ""      // constant speed: an even pitch
	In     Ease = "in"    // starts still, ends fast
	Out    Ease = "out"   // starts fast, ends still
	InOut  Ease = "inout" // still at both ends, like a hand reversing
	Sine   Ease = "sine"  // a gentler InOut
	Hold   Ease = "hold"  // ignore MS: the platter stays where it is
)

// At returns the fraction of the stroke's distance covered at fraction t
// of its time. t is clamped to [0, 1].
func (e Ease) At(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	switch e {
	case In:
		return t * t
	case Out:
		return 1 - (1-t)*(1-t)
	case InOut:
		return t * t * (3 - 2*t)
	case Sine:
		return (1 - math.Cos(math.Pi*t)) / 2
	case Hold:
		return 0
	default:
		return t
	}
}

func (e Ease) valid() bool {
	switch e {
	case Linear, In, Out, InOut, Sine, Hold:
		return true
	}
	return false
}

func (e Ease) slope(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	switch e {
	case In:
		return 2 * t
	case Out:
		return 2 * (1 - t)
	case InOut:
		return 6 * t * (1 - t)
	case Sine:
		return math.Pi / 2 * math.Sin(math.Pi*t)
	case Hold:
		return 0
	default:
		return 1
	}
}

func (e Ease) peakSlope() float64 {
	return max(math.Abs(e.slope(0)), math.Abs(e.slope(0.5)), math.Abs(e.slope(1)))
}

// Cut closes the fader from From to To, as fractions of a stroke's time.
type Cut struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
}

// Stroke moves the record over Beats beats. Set either MS (record
// milliseconds) or Rate (average speed relative to normal playback).
// Negative values move backwards; both zero holds the record still.
type Stroke struct {
	Beats float64 `json:"beats"`
	MS    float64 `json:"ms"`
	Rate  float64 `json:"rate,omitempty"`
	Ease  Ease    `json:"ease,omitempty"`
	// Cuts close the fader during parts of the stroke; elsewhere it is
	// open. Cuts need a Gate on the Player to be heard.
	Cuts []Cut `json:"cuts,omitempty"`
}

// MaxMS bounds one stroke's travel.
const MaxMS = 8000

// MaxRate bounds peak platter speed relative to normal playback.
const MaxRate = 8

// RateFromSemitones returns the forward playback rate for a pitch shift.
// Negate it to play backwards. With easing it specifies average speed,
// not the instantaneous pitch.
func RateFromSemitones(semitones float64) float64 { return math.Exp2(semitones / 12) }

// Speed returns the signed instantaneous playback rate at fraction t
// of the stroke. bpm must be positive for a distance-based stroke.
func (s Stroke) Speed(t, bpm float64) float64 {
	rate := s.Rate
	if rate == 0 && s.MS != 0 && s.Ease != Hold {
		rate = s.MS / (s.Beats * 60000 / bpm)
	}
	return rate * s.Ease.slope(t)
}

// Validate reports the first invalid stroke, including rate-based strokes
// that exceed MaxRate. Distance-based speed depends on tempo; use
// ValidateAtTempo to check it, or let Player check the actual timeline.
func Validate(score []Stroke) error {
	if len(score) == 0 {
		return errors.New("scratch: empty score")
	}
	for i, s := range score {
		if !(s.Beats > 0 && s.Beats <= 64) {
			return fmt.Errorf("scratch: stroke %d: beats %v outside (0, 64]", i, s.Beats)
		}
		if !(math.Abs(s.MS) <= MaxMS) {
			return fmt.Errorf("scratch: stroke %d: ms %v outside ±%d", i, s.MS, MaxMS)
		}
		if !s.Ease.valid() {
			return fmt.Errorf("scratch: stroke %d: unknown ease %q", i, s.Ease)
		}
		if s.Rate != 0 && s.MS != 0 {
			return fmt.Errorf("scratch: stroke %d: set either ms or rate, not both", i)
		}
		if !(math.Abs(s.Rate)*s.Ease.peakSlope() <= MaxRate) {
			return fmt.Errorf("scratch: stroke %d: peak speed from rate %v exceeds %dx or is not finite", i, s.Rate, MaxRate)
		}
		last := 0.0
		for j, c := range s.Cuts {
			if !(c.From >= last && c.From < c.To && c.To <= 1) {
				return fmt.Errorf("scratch: stroke %d: cut %d [%v, %v) must be sorted, non-empty and within [0, 1]", i, j, c.From, c.To)
			}
			last = c.To
		}
	}
	return nil
}

// ValidateAtTempo additionally checks travel and peak speed at a fixed BPM.
func ValidateAtTempo(score []Stroke, bpm float64) error {
	if !(bpm > 0) || math.IsInf(bpm, 1) {
		return fmt.Errorf("scratch: invalid BPM %v", bpm)
	}
	if err := Validate(score); err != nil {
		return err
	}
	for i, s := range score {
		if _, err := s.resolve(i, s.Beats*60000/bpm); err != nil {
			return err
		}
	}
	return nil
}

func (s Stroke) resolve(i int, durationMS float64) (Stroke, error) {
	if !(durationMS > 0) || math.IsInf(durationMS, 1) {
		return Stroke{}, fmt.Errorf("scratch: stroke %d has no valid duration on the timeline", i)
	}
	if s.Ease == Hold {
		s.MS, s.Rate = 0, 0
		return s, nil
	}
	rate := s.Rate
	if rate != 0 {
		s.MS, s.Rate = rate*durationMS, 0
	} else {
		rate = s.MS / durationMS
	}
	if math.Abs(s.MS) > MaxMS {
		return Stroke{}, fmt.Errorf("scratch: stroke %d: resolved travel %v ms exceeds %d ms", i, s.MS, MaxMS)
	}
	if peak := math.Abs(rate) * s.Ease.peakSlope(); peak > MaxRate {
		return Stroke{}, fmt.Errorf("scratch: stroke %d: peak speed %.2fx exceeds %dx", i, peak, MaxRate)
	}
	return s, nil
}

// Beats is the score's total length in beats.
func Beats(score []Stroke) float64 {
	var b float64
	for _, s := range score {
		b += s.Beats
	}
	return b
}

// Travel is the score's net fixed-distance movement in milliseconds.
// It excludes rate-based strokes, whose distances depend on the timeline.
func Travel(score []Stroke) float64 {
	var ms float64
	for _, s := range score {
		ms += s.position(1)
	}
	return ms
}

// position is the record offset at fraction t of the stroke.
func (s Stroke) position(t float64) float64 { return s.MS * s.Ease.At(t) }

// open reports whether the fader is open at fraction t of the stroke.
func (s Stroke) open(t float64) bool {
	for _, c := range s.Cuts {
		if t >= c.From && t < c.To {
			return false
		}
	}
	return true
}

// Repeat returns n copies of score, one after another.
func Repeat(score []Stroke, n int) []Stroke {
	var out []Stroke
	for i := 0; i < n; i++ {
		for _, s := range score {
			s.Cuts = append([]Cut(nil), s.Cuts...)
			out = append(out, s)
		}
	}
	return out
}
