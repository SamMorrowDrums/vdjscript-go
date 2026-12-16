package dj

import (
	"math"
	"sort"
)

// LoopLengths are the loop sizes, in beats, that DJ software offers on its
// pads. A convention, not a limit.
var LoopLengths = []float64{0.25, 0.5, 1, 2, 4, 8, 16, 32}

// Bar is one bar's measured activity: any features that describe what
// plays in it, such as per-stem levels, each comparable across bars.
type Bar []float64

// LoopCandidate is a stretch of bars that repeats well enough to loop.
type LoopCandidate struct {
	Bar    int     // first bar, 0-based index into the bars given
	Length int     // bars in the loop
	Repeat float64 // mean cosine similarity of each bar to the bar Length later, 0..1
	Spread float64 // mean distance of the bars from the loop's mean, 0 when every bar is alike
	Score  float64 // Repeat - Spread - weight·activity on the avoided features
}

// FindLoops scores every loop of each length (in bars) starting on a
// multiple of its own length, so a 4-bar loop starts on a 4-bar line.
// A loop sounds seamless when the bars after it carry on as the loop
// does, which is what Repeat measures: bar n against bar n+Length, as in
// self-similarity analysis of music structure. avoid lists feature indexes
// (a vocal stem, say) whose activity counts against a loop, weighted by
// weight. Results come best first. The score is this library's
// heuristic, not a standard: check the top candidates by ear.
func FindLoops(bars []Bar, lengths []int, avoid []int, weight float64) []LoopCandidate {
	var out []LoopCandidate
	for _, l := range lengths {
		if l < 1 {
			continue
		}
		for n := 0; n+2*l <= len(bars); n += l {
			c := LoopCandidate{Bar: n, Length: l}
			for j := 0; j < l; j++ {
				c.Repeat += cosine(bars[n+j], bars[n+l+j])
			}
			c.Repeat /= float64(l)
			c.Spread = spread(bars[n : n+l])
			act := 0.0
			for _, i := range avoid {
				for j := 0; j < l; j++ {
					if i < len(bars[n+j]) {
						act += bars[n+j][i]
					}
				}
			}
			act /= float64(l)
			c.Score = c.Repeat - c.Spread - weight*act
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

func cosine(a, b Bar) float64 {
	var ab, aa, bb float64
	for i := range a {
		if i < len(b) {
			ab += a[i] * b[i]
			aa += a[i] * a[i]
			bb += b[i] * b[i]
		}
	}
	if aa == 0 || bb == 0 {
		if aa == bb {
			return 1 // both silent
		}
		return 0
	}
	return ab / math.Sqrt(aa*bb)
}

func spread(bars []Bar) float64 {
	if len(bars) < 2 {
		return 0
	}
	mean := make([]float64, len(bars[0]))
	for _, b := range bars {
		for i := range mean {
			if i < len(b) {
				mean[i] += b[i] / float64(len(bars))
			}
		}
	}
	d := 0.0
	for _, b := range bars {
		s := 0.0
		for i := range mean {
			if i < len(b) {
				s += (b[i] - mean[i]) * (b[i] - mean[i])
			}
		}
		d += math.Sqrt(s)
	}
	return d / float64(len(bars))
}
