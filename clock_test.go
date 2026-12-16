package vdjscript_test

import (
	"context"
	"errors"
	"testing"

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
