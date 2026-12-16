package vdjscript_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/SamMorrowDrums/vdjscript-go"
)

func TestCleanSlateWritesOnlyWhatDiffers(t *testing.T) {
	s, c := fake(t)
	ctx := context.Background()
	s.Set("deck 3 mute_stem 'Vocal'", "yes")
	s.Set("deck 3 eq_low", "0")
	s.Set("deck 3 effect_active 2", "yes")
	s.Set("deck 3 get_key_modifier", "-1")
	s.Set("deck 3 reverse", "yes")
	changed, err := c.CleanSlate(ctx, 3, vdjscript.SlateOptions{Volume: 0, KeyLock: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 6 { // the five above and the fader
		t.Errorf("changed %v", changed)
	}
	ex := s.Executed()
	if len(ex) != 1 {
		t.Fatalf("executed %q, want one request", ex)
	}
	for _, w := range []string{"deck 3 mute_stem 'Vocal' off", "deck 3 eq_low 50%", "deck 3 effect_active 2 off", "deck 3 key 0", "deck 3 reverse off", "deck 3 volume 0%"} {
		if !strings.Contains(ex[0], w) {
			t.Errorf("%q missing %q", ex[0], w)
		}
	}
	if strings.Contains(ex[0], "mute_stem 'Kick'") {
		t.Errorf("wrote a control that was already neutral: %q", ex[0])
	}
	again, err := c.CleanSlate(ctx, 3, vdjscript.SlateOptions{Volume: 0, KeyLock: true})
	if err != nil || len(again) != 0 || len(s.Executed()) != 1 {
		t.Errorf("second clean slate changed %v, %v", again, err)
	}
}

func TestSnapshotRestore(t *testing.T) {
	s, c := fake(t)
	ctx := context.Background()
	s.Set("deck 3 stem 'Bass'", "0.2")
	s.Set("deck 3 key_lock", "no")
	snap, err := c.Snapshot(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.CleanSlate(ctx, 3, vdjscript.SlateOptions{Volume: 1, KeyLock: true}); err != nil {
		t.Fatal(err)
	}
	changed, err := c.Restore(ctx, snap, vdjscript.RestoreOptions{})
	if err != nil || len(changed) != 2 {
		t.Fatalf("restore changed %v, %v", changed, err)
	}
	if s.Get("deck 3 stem 'Bass'") != "0.2" || s.Get("deck 3 key_lock") != "no" {
		t.Error("not restored")
	}
}

func TestCleanSlateRefusesPlayingDeckAndDryRuns(t *testing.T) {
	s, c := fake(t)
	ctx := context.Background()
	s.Set("deck 1 play", "yes")
	s.Set("deck 1 filter", "0.1")
	if _, err := c.CleanSlate(ctx, 1, vdjscript.SlateOptions{Volume: 1}); !errors.Is(err, vdjscript.ErrPlaying) {
		t.Fatalf("playing deck: %v", err)
	}
	d, err := c.CleanSlate(ctx, 1, vdjscript.SlateOptions{Volume: 1, KeyLock: true, RestoreOptions: vdjscript.RestoreOptions{DryRun: true}})
	if err != nil || len(d) != 1 || d[0].Control != "filter" || len(s.Executed()) != 0 {
		t.Errorf("dry run = %v, %v, executed %q", d, err, s.Executed())
	}
}
