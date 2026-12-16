package vdjscript

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/SamMorrowDrums/vdjscript-go/dj"
)

// Slider is a continuous control a ramp can move, 0..1.
type Slider struct {
	name   string // the verb and any argument: "stem 'Bass'"
	global bool   // has no deck prefix
}

// Sliders a ramp can move.
var (
	Volume     = Slider{name: "volume"}
	Filter     = Slider{name: "filter"}
	Gain       = Slider{name: "gain"}
	Crossfader = Slider{name: "crossfader", global: true}
	// MasterVolume is the master output: a ramp of it is heard by everyone.
	MasterVolume = Slider{name: "master_volume", global: true}
)

// EQSlider is one EQ band. With VirtualDJ's EQ in stems mode the bands
// move stems: low is the kick, mid vocal, instruments and bass, high the
// hi-hats.
func EQSlider(b EQBand) Slider { return Slider{name: "eq_" + string(b)} }

// StemSlider is one stem's level.
func StemSlider(s Stem) Slider { return Slider{name: "stem '" + string(s) + "'"} }

// EffectSlider is slider n of the effect in slot.
func EffectSlider(slot, n int) Slider {
	return Slider{name: "effect_slider " + strconv.Itoa(slot) + " " + strconv.Itoa(n)}
}

func (s Slider) String() string { return s.name }

func (s Slider) key(d Deck) string {
	k := strings.NewReplacer("'", "", " ", "_").Replace(s.name)
	if s.global {
		return k
	}
	return strconv.Itoa(int(d)) + "_" + k
}

var rampGen atomic.Uint64

// RampOptions shape a ramp.
type RampOptions struct {
	// Steps is how many moves the ramp makes after setting its start
	// value; 0 picks four per beat, at most 64. Each step is one write, so
	// more steps are smoother and cost VirtualDJ more work, not requests:
	// the whole ramp is one request.
	Steps int
	// Shape maps progress 0..1 to 0..1; nil is linear. dj.In(dj.EqualPower)
	// raises an incoming fader on the equal-power law.
	Shape func(float64) float64
}

// Ramp moves a slider on this deck (or a global one, such as the
// crossfader) from one value to another over beats of this deck's beat
// clock. The ramp is scheduled inside VirtualDJ in one request, so it
// keeps time however slow the network is, and follows the deck's tempo.
// Starting another ramp of the same slider on the same deck cancels this
// one: each step only fires while the ramp is the slider's newest (see
// StopRamp). Apply verifies the final value once the ramp has run, using
// the deck's BPM read just before it starts.
func (d Deck) Ramp(s Slider, from, to, beats float64, o RampOptions) Action {
	if !d.valid() {
		return invalid("deck %d outside 1..99", int(d))
	}
	if s.name == "" {
		return invalid("ramp of no slider")
	}
	if !finite(from) || !finite(to) || from < 0 || from > 1 || to < 0 || to > 1 {
		return invalid("ramp %v to %v outside 0..1", from, to)
	}
	if !finite(beats) || beats <= 0 || beats > 1024 {
		return invalid("ramp over %v beats must be within 0..1024", beats)
	}
	steps := o.Steps
	if steps <= 0 {
		steps = int(math.Min(64, math.Max(1, math.Round(beats*4))))
	}
	if steps > 256 {
		return invalid("ramp of %d steps; at most 256", steps)
	}
	target := d.prefix()
	if s.global {
		target = ""
	}
	v := "'$vdjs_ramp_" + s.key(d) + "'"
	g := strconv.FormatUint(rampGen.Add(1), 10)
	set := func(x float64) string {
		return target + s.name + " " + strconv.FormatFloat(math.Round(x*10000)/100, 'f', -1, 64) + "%"
	}
	pts := dj.Ramp(0, beats, from, to, steps, o.Shape)
	parts := []string{"set " + v + " " + g, set(pts[0].Value)}
	wait := d.prefix() + "wait " + strconv.FormatFloat(beats/float64(steps), 'f', -1, 64) + "bt"
	for _, p := range pts[1:] {
		parts = append(parts, wait, "(var_equal "+v+" "+g+" ? "+set(p.Value)+" : nothing)")
	}
	read := target + s.name
	return Action{script: strings.Join(parts, " & "), checks: []check{{
		reads:   []string{read},
		before:  []string{d.prefix() + "get_bpm"},
		beats:   beats,
		ok:      func(_, got []string) bool { x, ok := num(got[0]); return ok && math.Abs(x-to) <= 0.006 },
		want:    fmt.Sprintf("%s at %.3f after %v beats", read, to, beats),
		timeout: 0,
	}}}
}

// Crossfade moves the crossfader from one position to another (0 is
// left) over beats of this deck's clock. The gains follow VirtualDJ's
// crossfader curve setting; a Shape bends the movement on top of it.
func (d Deck) Crossfade(from, to, beats float64, o RampOptions) Action {
	return d.Ramp(Crossfader, from, to, beats, o)
}

// StopRamp cancels any ramp of the slider on this deck, leaving it where
// it is.
func (d Deck) StopRamp(s Slider) Action {
	if !d.valid() {
		return invalid("deck %d outside 1..99", int(d))
	}
	return Action{script: "set '$vdjs_ramp_" + s.key(d) + "' 0"}
}
