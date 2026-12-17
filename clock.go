package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// Clock follows one playing deck's beat position on the local clock, so a
// program can act exactly on a beat. Polling a deck and acting when the
// beat has passed always lands late, by the poll interval plus the round
// trip (measured: 30 to 150 ms). A Clock instead fits beat = a + b·t from a
// few timed reads, with the slope from the deck's own BPM, then sleeps
// until just before the beat and sends early by half the round trip.
// Measured landings: within ±8 ms.
//
// For moves that need no reaction to the music, Deck.AfterBeats and
// Deck.Ramp schedule inside VirtualDJ instead and need no clock.
type Clock struct {
	mu     sync.RWMutex // protects the fitted mapping, not Late or FastLead
	c      *NetworkControl
	deck   Deck
	t0     time.Time
	a, b   float64
	rtt    time.Duration
	fitted time.Time
	// Late shifts every send later; sending half a round trip early was
	// measured to land about 10 ms before the beat.
	Late time.Duration
	// FastLead is how early At sends actions the fast path carries; they
	// apply within a millisecond of sending, so it is 0 by default.
	FastLead time.Duration
}

// ErrNotPlaying is returned when a Clock's deck is not advancing.
var ErrNotPlaying = errors.New("vdjscript: deck is not playing")

// ErrJumped reports that the deck's position no longer matches
// the fit, after a goto, loop or restart; the clock has refitted, so the
// caller can decide whether the beat it wanted still makes sense.
var ErrJumped = errors.New("vdjscript: deck position jumped")

// Clock returns a beat clock for a deck. It is fitted on first use, and
// should be fitted (Fit) before the first timed event: a lazy fit inside
// At landed a cue 23.6 ms late.
func (c *NetworkControl) Clock(d Deck) *Clock {
	return &Clock{c: c, deck: d, Late: 10 * time.Millisecond}
}

// Fit samples the deck n times (at least 3) and fits its beat line.
// Readers keep using the previous mapping until the new fit is ready.
func (k *Clock) Fit(ctx context.Context, n int) error {
	if n < 3 {
		n = 3
	}
	bpmText, err := k.c.Query(ctx, k.deck.prefix()+"get_bpm")
	if err != nil {
		return err
	}
	bpm, ok := num(bpmText)
	if !ok || bpm < 30 {
		return fmt.Errorf("vdjscript: clock: deck %d BPM %q", int(k.deck), bpmText)
	}
	b := bpm / 60
	t0 := time.Now()
	type sample struct {
		t, beat float64
		rtt     time.Duration
	}
	var ss []sample
	for i := 0; i < n; i++ {
		start := time.Now()
		text, err := k.c.Query(ctx, k.deck.prefix()+"get_beatpos")
		end := time.Now()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue
		}
		beat, ok := num(text)
		if !ok {
			continue
		}
		ss = append(ss, sample{start.Add(end.Sub(start) / 2).Sub(t0).Seconds(), beat, end.Sub(start)})
	}
	if len(ss) < 3 {
		return fmt.Errorf("vdjscript: clock: deck %d: %d beat samples", int(k.deck), len(ss))
	}
	if ss[len(ss)-1].beat-ss[0].beat < 0.5*b*(ss[len(ss)-1].t-ss[0].t) {
		return fmt.Errorf("%w: deck %d", ErrNotPlaying, int(k.deck))
	}
	// The slowest third of round trips carry the most timing error.
	sort.Slice(ss, func(i, j int) bool { return ss[i].rtt < ss[j].rtt })
	keep := ss[:len(ss)-len(ss)/3]
	offs := make([]float64, len(keep))
	for i, s := range keep {
		offs[i] = s.beat - b*s.t
	}
	sort.Float64s(offs)
	k.mu.Lock()
	k.t0, k.b, k.a = t0, b, offs[len(offs)/2]
	k.rtt = keep[len(keep)/2].rtt
	k.fitted = time.Now()
	k.mu.Unlock()
	return nil
}

// Beat is the predicted beat position now.
func (k *Clock) Beat() float64 {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.a + k.b*time.Since(k.t0).Seconds()
}

// BPM is the fitted tempo.
func (k *Clock) BPM() float64 {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.b * 60
}

// RTT is the median round trip of the last fit.
func (k *Clock) RTT() time.Duration {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.rtt
}

// TimeOf is the local time the deck reaches beat.
func (k *Clock) TimeOf(beat float64) time.Time {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.timeOf(beat)
}

func (k *Clock) timeOf(beat float64) time.Time {
	return k.t0.Add(time.Duration((beat - k.a) / k.b * float64(time.Second)))
}

// refitEvery bounds drift between the fit and the deck: the audio clock
// and the wall clock drift apart slowly, and pitch moves.
const refitEvery = 4 * time.Second

const minRefitLead = 600 * time.Millisecond

// At sends actions so they land when the deck reaches beat, and returns
// the beat predicted at the moment of sending. It refits when the fit is
// old; if a refit finds the deck has jumped by more than a quarter beat
// (a goto, a loop wrapping, a restart) it returns ErrJumped without
// sending. Loops break any beat clock, because the position wraps: time
// moves after a loop from a fit made before it, or use Deck.AfterBeats.
func (k *Clock) At(ctx context.Context, beat float64, actions ...Action) (float64, error) {
	script, err := join(actions)
	if err != nil {
		return 0, err
	}
	if err := k.c.admit(script); err != nil {
		return 0, err
	}
	fast := k.c.carried(actions)
	if k.BPM() == 0 {
		if err := k.Fit(ctx, 9); err != nil {
			return 0, err
		}
	}
	for {
		k.mu.RLock()
		send := k.timeOf(beat).Add(-(k.rtt/2 - k.Late))
		if fast {
			send = k.timeOf(beat).Add(-k.FastLead)
		}
		fitted, oldT0, oldA, oldB := k.fitted, k.t0, k.a, k.b
		k.mu.RUnlock()
		wait := time.Until(send)
		refitAt := fitted.Add(refitEvery)
		if time.Until(refitAt) <= 0 && wait > minRefitLead {
			if err := k.Fit(ctx, 7); err != nil {
				return 0, err
			}
			// Compare predictions for the same instant, not the beats
			// before and after the (potentially slow) samples.
			k.mu.RLock()
			now := time.Now()
			shift := k.a + k.b*now.Sub(k.t0).Seconds() - (oldA + oldB*now.Sub(oldT0).Seconds())
			k.mu.RUnlock()
			if math.Abs(shift) > 0.25 {
				return 0, fmt.Errorf("%w: deck %d by %+.2f beats", ErrJumped, int(k.deck), shift)
			}
			continue
		}
		if wait > 30*time.Millisecond {
			wake := send.Add(-20 * time.Millisecond)
			if refitAt.Before(send.Add(-minRefitLead)) {
				wake = refitAt
			}
			if err := pause(ctx, time.Until(wake)); err != nil {
				return 0, err
			}
			continue
		}
		for time.Now().Before(send) {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		sent := k.Beat()
		return sent, k.c.send(ctx, script, actions)
	}
}
