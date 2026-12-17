package scratch

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	vdjscript "github.com/SamMorrowDrums/vdjscript-go"
)

// Timeline maps beats to local times. *vdjscript.Clock implements it, so
// a score can be played in time with another deck; Tempo is a fixed one.
type Timeline interface {
	TimeOf(beat float64) time.Time
}

// Tempo is a fixed timeline: beat 0 at Start, BPM beats a minute.
type Tempo struct {
	Start time.Time
	BPM   float64
}

// TimeOf implements Timeline.
func (t Tempo) TimeOf(beat float64) time.Time {
	return t.Start.Add(time.Duration(beat * 60 / t.BPM * float64(time.Second)))
}

// Gate sets the scratched deck's channel fader (Deck.SetVolume) for
// cuts: Open while the fader is open, Closed (usually 0) while it is
// cut. The fader is left at Open when the score ends or fails.
type Gate struct {
	Open   float64 `json:"open"`
	Closed float64 `json:"closed"`
}

// Player scratches one deck.
type Player struct {
	Doer vdjscript.Doer
	Deck vdjscript.Deck
	// Gate, if set, plays the score's cuts on the deck's fader; without
	// it cuts are ignored and the fader is never moved.
	Gate *Gate
	// Cue actions are sent with the first touch, to put the record on
	// the sound to scratch: Deck.JumpToHotCue for a hot cue, or
	// Deck.Goto for a chop point. They need Network Control (a midi.Port
	// alone carries only mapped controls).
	Cue []vdjscript.Action
	// Step is the sampling interval, 1 ms by default. Each sample waits
	// for the Doer, so over Network Control the rate falls to the round
	// trip on its own.
	Step time.Duration
	// Hold keeps the platter touched after the score, to chain scores
	// without the record playing in between. It is always released on an
	// error or cancellation.
	Hold bool
	// JogLead sends platter turns this much before the score's time, to
	// cancel the latency between sending a turn and the record moving.
	// FaderLead does the same for fader cuts. Negative values send late.
	// Rehearsal over MIDI on VirtualDJ measured the jog trailing by about
	// 20 ms, and JogLead 20 ms with FaderLead -20 ms cut the RMS error
	// to 3 to 5 ms. Each must be within ±MaxLead.
	JogLead   time.Duration
	FaderLead time.Duration

	// For tests.
	now   func() time.Time
	sleep func(ctx context.Context, d time.Duration) error
}

// minMove is the smallest platter turn sent; smaller ones wait for the
// next sample.
const minMove = 0.05 // ms

// maxWheel is the largest turn one Deck.Wheel accepts.
const maxWheel = 2000 // ms

// MaxLead bounds Player.JogLead and Player.FaderLead.
const MaxLead = time.Second

// ErrExpired means the score ended before Play could touch the platter.
var ErrExpired = errors.New("scratch: score already ended")

// Play scratches score on the deck, starting when tl reaches beat. It
// touches the platter at the start, follows the score's position and
// cuts sample by sample, and lifts the platter at the end (unless Hold),
// so the record plays on from where the score left it. With JogLead or
// FaderLead set, the first touch comes that much before beat and the
// release that much after the score's end. If ctx is
// cancelled or playback fails, it attempts to lift the platter and open
// the gate before returning. Stroke timing is refreshed at each boundary,
// when either lead-adjusted cursor first reaches it. A shift of more than
// a quarter beat at that boundary aborts with vdjscript.ErrJumped.
// If the entire score has already elapsed, Play returns ErrExpired
// without sending actions.
// Play does not fit the timeline or query VirtualDJ to detect jumps.
// A Doer that also implements FastPath must carry the required controls
// and cues; Play checks them before sending any action.
func (p *Player) Play(ctx context.Context, tl Timeline, beat float64, score []Stroke) (err error) {
	if p.Doer == nil {
		return errors.New("scratch: no Doer")
	}
	if e := p.Deck.Touch(true).Err(); e != nil {
		return e
	}
	if err := Validate(score); err != nil {
		return err
	}
	if tl == nil || math.IsNaN(beat) || math.IsInf(beat, 0) {
		return errors.New("scratch: a timeline and finite start beat are required")
	}
	if t, ok := tl.(Tempo); ok && !(t.BPM > 0 && t.BPM < 1000) {
		return fmt.Errorf("scratch: tempo %v BPM outside (0, 1000)", t.BPM)
	}
	if p.Gate != nil {
		for _, v := range []float64{p.Gate.Open, p.Gate.Closed} {
			if e := p.Deck.SetVolume(v).Err(); e != nil {
				return fmt.Errorf("scratch: gate: %w", e)
			}
		}
	}
	for _, l := range []time.Duration{p.JogLead, p.FaderLead} {
		if l > MaxLead || l < -MaxLead {
			return fmt.Errorf("scratch: lead %v outside ±%v", l, MaxLead)
		}
	}
	for i, a := range p.Cue {
		if a.Err() != nil {
			return fmt.Errorf("scratch: cue %d: %w", i, a.Err())
		}
	}
	if fast, ok := p.Doer.(vdjscript.FastPath); ok {
		if err := p.checkFastPath(fast, score); err != nil {
			return err
		}
	}
	now, sleep := p.now, p.sleep
	if now == nil {
		now = time.Now
	}
	if sleep == nil {
		sleep = sleepCtx
	}
	step := p.Step
	if step <= 0 {
		step = time.Millisecond
	}

	n := len(score)
	beats := make([]float64, n+1)
	at := make([]time.Time, n+1)
	pos := make([]float64, n+1)
	resolved := make([]Stroke, n)
	beats[0], at[0] = beat, tl.TimeOf(beat)
	for i, s := range score {
		beats[i+1] = beats[i] + s.Beats
		at[i+1] = tl.TimeOf(beats[i+1])
		if _, err := s.resolve(i, at[i+1].Sub(at[i]).Seconds()*1000); err != nil {
			return err
		}
	}

	// The jog plays the score at wall time + JogLead, the fader at wall
	// time + FaderLead, so the run spans the earliest start to the latest
	// end of the two.
	lead := max(0, p.JogLead, p.FaderLead)
	lag := min(0, p.JogLead, p.FaderLead)

	// Once either cursor reaches a stroke, its start is shared with the
	// previous stroke, and its duration stays fixed for both cursors.
	checkBoundary := func(i int, observed time.Time) error {
		ref := max(0, i-1)
		beatsShift := observed.Sub(at[i]).Seconds() * score[ref].Beats / at[ref+1].Sub(at[ref]).Seconds()
		if math.Abs(beatsShift) > 0.25 {
			return fmt.Errorf("scratch: %w at beat %g (boundary shifted by %+.2f beats)", vdjscript.ErrJumped, beats[i], beatsShift)
		}
		return nil
	}
	prepare := func(i int) error {
		at[i+1] = tl.TimeOf(beats[i+1])
		s, err := score[i].resolve(i, at[i+1].Sub(at[i]).Seconds()*1000)
		if err != nil {
			return err
		}
		resolved[i], pos[i+1] = s, pos[i]+s.position(1)
		return nil
	}
	for {
		if err := sleep(ctx, at[0].Add(-lead).Sub(now())); err != nil {
			return err
		}
		start := tl.TimeOf(beat)
		if err := checkBoundary(0, start); err != nil {
			return err
		}
		at[0] = start
		if err := prepare(0); err != nil {
			return err
		}
		if !now().Before(start.Add(-lead)) {
			break
		}
	}
	prepared := 1
	checkedEnd := false
	// locate finds the stroke and fraction at score time x, clamped to
	// the portion prepared so far.
	locate := func(x time.Time) (int, float64) {
		if !x.After(at[0]) {
			return 0, 0
		}
		if !x.Before(at[prepared]) {
			return prepared - 1, 1
		}
		i := sort.Search(prepared, func(k int) bool { return at[k+1].After(x) })
		return i, float64(x.Sub(at[i])) / float64(at[i+1].Sub(at[i]))
	}

	var sent float64 // record offset sent so far, ms
	open := true
	touched := false
	defer func() {
		if !touched || err == nil {
			return
		}
		cctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		acts := []vdjscript.Action{p.Deck.Touch(false)}
		if p.Gate != nil {
			acts = append(acts, p.Deck.SetVolume(p.Gate.Open))
		}
		if e := p.Doer.Do(cctx, acts...); e != nil {
			err = errors.Join(err, fmt.Errorf("scratch: release: %w", e))
		}
	}()

	// turn moves the platter to target; final sends even a turn below
	// minMove, down to a nanosecond of record.
	turn := func(target float64, final bool) []vdjscript.Action {
		least := minMove
		if final {
			least = 1e-6
		}
		var acts []vdjscript.Action
		for d := target - sent; math.Abs(d) >= least; d = target - sent {
			by := time.Duration(math.Max(-maxWheel, math.Min(maxWheel, d)) * float64(time.Millisecond))
			acts = append(acts, p.Deck.Wheel(by))
			sent += float64(by) / float64(time.Millisecond)
		}
		return acts
	}
	gate := func(o bool) []vdjscript.Action {
		if p.Gate == nil || o == open {
			return nil
		}
		open = o
		v := p.Gate.Closed
		if o {
			v = p.Gate.Open
		}
		return []vdjscript.Action{p.Deck.SetVolume(v)}
	}

	// The first touch: stop the record, cue it, set the fader.
	if !now().Before(tl.TimeOf(beats[n])) {
		return fmt.Errorf("%w at beat %g", ErrExpired, beats[n])
	}
	first := append([]vdjscript.Action{p.Deck.Touch(true)}, p.Cue...)
	if p.Gate != nil {
		open = !score[0].open(0) // force the fader to its starting state
		first = append(first, gate(score[0].open(0))...)
	}
	touched = true
	if err := p.Doer.Do(ctx, first...); err != nil {
		return err
	}

	for {
		t := now()
		for prepared < n && !t.Add(lead).Before(at[prepared]) {
			if err := checkBoundary(prepared, tl.TimeOf(beats[prepared])); err != nil {
				return err
			}
			if err := prepare(prepared); err != nil {
				return err
			}
			prepared++
		}
		end := at[prepared].Add(-lag)
		if prepared == n && !checkedEnd && !t.Add(lead).Before(at[n]) {
			if err := checkBoundary(n, tl.TimeOf(beats[n])); err != nil {
				return err
			}
			checkedEnd = true
		}
		if prepared == n && !t.Before(end) {
			break
		}
		ji, jf := locate(t.Add(p.JogLead))
		acts := turn(pos[ji]+resolved[ji].position(jf), false)
		fx := t.Add(p.FaderLead)
		fi, ff := locate(fx)
		acts = append(acts, gate((prepared == n && !fx.Before(at[n])) || score[fi].open(ff))...)
		if len(acts) > 0 {
			if err := p.Doer.Do(ctx, acts...); err != nil {
				return err
			}
		}
		// Sleep a step, but wake on the next stroke end or fader edge (in
		// wall time, after each lead) so turns and cuts land on time.
		next := now().Add(step)
		wake := func(e time.Time) {
			if e.After(t) && e.Before(next) {
				next = e
			}
		}
		wake(at[ji+1].Add(-p.JogLead))
		wake(at[fi+1].Add(-p.FaderLead))
		wake(at[prepared].Add(-lead))
		wake(end)
		span := at[fi+1].Sub(at[fi])
		for _, c := range score[fi].Cuts {
			for _, f := range []float64{c.From, c.To} {
				wake(at[fi].Add(time.Duration(f * float64(span))).Add(-p.FaderLead))
			}
		}
		if err := sleep(ctx, next.Sub(now())); err != nil {
			return err
		}
	}

	last := append(turn(pos[n], true), gate(true)...)
	if !p.Hold {
		last = append(last, p.Deck.Touch(false))
	}
	if len(last) > 0 {
		if err := p.Doer.Do(ctx, last...); err != nil {
			return err
		}
	}
	if !p.Hold {
		touched = false
	}
	return nil
}

func (p *Player) checkFastPath(fast vdjscript.FastPath, score []Stroke) error {
	actions := append([]vdjscript.Action{p.Deck.Touch(true), p.Deck.Touch(false)}, p.Cue...)
	if p.Gate != nil {
		actions = append(actions, p.Deck.SetVolume(p.Gate.Open), p.Deck.SetVolume(p.Gate.Closed))
	}
	var forward, backward bool
	for _, s := range score {
		if s.Ease == Hold {
			continue
		}
		forward = forward || s.MS > 0 || s.Rate > 0
		backward = backward || s.MS < 0 || s.Rate < 0
	}
	if forward {
		actions = append(actions, p.Deck.Wheel(time.Millisecond))
	}
	if backward {
		actions = append(actions, p.Deck.Wheel(-time.Millisecond))
	}
	for _, a := range actions {
		if !fast.Carries([]vdjscript.Action{a}) {
			return fmt.Errorf("scratch: fast path cannot carry %q", a.Script())
		}
	}
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
