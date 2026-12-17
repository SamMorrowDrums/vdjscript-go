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
