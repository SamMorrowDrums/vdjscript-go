package dj

// Step is one point of a ramp: set Value when the clock reaches Beat.
type Step struct {
	Beat  float64
	Value float64
}

// Ramp lays out a move from one value to another over beats, in steps
// equal intervals, starting at beat start. It returns steps+1 points, the
// first at start with from, the last at start+beats with to. shape maps
// progress 0..1 onto 0..1; nil is linear. Schedule the points by beat, not
// wall time, so a tempo change mid-ramp stays on the music.
func Ramp(start, beats, from, to float64, steps int, shape func(float64) float64) []Step {
	if steps < 1 {
		steps = 1
	}
	out := make([]Step, steps+1)
	for i := range out {
		x := float64(i) / float64(steps)
		y := x
		if shape != nil {
			y = shape(x)
		}
		out[i] = Step{start + beats*x, from + (to-from)*y}
	}
	return out
}

// In is the incoming side of a crossfade law as a ramp shape, so a fader
// ramp can follow EqualPower: Ramp(..., In(dj.EqualPower)).
func In(c Curve) func(float64) float64 {
	return func(x float64) float64 { _, in := c(x); return in }
}

// Out is the outgoing side of a crossfade law as a falling shape from 0
// to 1: use it with from = the start level and to = 0.
func Out(c Curve) func(float64) float64 {
	return func(x float64) float64 { out, _ := c(x); return 1 - out }
}
