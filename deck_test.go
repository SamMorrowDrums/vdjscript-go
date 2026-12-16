package vdjscript_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/vdjtest"
)

func fake(t *testing.T) (*vdjtest.Server, *vdjscript.NetworkControl) {
	t.Helper()
	s := vdjtest.NewServer()
	t.Cleanup(s.Close)
	c, err := vdjscript.NewNetworkControl(s.URL, s.Token, vdjscript.WithVerifyTimeout(30*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	return s, c
}

func TestApplyVerifiesEveryVerifiedAction(t *testing.T) {
	ctx := context.Background()
	const d = vdjscript.Deck(3)
	cases := []vdjscript.Action{
		d.Load("netsearch://td123"), d.Play(), d.Pause(), d.SetVolume(0.37), d.SetGain(0.6),
		d.SetEQ(vdjscript.Low, 0), d.SetFilter(0.25), d.SetStem(vdjscript.Vocal, 0.1),
		d.MuteStem(vdjscript.Kick, true), d.ResetStems(), d.SetTempo(101.5), d.SetKey(-2),
		d.SetKeyLock(false), d.MakeMaster(), d.Goto(64), d.Goto(-16.5), d.BeatJump(8), d.BeatJump(-4),
		d.SetLoop(8), d.HalveLoop(), d.DoubleLoop(), d.ExitLoop(), d.Reloop(),
		d.SetHotCue(5, 61234*time.Millisecond), d.NameHotCue(5, "Drop"), d.JumpToHotCue(5), d.DeleteHotCue(5),
		d.SelectEffect(1, vdjscript.Echo), d.SetEffect(1, true), d.SetEffectSlider(1, 1, 0.8), d.EffectsOff(),
		vdjscript.SetCrossfader(0.2), vdjscript.SetMasterVolume(0.9),
		vdjscript.Deck(4).Load("/music/b.mp3"), d.CloneFrom(4), vdjscript.SwapDecks(3, 1), vdjscript.SwapDecks(3, 1),
		d.Unload(), d.GotoTime(30 * time.Second), vdjscript.SetVar("$x", 2),
	}
	_, c := fake(t)
	for _, a := range cases {
		if !a.Verified() {
			t.Errorf("%q has no read-back", a.Script())
		}
		if err := c.Apply(ctx, a); err != nil {
			t.Errorf("Apply(%q): %v", a.Script(), err)
		}
	}
}

func TestGotoReachesAbsoluteNegativeBeatsFromAnywhere(t *testing.T) {
	s, c := fake(t)
	ctx := context.Background()
	for _, from := range []string{"0", "120.5", "-30"} {
		s.Set("deck 3 get_beatpos", from)
		if err := c.Apply(ctx, vdjscript.Deck(3).Goto(-8)); err != nil {
			t.Fatalf("from %s: %v", from, err)
		}
		if got := s.Get("deck 3 get_beatpos"); got != "-8" {
			t.Fatalf("from %s parked at %s, want -8", from, got)
		}
	}
}

func TestApplyReportsAnActionThatDidNotTakeEffect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/execute" {
			fmt.Fprint(w, "true") // accepted, but nothing changes
			return
		}
		fmt.Fprint(w, "0")
	}))
	defer srv.Close()
	c, _ := vdjscript.NewNetworkControl(srv.URL, "", vdjscript.WithVerifyTimeout(20*time.Millisecond))
	err := c.Apply(context.Background(), vdjscript.Deck(2).SetVolume(0.8))
	var ve *vdjscript.VerifyError
	if !errors.As(err, &ve) || ve.Script != "deck 2 volume 80%" || ve.Got[0] != "0" {
		t.Fatalf("Apply = %v, want VerifyError for the volume move", err)
	}
}

func TestInvalidActionsAreNotSent(t *testing.T) {
	s, c := fake(t)
	for _, a := range []vdjscript.Action{
		vdjscript.Deck(0).Play(), vdjscript.Deck(1).SetVolume(1.2), vdjscript.Deck(1).SetStem("Drums", 0.5),
		vdjscript.Deck(1).BeatJump(0), vdjscript.Deck(1).NameHotCue(1, "it's"), vdjscript.Deck(1).Load(`a"b`),
	} {
		if a.Err() == nil || a.Script() != "" {
			t.Errorf("expected an invalid action, got %q", a.Script())
		}
		if err := c.Do(context.Background(), vdjscript.Deck(1).Play(), a); err == nil {
			t.Errorf("Do accepted an invalid action")
		}
	}
	if n := len(s.Executed()); n != 0 {
		t.Fatalf("%d scripts reached VirtualDJ", n)
	}
}

func TestDoSendsActionsAsOneScript(t *testing.T) {
	s, c := fake(t)
	d := vdjscript.Deck(1)
	if err := c.Do(context.Background(), d.JumpToHotCue(1), d.Play()); err == nil {
		t.Fatal("goto_cue on an empty slot should fail like VirtualDJ")
	}
	if err := c.Do(context.Background(), d.SetHotCue(1, time.Second), d.JumpToHotCue(1), d.Play()); err != nil {
		t.Fatal(err)
	}
	got := s.Executed()
	if len(got) != 2 || got[1] != "deck 1 set_cue 1 1000ms & deck 1 goto_cue 1 & deck 1 play" {
		t.Fatalf("executed %q", got)
	}
}

func TestStateReadsTheWholeDeckInOneQuery(t *testing.T) {
	s, c := fake(t)
	s.Set("deck 2 loaded", "yes")
	s.Set("deck 2 get_title", "Born Slippy")
	s.Set("deck 2 get_beatpos", "-3.5")
	s.Set("deck 2 mute_stem 'Bass'", "yes")
	st, err := c.State(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if s.Queries() != 1 || st.Title != "Born Slippy" || st.Beat != -3.5 || !st.Stems[vdjscript.Bass].Muted || st.Stems[vdjscript.Vocal].Value != 0.5 {
		t.Fatalf("%d queries, state %+v", s.Queries(), st)
	}
}

func TestHotCueTellsEmptySlotsFromErrors(t *testing.T) {
	_, c := fake(t)
	ctx := context.Background()
	if _, ok, err := c.HotCue(ctx, 1, 3); ok || err != nil {
		t.Fatalf("empty slot: ok=%v err=%v", ok, err)
	}
	if err := c.Apply(ctx, vdjscript.Deck(1).SetHotCue(3, 1500*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if at, ok, err := c.HotCue(ctx, 1, 3); !ok || err != nil || at != 1500*time.Millisecond {
		t.Fatalf("cue 3 = %v %v %v", at, ok, err)
	}
	cues, err := c.HotCues(ctx, 1, 4)
	if err != nil || fmt.Sprint(cues) != "[false false true false]" {
		t.Fatalf("HotCues = %v %v", cues, err)
	}
}
