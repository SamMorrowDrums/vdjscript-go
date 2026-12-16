package dj

import "math"

// DB is an amplitude gain in decibels: 20·log10(g). 0 is -Inf.
func DB(gain float64) float64 { return 20 * math.Log10(gain) }

// Gain is the amplitude gain for a level in decibels.
func Gain(db float64) float64 { return math.Pow(10, db/20) }

// Curve is a crossfade law: the gains of the outgoing and incoming
// sides at progress x from 0 (all outgoing) to 1 (all incoming).
type Curve func(x float64) (out, in float64)

// Linear keeps the summed amplitude: right for the same or in-phase
// material, but dips about 3 dB in the middle for unrelated records.
func Linear(x float64) (out, in float64) {
	x = clamp01(x)
	return 1 - x, x
}

// EqualPower keeps the summed power (sine law): right for two unrelated
// records, with no dip in the middle; identical material rises 3 dB.
// https://www.hsu-hh.de/ant/wp-content/uploads/sites/699/2017/10/Fink-Holters-Z%C3%B6lzer-2016-Signal-matched-power-complementary-cross-fading-and-dry-wet-mixing.pdf
func EqualPower(x float64) (out, in float64) {
	x = clamp01(x)
	return math.Cos(math.Pi / 2 * x), math.Sin(math.Pi / 2 * x)
}

// Cut holds both sides at full until x passes the middle, like a DJ
// mixer's sharp scratch curve.
func Cut(x float64) (out, in float64) {
	x = clamp01(x)
	return math.Min(1, 2-2*x), math.Min(1, 2*x)
}

func clamp01(x float64) float64 { return math.Max(0, math.Min(1, x)) }

// MatchLoudness is the gain in dB to bring a record measured at from to
// the level to, in the same measure (LUFS for both, for instance),
// limited so its true peak stays under ceiling dBTP. Pass +Inf for peak
// when it is unknown.
func MatchLoudness(from, to, peak, ceiling float64) float64 {
	return math.Min(to-from, ceiling-peak)
}
