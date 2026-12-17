package scratch

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	vdjscript "github.com/SamMorrowDrums/vdjscript-go"
)

type timelineFunc func(float64) time.Time

func (f timelineFunc) TimeOf(beat float64) time.Time { return f(beat) }

func TestRateAndPeakSpeed(t *testing.T) {
	stroke := Stroke{Beats: 1, Rate: -RateFromSemitones(12), Ease: In}
	if got := stroke.Speed(0.75, 120); got != -3 {
		t.Fatalf("instantaneous speed = %g, want -3x", got)
	}
	if got := (Stroke{Beats: 1, MS: 500}).Speed(0.5, 120); got != 1 {
		t.Fatalf("distance stroke speed = %g, want 1x", got)
	}
	for _, s := range []Stroke{
		{Beats: 1, MS: 100, Rate: 1},
		{Beats: 1, Rate: math.NaN()},
		{Beats: 1, Rate: -5, Ease: Out},
	} {
		if err := Validate([]Stroke{s}); err == nil {
			t.Errorf("accepted %+v", s)
		}
	}
	score := []Stroke{{Beats: 0.25, MS: 600, Ease: InOut}}
	if err := ValidateAtTempo(score, 120); err != nil {
		t.Fatal(err)
	}
	f := &fake{now: t0}
	if err := f.player(nil).Play(context.Background(), Tempo{Start: t0, BPM: 160}, 0, score); err == nil || len(f.calls) != 0 {
		t.Fatalf("over-speed score: err %v, %d calls", err, len(f.calls))
	}
}

func TestPlayResolvesRateAndTimingAtBoundary(t *testing.T) {
	f := &fake{now: t0}
	p := f.player(&Gate{Open: 1})
	p.JogLead, p.FaderLead = 50*time.Millisecond, -50*time.Millisecond
	start := t0.Add(100 * time.Millisecond)
	boundary := start.Add(500 * time.Millisecond)
	tl := timelineFunc(func(beat float64) time.Time {
		if !f.now.Before(boundary.Add(-p.JogLead)) {
			return (Tempo{Start: boundary.Add(-250 * time.Millisecond), BPM: 240}).TimeOf(beat)
		}
		return (Tempo{Start: start, BPM: 120}).TimeOf(beat)
	})
	score := []Stroke{{Beats: 1, Rate: 1}, {Beats: 1, Rate: -1, Cuts: []Cut{{0, 0.5}}}}
	if err := p.Play(context.Background(), tl, 0, score); err != nil {
		t.Fatal(err)
	}
	states := f.replay()
	var closedAt, reopenedAt time.Time
	for _, s := range states {
		if closedAt.IsZero() && s.volume == 0 {
			closedAt = s.at
		} else if !closedAt.IsZero() && s.volume == 1 {
			reopenedAt = s.at
			break
		}
	}
	if want := boundary.Add(-p.FaderLead); !closedAt.Equal(want) || !reopenedAt.Equal(want.Add(125*time.Millisecond)) {
		t.Fatalf("retimed cut closed at %v and reopened at %v, want %v to %v", closedAt, reopenedAt, want, want.Add(125*time.Millisecond))
	}
	last := states[len(states)-1]
	if math.Abs(last.pos-250) > 1e-5 || last.touched || last.volume != 1 ||
		!last.at.Equal(boundary.Add(250*time.Millisecond-p.FaderLead)) {
		t.Fatalf("end = %+v after %v, want +250ms and release at 800ms", last, last.at.Sub(start))
	}
}

func TestPlayAbortsOnTimelineJump(t *testing.T) {
	for _, offset := range []time.Duration{-200 * time.Millisecond, 200 * time.Millisecond} {
		f := &fake{now: t0}
		tl := timelineFunc(func(beat float64) time.Time {
			start := t0
			if !f.now.Before(t0.Add(500 * time.Millisecond)) {
				start = start.Add(offset)
			}
			return (Tempo{Start: start, BPM: 120}).TimeOf(beat)
		})
		p := f.player(&Gate{Open: 0.8})
		p.Hold = true
		score := []Stroke{{Beats: 1, Rate: 1, Cuts: []Cut{{0, 1}}}, {Beats: 1, Rate: -1}}
		err := p.Play(context.Background(), tl, 0, score)
		if !errors.Is(err, vdjscript.ErrJumped) {
			t.Fatalf("offset %v: got %v, want ErrJumped", offset, err)
		}
		states := f.replay()
		last := states[len(states)-1]
		if last.touched || last.volume != 0.8 || last.pos < 490 {
			t.Fatalf("offset %v: bad abort state %+v", offset, last)
		}
	}
}

func TestPlaySkipsExpiredScore(t *testing.T) {
	tl := Tempo{Start: t0, BPM: 120}
	score := []Stroke{{Beats: 0.5, Rate: 1}, {Beats: 0.5, Rate: -0.5}}
	for _, delay := range []time.Duration{250 * time.Millisecond, 500 * time.Millisecond, 2 * time.Second} {
		f := &fake{now: t0.Add(delay)}
		p := f.player(&Gate{Open: 0.8})
		p.Cue = []vdjscript.Action{vdjscript.Deck(3).JumpToHotCue(1)}
		err := p.Play(context.Background(), tl, 0, score)
		if delay < 500*time.Millisecond {
			if err != nil || len(f.calls) == 0 {
				t.Fatalf("partially elapsed score: error %v and %d calls", err, len(f.calls))
			}
		} else if !errors.Is(err, ErrExpired) || len(f.calls) != 0 {
			t.Fatalf("expired score at %v: error %v and %d calls, want ErrExpired and no calls", delay, err, len(f.calls))
		}
	}
}

func TestMeasureLead(t *testing.T) {
	expected := func(at time.Duration) float64 {
		return 300 * math.Sin(at.Seconds()*2*math.Pi)
	}
	for _, delay := range []time.Duration{-17 * time.Millisecond, 20 * time.Millisecond, 200 * time.Millisecond} {
		var samples []LeadSample
		for i := 0; i < 100; i++ {
			at := time.Duration(i) * 10 * time.Millisecond
			samples = append(samples, LeadSample{At: at, MS: expected(at-delay) + 3})
		}
		got, rms, err := MeasureLead(samples, expected)
		if err != nil || got != delay || math.Abs(rms-3) > 1e-10 {
			t.Errorf("delay %v: got %v, RMS %g, err %v", delay, got, rms, err)
		}
	}
	if _, _, err := MeasureLead([]LeadSample{{MS: math.NaN()}}, expected); err == nil {
		t.Error("accepted a non-finite sample")
	}
}
