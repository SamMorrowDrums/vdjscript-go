package scratch

import (
	"fmt"
	"sort"
)

// patterns build each named scratch as a score spanning beats, moving the
// record up to ms. They are approximations of the hand technique: fader
// clicks are placed at fixed fractions of each stroke.
var patterns = map[string]func(ms, beats float64) []Stroke{
	// Baby: forward and back with the fader open.
	"baby": func(ms, b float64) []Stroke {
		return []Stroke{{Beats: b / 2, MS: ms, Ease: InOut}, {Beats: b / 2, MS: -ms, Ease: InOut}}
	},
	// Forward: only the push is heard; the pull back is cut.
	"forward": func(ms, b float64) []Stroke {
		return []Stroke{{Beats: b / 2, MS: ms, Ease: Out}, {Beats: b / 2, MS: -ms, Ease: InOut, Cuts: []Cut{{0, 1}}}}
	},
	// Chirp: the fader closes as the push ends and opens as the pull
	// starts, so the sound clips at the turn.
	"chirp": func(ms, b float64) []Stroke {
		return []Stroke{
			{Beats: b / 2, MS: ms, Ease: InOut, Cuts: []Cut{{0.6, 1}}},
			{Beats: b / 2, MS: -ms, Ease: InOut, Cuts: []Cut{{0.4, 1}}},
		}
	},
	// Transformer: a slow baby chopped into even fader taps.
	"transformer": func(ms, b float64) []Stroke {
		taps := []Cut{{0.125, 0.25}, {0.375, 0.5}, {0.625, 0.75}, {0.875, 1}}
		return []Stroke{{Beats: b / 2, MS: ms, Cuts: taps}, {Beats: b / 2, MS: -ms, Cuts: taps}}
	},
	// Flare (one click): the fader starts open and clicks shut once in
	// the middle of each stroke.
	"flare": func(ms, b float64) []Stroke {
		click := []Cut{{0.45, 0.55}}
		return []Stroke{{Beats: b / 2, MS: ms, Cuts: click}, {Beats: b / 2, MS: -ms, Cuts: click}}
	},
	// Scribble: a tense hand shaking the record over a short span.
	"scribble": func(ms, b float64) []Stroke {
		const n = 8
		var s []Stroke
		for i := 0; i < n; i++ {
			d := ms / 4
			if i%2 == 1 {
				d = -d
			}
			s = append(s, Stroke{Beats: b / n, MS: d, Ease: Sine})
		}
		return s
	},
	// Tear: one push, then the pull split in two with a stop between.
	"tear": func(ms, b float64) []Stroke {
		return []Stroke{
			{Beats: b * 0.4, MS: ms, Ease: InOut},
			{Beats: b * 0.25, MS: -ms / 2, Ease: InOut},
			{Beats: b * 0.1, Ease: Hold},
			{Beats: b * 0.25, MS: -ms / 2, Ease: InOut},
		}
	},
	// Orbit (two-click flare): the fader clicks shut twice on each stroke,
	// cutting each into three sounds.
	"orbit": func(ms, b float64) []Stroke {
		clicks := []Cut{{0.3, 0.37}, {0.63, 0.7}}
		return []Stroke{{Beats: b / 2, MS: ms, Cuts: clicks}, {Beats: b / 2, MS: -ms, Cuts: clicks}}
	},
	// Crab: four fast fader taps on a slow push, the return cut.
	"crab": func(ms, b float64) []Stroke {
		taps := []Cut{{0, 0.15}, {0.22, 0.37}, {0.44, 0.59}, {0.66, 0.81}, {0.88, 1}}
		return []Stroke{
			{Beats: b / 2, MS: ms, Cuts: taps},
			{Beats: b / 2, MS: -ms, Ease: InOut, Cuts: []Cut{{0, 1}}},
		}
	},
	// Twiddle: two quick taps on each stroke.
	"twiddle": func(ms, b float64) []Stroke {
		taps := []Cut{{0.2, 0.4}, {0.6, 0.8}}
		return []Stroke{{Beats: b / 2, MS: ms, Cuts: taps}, {Beats: b / 2, MS: -ms, Cuts: taps}}
	},
	// Stab: a short, fast push heard, then a cut return.
	"stab": func(ms, b float64) []Stroke {
		return []Stroke{
			{Beats: b * 0.25, MS: ms, Ease: Out},
			{Beats: b * 0.75, MS: -ms, Ease: InOut, Cuts: []Cut{{0, 1}}},
		}
	},
}

// Names lists the named patterns.
func Names() []string {
	n := make([]string, 0, len(patterns))
	for k := range patterns {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

// Pattern returns the named scratch as a score lasting beats and moving
// the record up to ms milliseconds of record time (about 150-400 ms for
// a vocal stab). Every named pattern returns the record to where it
// started, so a pattern repeats in place.
func Pattern(name string, ms, beats float64) ([]Stroke, error) {
	f, ok := patterns[name]
	if !ok {
		return nil, fmt.Errorf("scratch: unknown pattern %q (have %v)", name, Names())
	}
	s := f(ms, beats)
	if err := Validate(s); err != nil {
		return nil, err
	}
	return s, nil
}

// Step is one part of a combo: a named pattern repeated Repeat times
// (at least once), each lasting Beats and moving up to MS.
type Step struct {
	Pattern string  `json:"pattern"`
	MS      float64 `json:"ms"`
	Beats   float64 `json:"beats"`
	Repeat  int     `json:"repeat,omitempty"`
}

// Combo joins named patterns into one score, so a routine can switch
// technique mid-phrase (two bars of baby, then chirps, then a crab).
// Like the patterns, it returns the record to where it started.
func Combo(steps []Step) ([]Stroke, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("scratch: empty combo")
	}
	var out []Stroke
	for i, st := range steps {
		s, err := Pattern(st.Pattern, st.MS, st.Beats)
		if err != nil {
			return nil, fmt.Errorf("scratch: combo step %d: %w", i, err)
		}
		out = append(out, Repeat(s, max(st.Repeat, 1))...)
	}
	return out, nil
}

// Build plays one bar of each named pattern in turn, halving the cell
// length each bar (a whole bar, then half a bar, and so on down to a
// quarter beat), so a routine gets denser towards the drop. beatsPerBar
// is usually 4. Short cells are fast: check the result with
// ValidateAtTempo at the set's BPM.
func Build(names []string, ms, beatsPerBar float64) ([]Stroke, error) {
	if !(beatsPerBar > 0) {
		return nil, fmt.Errorf("scratch: beats per bar %v must be positive", beatsPerBar)
	}
	steps := make([]Step, len(names))
	cell := beatsPerBar
	for i, n := range names {
		if cell < 0.25 {
			cell = 0.25
		}
		steps[i] = Step{Pattern: n, MS: ms, Beats: cell, Repeat: int(beatsPerBar/cell + 0.5)}
		cell /= 2
	}
	return Combo(steps)
}
