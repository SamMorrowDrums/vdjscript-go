package vdjscript_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
)

func TestLineUpLeavesARecordReady(t *testing.T) {
	s, c := fake(t)
	ctx := context.Background()
	s.Set("deck 3 mute_stem 'Vocal'", "yes") // left over from the last record
	s.Set("deck 3 volume", "1")
	r, err := c.LineUp(ctx, vdjscript.LineUp{Deck: 3, Track: "netsearch://td42", KeyLock: true, Park: -2, Tempo: 101.5, KeyShift: -1, Stems: vdjscript.StemsUsable})
	if err != nil {
		t.Fatal(err)
	}
	st := r.State
	if !st.Loaded || st.Playing || st.Volume != 0 || st.Tempo != 101.5 || st.KeyShift != -1 || !st.KeyLock || st.Beat != -2 || st.Stems[vdjscript.Vocal].Muted {
		t.Errorf("state %+v", st)
	}
	if len(r.Cleared) != 2 || !r.Stems.Ready {
		t.Errorf("cleared %v, stems %+v", r.Cleared, r.Stems)
	}
}

func TestLineUpRefusesPlayingDeckAndTimesOutOnStems(t *testing.T) {
	s, c := fake(t)
	ctx := context.Background()
	s.Set("deck 1 play", "yes")
	if _, err := c.LineUp(ctx, vdjscript.LineUp{Deck: 1, Track: "/a.mp3"}); !errors.Is(err, vdjscript.ErrPlaying) {
		t.Fatalf("playing: %v", err)
	}
	r, err := c.LineUp(ctx, vdjscript.LineUp{Deck: 3, Track: "/a.mp3", Stems: vdjscript.StemsHQ, Timeout: 600 * time.Millisecond})
	if !errors.Is(err, vdjscript.ErrNotReady) || !r.State.Loaded || r.Stems.Prepared {
		t.Fatalf("HQ wait: %v, %+v", err, r)
	}
}

func TestStemsMode(t *testing.T) {
	_, c := fake(t)
	ctx := context.Background()
	for _, m := range vdjscript.StemsModes {
		if err := c.SetStemsMode(ctx, m); err != nil {
			t.Fatal(m, err)
		}
		if got, err := c.StemsMode(ctx); err != nil || got != m {
			t.Errorf("read %q, %v; want %q", got, err, m)
		}
	}
	if err := c.SetStemsMode(ctx, "Sometimes"); err == nil {
		t.Error("unknown mode accepted")
	}
}
