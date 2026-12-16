package dj

import "math"

func fmod(x, m float64) float64 { return x - m*math.Floor(x/m) }

// Phase is how far deck b's beat is ahead of deck a's, in beats in
// [-0.5, 0.5), from positions read at the same instant. It aligns beats,
// not bars: use Grid for bar and phrase position.
func Phase(a, b float64) float64 { return fmod(b-a+0.5, 1) - 0.5 }

// Grid is a record's musical bar structure on its beat positions. A
// software beatgrid's bar numbers are often not the music's: anchor the
// grid on a verified downbeat, not on beat zero.
type Grid struct {
	Downbeat    float64 // the beat position of any musical bar 1, beat 1
	BeatsPerBar int     // 4 when zero
}

func (g Grid) bar() float64 {
	if g.BeatsPerBar <= 0 {
		return 4
	}
	return float64(g.BeatsPerBar)
}

// Bar is the 1-based bar containing position p.
func (g Grid) Bar(p float64) int { return int(math.Floor((p-g.Downbeat)/g.bar())) + 1 }

// BeatInBar is p's offset into its bar, 0 on the downbeat.
func (g Grid) BeatInBar(p float64) float64 { return fmod(p-g.Downbeat, g.bar()) }

// BarStart is the position of 1-based bar n.
func (g Grid) BarStart(n int) float64 { return g.Downbeat + float64(n-1)*g.bar() }

// Next is the first boundary of a span of bars strictly after p: with
// bars 16 it is the next 16-bar phrase line. Pass p-ε to include p.
func (g Grid) Next(p float64, bars int) float64 {
	span := g.bar() * float64(bars)
	return g.Downbeat + span*(math.Floor((p-g.Downbeat)/span)+1)
}

// Snap is the grid line of a span of beats nearest p: Snap(p, 1) is the
// nearest beat, Snap(p, 4) the nearest bar line.
func (g Grid) Snap(p, beats float64) float64 {
	return g.Downbeat + beats*math.Round((p-g.Downbeat)/beats)
}

// Entry is where to start an incoming record so that its downbeat lands
// on change on the outgoing record's clock, with pickup beats of
// anacrusis (a vocal or fill that leads into the downbeat) sounding
// first. start is on the outgoing clock, park on the incoming record.
func Entry(change, downbeat, pickup float64) (start, park float64) {
	return change - pickup, downbeat - pickup
}
