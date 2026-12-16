package scratch_test

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go/midi"
	"github.com/SamMorrowDrums/vdjscript-go/scratch"
)

type wire struct{ msgs []byte }

func (w *wire) Write(m []byte) error { w.msgs = append(w.msgs, m...); return nil }
func (w *wire) Close() error         { return nil }

// A score played through a midi.Port arrives as a touch, a jog stream
// that adds up to the score's travel, and a release.
func TestPlayOverMIDI(t *testing.T) {
	w := &wire{}
	port, err := midi.New(w)
	if err != nil {
		t.Fatal(err)
	}
	score := []scratch.Stroke{{Beats: 0.25, MS: 300, Ease: scratch.InOut}, {Beats: 0.25, MS: -120, Ease: scratch.InOut}}
	p := &scratch.Player{Doer: port, Deck: 3, Gate: &scratch.Gate{Open: 0, Closed: 0}}
	tl := scratch.Tempo{Start: time.Now().Add(20 * time.Millisecond), BPM: 240}
	if err := p.Play(context.Background(), tl, 0, score); err != nil {
		t.Fatal(err)
	}
	ticks, notes := 0, 0
	for i := 0; i+2 < len(w.msgs); i += 3 {
		st, n, v := w.msgs[i], w.msgs[i+1], w.msgs[i+2]
		switch {
		case st&0xF0 == 0xB0 && n == 0x40:
			if st&0x0F != 2 {
				t.Fatalf("jog on channel %d, want deck 3's", st&0x0F)
			}
			ticks += int(v) - 0x40
		case st&0xF0 == 0x90:
			notes++
		}
	}
	tick := 1800.0 / midi.JogFull
	if want := 180 / tick; math.Abs(float64(ticks)-want) > 1 {
		t.Errorf("jog sent %d ticks, want %.1f", ticks, want)
	}
	if notes != 2 {
		t.Errorf("%d button presses, want touch on and off", notes)
	}
}
