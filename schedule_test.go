package vdjscript_test

import (
	"context"
	"testing"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
)

func TestAfterRunsInsideVirtualDJAndApplyWaitsForIt(t *testing.T) {
	s, c := fake(t)
	d := vdjscript.Deck(2)
	start := time.Now()
	if err := c.Apply(context.Background(), vdjscript.After(120*time.Millisecond, d.Play(), d.SetVolume(0.5))); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took < 120*time.Millisecond {
		t.Fatalf("Apply returned after %v, before the scheduled actions ran", took)
	}
	if got := s.Executed(); len(got) != 1 || got[0] != "wait 120ms & deck 2 play & deck 2 volume 50%" {
		t.Fatalf("executed %q", got)
	}
}

func TestAfterBeatsFollowsTheDecksTempo(t *testing.T) {
	s, c := fake(t)
	s.Set("deck 1 get_bpm", "240") // 4 beats = 1s
	ctx := context.Background()
	if err := c.Do(ctx, vdjscript.Deck(1).AfterBeats(0.4, vdjscript.SetVar("$fired", 1))); err != nil {
		t.Fatal(err)
	}
	if v, _ := c.Var(ctx, "$fired"); v != 0 {
		t.Fatal("fired immediately")
	}
	time.Sleep(200 * time.Millisecond) // 0.4 beats at 240 BPM = 100ms
	if v, _ := c.Var(ctx, "$fired"); v != 1 {
		t.Fatal("did not fire after its beats")
	}
}

func TestRepeatRunsTheGivenNumberOfTimesAndStops(t *testing.T) {
	_, c := fake(t)
	ctx := context.Background()
	if err := c.Do(ctx, vdjscript.Repeat("count", 20*time.Millisecond, 3, vdjscript.Script("set '$n' +1"))); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if v, _ := c.Var(ctx, "$n"); v != 3 {
		t.Fatalf("$n = %v, want 3", v)
	}
	if err := c.Do(ctx, vdjscript.Repeat("forever", 20*time.Millisecond, 0, vdjscript.Script("set '$m' +1"))); err != nil {
		t.Fatal(err)
	}
	time.Sleep(70 * time.Millisecond)
	_ = c.Do(ctx, vdjscript.StopRepeat("forever"))
	stopped, _ := c.Var(ctx, "$m")
	time.Sleep(70 * time.Millisecond)
	if v, _ := c.Var(ctx, "$m"); v != stopped || v < 2 {
		t.Fatalf("$m = %v after stop at %v", v, stopped)
	}
}

func TestGotoTimeAndVariablesVerify(t *testing.T) {
	_, c := fake(t)
	ctx := context.Background()
	if err := c.Apply(ctx, vdjscript.Deck(3).GotoTime(29*time.Millisecond), vdjscript.SetVar("$cue", 64)); err != nil {
		t.Fatal(err)
	}
	if v, err := c.Var(ctx, "$cue"); err != nil || v != 64 {
		t.Fatalf("$cue = %v, %v", v, err)
	}
	if vdjscript.SetVar("bad name", 1).Err() == nil || vdjscript.Repeat("r", time.Millisecond, 1).Err() == nil {
		t.Fatal("invalid schedule accepted")
	}
}
