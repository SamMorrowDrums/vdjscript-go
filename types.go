package vdjscript

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// Deck is a VirtualDJ deck number, 1 to 99. Every Deck action is prefixed
// with its deck, so it never falls back to the GUI's selected deck.
type Deck int

// Stem is a VirtualDJ stem part.
type Stem string

const (
	Vocal  Stem = "Vocal"
	Instru Stem = "Instru" // everything except vocals, bass and drums
	Bass   Stem = "Bass"
	Kick   Stem = "Kick"
	HiHat  Stem = "HiHat"
)

// Stems lists every stem in mixer order.
var Stems = []Stem{Vocal, Instru, Bass, Kick, HiHat}

func (s Stem) valid() bool {
	for _, k := range Stems {
		if s == k {
			return true
		}
	}
	return false
}

// EQBand is one band of a deck's three-band EQ.
type EQBand string

const (
	Low  EQBand = "low"
	Mid  EQBand = "mid"
	High EQBand = "high"
)

// EQBands lists the bands from low to high.
var EQBands = []EQBand{Low, Mid, High}

// Effect is a VirtualDJ effect plugin name. The constants are the effects
// bundled with VirtualDJ 2026 whose controls were mapped live; any
// installed plugin name also works.
type Effect string

const (
	Echo       Effect = "Echo"
	EchoOut    Effect = "Echo Out"
	Flanger    Effect = "Flanger"
	LoopOut    Effect = "Loop Out"
	Phaser     Effect = "Phaser"
	Reverb     Effect = "Reverb"
	ScaleDown  Effect = "Scale Down"
	SlipRoll   Effect = "Slip Roll"
	BackspinFX Effect = "Backspin"
	BeatGrid   Effect = "Beat Grid"
	BrakeStart Effect = "BrakeStart"
	Cut        Effect = "Cut"
	Distortion Effect = "Distortion"
	Riser      Effect = "Riser"
	Noise      Effect = "Noise"
	Sweep      Effect = "Sweep"
	PingPong   Effect = "Ping Pong"
	Pan        Effect = "Pan"
	PitchFX    Effect = "Pitch"
	Slicer     Effect = "Slicer"
	Spiral     Effect = "Spiral"
	Wahwah     Effect = "Wahwah"
	Delay      Effect = "Delay"
	FilterFX   Effect = "Filter"
	LoopRoll   Effect = "Loop Roll"
)

// Effects lists the Effect constants.
var Effects = []Effect{Echo, EchoOut, Flanger, LoopOut, Phaser, Reverb, ScaleDown, SlipRoll,
	BackspinFX, BeatGrid, BrakeStart, Cut, Distortion, Riser, Noise, Sweep, PingPong, Pan,
	PitchFX, Slicer, Spiral, Wahwah, Delay, FilterFX, LoopRoll}

// Fractions (0..1) are used for every slider: 0.5 is centre. VirtualDJ
// reads sliders back with two decimals.
const sliderTolerance = 0.0051

func fraction(v float64) (string, bool) {
	if math.IsNaN(v) || v < 0 || v > 1 {
		return "", false
	}
	return strconv.FormatFloat(math.Round(v*10000)/100, 'f', -1, 64) + "%", true
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func num(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v, err == nil && finite(v)
}

func near(want, tol float64) func(_, got []string) bool {
	return func(_, got []string) bool {
		v, ok := num(got[0])
		return ok && math.Abs(v-want) <= tol
	}
}

// boolean parses VirtualDJ's on/off replies: "yes"/"no" from Query and
// "on"/"off" inside get_text.
func boolean(s string) (value, ok bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "yes", "on", "true", "1":
		return true, true
	case "no", "off", "false", "0":
		return false, true
	}
	return false, false
}

func is(want bool) func(_, got []string) bool {
	return func(_, got []string) bool {
		v, ok := boolean(got[0])
		return ok && v == want
	}
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func ms(d time.Duration) time.Duration { return d.Round(time.Millisecond) }

func quote(s string) (string, bool) {
	if strings.TrimSpace(s) == "" || strings.ContainsAny(s, "\"`'\\") || strings.ContainsFunc(s, isControl) {
		return "", false
	}
	return "'" + s + "'", true
}
