// Package scratch plays beat-timed scratches on a VirtualDJ deck: platter
// moves (Deck.Touch and Deck.Wheel) and channel-fader cuts
// (Deck.SetVolume), sampled from a score of strokes and anchored to a
// beat on any Timeline, such as another deck's *vdjscript.Clock, so one
// deck can scratch in time with the record playing on another.
//
// A score is plain data: a list of Strokes, each moving the record a
// signed distance over a number of beats with an easing curve and
// optional fader cuts. Scores marshal to JSON, so other programs can
// compose and send their own. Pattern returns the named classics (baby,
// forward, chirp, transformer, flare, scribble, tear, stab) as scores.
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

// Cut closes the fader from From to To, as fractions of a stroke's time.
type Cut struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
}

// Stroke moves the record MS milliseconds (negative is backwards, 0
// holds) over Beats beats of the Timeline it is played against.
type Stroke struct {
	Beats float64 `json:"beats"`
	MS    float64 `json:"ms"`
	Ease  Ease    `json:"ease,omitempty"`
	// Cuts close the fader during parts of the stroke; elsewhere it is
	// open. Cuts need a Gate on the Player to be heard.
	Cuts []Cut `json:"cuts,omitempty"`
}

// MaxMS bounds one stroke's travel.
const MaxMS = 8000

// Validate reports the first stroke that cannot be played.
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

// Beats is the score's total length in beats.
func Beats(score []Stroke) float64 {
	var b float64
	for _, s := range score {
		b += s.Beats
	}
	return b
}

// Travel is the score's net record movement in milliseconds.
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
