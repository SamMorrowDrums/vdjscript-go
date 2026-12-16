package dj

import "math"

// Fold averages a level sampled at beat positions into bins per beat, so
// a sound that recurs every beat (a kick) shows as a profile of where in
// the beat it sits. Bins with no sample read 0.
func Fold(positions, levels []float64, bins int) []float64 {
	sums, counts := make([]float64, bins), make([]float64, bins)
	for i, p := range positions {
		if i >= len(levels) {
			break
		}
		b := int((p - math.Floor(p)) * float64(bins))
		if b >= bins {
			b = bins - 1
		}
		sums[b] += levels[i]
		counts[b]++
	}
	for b := range sums {
		if counts[b] > 0 {
			sums[b] /= counts[b]
		}
	}
	return sums
}

// Onset is where a folded profile first rises through half its maximum
// before the peak, in beats 0..1: the attack. Use it, not the peak, to
// line up two kicks: a kick with a long tail peaks well after its attack,
// and matching peaks left one record 50-60 ms late, which was heard.
func Onset(profile []float64) float64 {
	n := len(profile)
	if n == 0 {
		return 0
	}
	best := Peak(profile)
	bi := int(best * float64(n))
	if bi >= n {
		bi = n - 1
	}
	half := profile[bi] / 2
	for k := 1; k < n; k++ {
		i := (bi - k + n) % n
		if profile[i] < half {
			j := (i + 1) % n
			f := 0.0
			if profile[j] != profile[i] {
				f = (half - profile[i]) / (profile[j] - profile[i])
			}
			return math.Mod((float64(i)+0.5+f)/float64(n)+1, 1)
		}
	}
	return (float64(bi) + 0.5) / float64(n)
}

// Peak is the profile's maximum in beats 0..1, refined by a parabola
// through its neighbours.
func Peak(profile []float64) float64 {
	n := len(profile)
	if n == 0 {
		return 0
	}
	best := 0
	for b := range profile {
		if profile[b] > profile[best] {
			best = b
		}
	}
	l, r := profile[(best+n-1)%n], profile[(best+1)%n]
	shift := 0.0
	if den := l - 2*profile[best] + r; den != 0 {
		shift = 0.5 * (l - r) / den
	}
	return math.Mod((float64(best)+0.5+shift)/float64(n)+1, 1)
}
