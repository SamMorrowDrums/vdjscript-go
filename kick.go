package vdjscript

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go/dj"
)

// KickOffset is deck b's kick attack minus deck a's, in deck a's beats,
// in [-0.5, 0.5): positive means b's kick comes later.
type KickOffset struct {
	Beats   float64
	BPM     float64 // deck a's tempo, for converting to time
	Samples int
}

// Time is the offset as a duration.
func (o KickOffset) Time() time.Duration {
	return time.Duration(o.Beats * 60 / o.BPM * float64(time.Second))
}

// MeasureKicks measures how two playing, beat-matched decks' kicks line
// up, over beats of deck a: what sync really delivers, grid errors
// included. It folds each deck's kick-stem level (get_level, read before
// the fader, so both decks can sit at volume 0 and stay silent) onto deck
// a's beat and compares their attacks. Measure over bars where both
// records have kicks: a drumless bar gives a scattered, wrong answer.
func (c *NetworkControl) MeasureKicks(ctx context.Context, a, b Deck, beats float64) (KickOffset, error) {
	if !a.valid() || !b.valid() || a == b {
		return KickOffset{}, fmt.Errorf("vdjscript: decks %d and %d", int(a), int(b))
	}
	bpmText, err := c.Query(ctx, a.prefix()+"get_bpm")
	if err != nil {
		return KickOffset{}, err
	}
	bpm, _ := num(bpmText)
	q := []string{a.prefix() + "get_beatpos", a.prefix() + "get_level 'Kick'", b.prefix() + "get_level 'Kick'"}
	var pos, la, lb []float64
	first, failures := math.NaN(), 0
	for {
		got, err := c.QueryMany(ctx, q...)
		if err != nil {
			// VirtualDJ stalls briefly under load; a missed sample does not
			// bias the fold, a run of them does.
			if failures++; failures > 5 || ctx.Err() != nil {
				return KickOffset{}, err
			}
			continue
		}
		failures = 0
		p, ok1 := num(got[0])
		x, ok2 := num(got[1])
		y, ok3 := num(got[2])
		if !ok1 || !ok2 || !ok3 {
			return KickOffset{}, fmt.Errorf("vdjscript: kick read %q", strings.Join(got, "|"))
		}
		if math.IsNaN(first) {
			first = p
		}
		if p < first-0.5 {
			return KickOffset{}, fmt.Errorf("%w: deck %d moved back while measuring", ErrJumped, int(a))
		}
		pos, la, lb = append(pos, p), append(la, x), append(lb, y)
		if p-first >= beats {
			break
		}
	}
	ea, eb := dj.Onset(dj.Fold(pos, la, 32)), dj.Onset(dj.Fold(pos, lb, 32))
	return KickOffset{Beats: dj.Phase(ea, eb), BPM: bpm, Samples: len(pos)}, nil
}

// KickLock is the result of LockKicks.
type KickLock struct {
	Before, After KickOffset
	Nudges        int
	Converged     bool
}

// LockKicks lines deck b's kick up with deck a's on two playing, synced
// decks: it measures, moves b by the offset with a relative goto (signed
// gotos are relative and exact, and sync does not pull the phase back),
// rewinds both decks by the window in the same request so every pass
// measures the same kick-bearing bars, and measures again, up to three
// times, until within tolerance. A lock that does not converge reports
// Converged false: don't trust it.
func (c *NetworkControl) LockKicks(ctx context.Context, a, b Deck, beats float64, tolerance time.Duration) (KickLock, error) {
	var r KickLock
	off, err := c.MeasureKicks(ctx, a, b, beats)
	if err != nil {
		return r, err
	}
	r.Before, r.After = off, off
	for r.Nudges < 3 && off.Time().Abs() > tolerance {
		back := math.Floor(beats)
		// Moving b later in its record makes its kick land earlier.
		s := fmt.Sprintf("%sgoto %+.4f & %sgoto %+.4f", a.prefix(), -back, b.prefix(), off.Beats-back)
		if err := c.admit(s); err != nil {
			return r, err
		}
		if _, err := c.Execute(ctx, s); err != nil {
			return r, err
		}
		r.Nudges++
		if err := pause(ctx, 300*time.Millisecond); err != nil {
			return r, err
		}
		if off, err = c.MeasureKicks(ctx, a, b, beats); err != nil {
			return r, err
		}
		r.After = off
	}
	r.Converged = off.Time().Abs() <= tolerance
	return r, nil
}
