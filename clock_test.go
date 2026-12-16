package vdjscript_test

import (
	"context"
	"errors"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
)

func TestClockRefusesAStoppedDeck(t *testing.T) {
	s, c := fake(t)
	s.Set("deck 3 get_bpm", "128")
	k := c.Clock(3)
	if err := k.Fit(context.Background(), 5); !errors.Is(err, vdjscript.ErrNotPlaying) {
		t.Fatalf("Fit on a paused deck: %v", err)
	}
	if _, err := k.At(context.Background(), 8, vdjscript.Deck(3).Play()); !errors.Is(err, vdjscript.ErrNotPlaying) {
		t.Fatalf("At: %v", err)
	}
	if len(s.Executed()) != 0 {
		t.Error("sent on an unfitted clock")
	}
}

func TestClockLandsOnTheBeat(t *testing.T) {
	s, c := fake(t)
	ctx := context.Background()
	s.Set("deck 3 get_bpm", "120")
	if err := c.Do(ctx, vdjscript.Deck(3).Play()); err != nil {
		t.Fatal(err)
	}
	k := c.Clock(3)
	if err := k.Fit(ctx, 9); err != nil {
		t.Fatal(err)
	}
	target := k.Beat() + 2
	if _, err := k.At(ctx, target, vdjscript.SetVar("$landed", 1)); err != nil {
		t.Fatal(err)
	}
	got, _ := c.Read(ctx, vdjscript.Deck(3).Get(vdjscript.VerbGetBeatpos))
	b, _ := strconv.ParseFloat(got[0], 64)
	if d := b - target; d < -0.05 || d > 0.1 {
		t.Errorf("sent at beat %.3f, want %.3f", b, target)
	}
}

func TestLockKicksConverges(t *testing.T) {
	s, c := fake(t)
	ctx := context.Background()
	for _, d := range []string{"deck 1 ", "deck 2 "} {
		s.Set(d+"get_bpm", "240")
		s.Set(d+"get_beatpos", "64")
	}
	s.SetKick(1, 0.1)
	s.SetKick(2, 0.35) // deck 2's kick a quarter beat late
	if err := c.Do(ctx, vdjscript.Deck(1).Play(), vdjscript.Deck(2).Play()); err != nil {
		t.Fatal(err)
	}
	r, err := c.LockKicks(ctx, 1, 2, 8, 15*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.Before.Beats-0.25) > 0.06 || !r.Converged || r.Nudges == 0 {
		t.Errorf("lock %+v", r)
	}
}
