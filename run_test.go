package vdjscript_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/vdjtest"
)

func TestRunBuildsTypedArguments(t *testing.T) {
	const d = vdjscript.Deck(3)
	cases := map[string]vdjscript.Action{
		"sampler_play 2":               vdjscript.Run(vdjscript.VerbSamplerPlay, vdjscript.Int(2)),
		"deck 3 beatjump -8":           d.Run(vdjscript.VerbBeatjump, vdjscript.Signed(-8)),
		"deck 3 goto +0.25":            d.Run(vdjscript.VerbGoto, vdjscript.Signed(0.25)),
		"deck 3 loop 4bt":              d.Run(vdjscript.VerbLoop, vdjscript.Beats(4)),
		"deck 3 stem 'Vocal' 12.5%":    d.Run(vdjscript.VerbStem, vdjscript.Str("Vocal"), vdjscript.Percent(12.5)),
		"deck 3 key_lock off":          d.Run(vdjscript.VerbKeyLock, vdjscript.Switch(false)),
		"wait 250ms":                   vdjscript.Run(vdjscript.VerbWait, vdjscript.Millis(250*time.Millisecond)),
		"deck 3 effect_slider 1 1 0.5": d.Run(vdjscript.VerbEffectSlider, vdjscript.Int(1), vdjscript.Int(1), vdjscript.Num(0.5)),
	}
	for want, a := range cases {
		if a.Err() != nil || a.Script() != want {
			t.Errorf("got %q, %v; want %q", a.Script(), a.Err(), want)
		}
	}
	for _, a := range []vdjscript.Action{
		vdjscript.Run("no_such_verb"),
		d.Run(vdjscript.VerbStem, vdjscript.Str("Vo'cal")),
		d.Run(vdjscript.VerbVolume, vdjscript.Percent(500)),
		vdjscript.Deck(0).Run(vdjscript.VerbPlay),
	} {
		if a.Err() == nil {
			t.Errorf("%q: want an error", a.Script())
		}
	}
}

func TestReadEvaluatesExpressionsInOneRequest(t *testing.T) {
	s, c := fake(t)
	s.Set("deck 3 get_bpm", "128")
	s.Set("crossfader", "0.5")
	before := s.Queries()
	got, err := c.Read(context.Background(), vdjscript.Deck(3).Get(vdjscript.VerbGetBpm), vdjscript.Get(vdjscript.VerbCrossfader))
	if err != nil || !reflect.DeepEqual(got, []string{"128", "0.5"}) {
		t.Fatalf("Read = %q, %v", got, err)
	}
	if n := s.Queries() - before; n != 1 {
		t.Errorf("Read took %d requests, want 1", n)
	}
}

func TestImpacts(t *testing.T) {
	got, err := vdjscript.Impacts("deck 3 play & wait 1bt & deck 3 volume 50% & crossfader 50% & deck 3 loop ? loop_exit : nothing")
	want := []vdjscript.Impact{vdjscript.DeckImpact, vdjscript.ScriptImpact, vdjscript.DeckImpact, vdjscript.AudienceImpact,
		vdjscript.DeckImpact, vdjscript.DeckImpact, vdjscript.ScriptImpact}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Impacts = %v, %v; want %v", got, err, want)
	}
	got, err = vdjscript.Impacts(`deck 3 load "netsearch://td1" & set '$a & b' 1 & deck 3 stem 'Vocal' 50%`)
	if err != nil || !reflect.DeepEqual(got, []vdjscript.Impact{vdjscript.DeckImpact, vdjscript.ScriptImpact, vdjscript.DeckImpact}) {
		t.Errorf("quoted args: %v, %v", got, err)
	}
	if _, err := vdjscript.Impacts("deck 3 frobnicate"); !errors.Is(err, vdjscript.ErrImpact) {
		t.Errorf("unknown verb: %v", err)
	}
}

func TestWithImpactsRefusesBeforeSending(t *testing.T) {
	s := vdjtest.NewServer()
	defer s.Close()
	c, err := vdjscript.NewNetworkControl(s.URL, s.Token,
		vdjscript.WithImpacts(vdjscript.ReadImpact, vdjscript.ScriptImpact, vdjscript.DeckImpact))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := c.Do(ctx, vdjscript.Deck(3).Play(), vdjscript.SetCrossfader(0)); !errors.Is(err, vdjscript.ErrImpact) {
		t.Fatalf("crossfader allowed: %v", err)
	}
	if err := c.Apply(ctx, vdjscript.Script("deck 3 play & master_volume 0%")); !errors.Is(err, vdjscript.ErrImpact) {
		t.Fatalf("hand-written master_volume allowed: %v", err)
	}
	if n := len(s.Executed()); n != 0 {
		t.Fatalf("%d scripts reached VirtualDJ", n)
	}
	if err := c.Do(ctx, vdjscript.Deck(3).Play()); err != nil {
		t.Fatal(err)
	}
}
