package scratch

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	vdjscript "github.com/SamMorrowDrums/vdjscript-go"
)

type limitedFastPath struct {
	*fake
	unsupported string
}

func (p limitedFastPath) Carries(actions []vdjscript.Action) bool {
	for _, a := range actions {
		if a.Script() == p.unsupported {
			return false
		}
	}
	return true
}

func (p limitedFastPath) Send([]vdjscript.Action) error {
	return errors.New("unexpected direct fast-path send")
}

func TestPlayRejectsUnsupportedFastPathActionsBeforeSending(t *testing.T) {
	deck := vdjscript.Deck(3)
	cue := deck.JumpToHotCue(1)
	score := []Stroke{{Beats: 1, Rate: -1, Cuts: []Cut{{0, 0.5}}}}
	for _, action := range []vdjscript.Action{
		cue, deck.Touch(true), deck.Touch(false), deck.Wheel(-time.Millisecond), deck.SetVolume(0),
	} {
		t.Run(action.Script(), func(t *testing.T) {
			f := &fake{now: t0}
			p := f.player(&Gate{Open: 0.8})
			p.Cue = []vdjscript.Action{cue}
			p.Doer = limitedFastPath{fake: f, unsupported: action.Script()}
			err := p.Play(context.Background(), Tempo{Start: t0, BPM: 120}, 0, score)
			if err == nil || !strings.Contains(err.Error(), action.Script()) || len(f.calls) != 0 {
				t.Fatalf("got error %v and %d sends, want named rejection without sends", err, len(f.calls))
			}
		})
	}
}
