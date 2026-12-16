package vdjscript_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/dj"
)

func TestRampIsOneRequestAndLandsOnTime(t *testing.T) {
	s, c := fake(t)
	s.Set("deck 3 get_bpm", "240") // 250 ms a beat
	a := vdjscript.Deck(3).Ramp(vdjscript.Filter, 0.5, 0.1, 2, vdjscript.RampOptions{Steps: 4})
	if !strings.Contains(a.Script(), "deck 3 wait 0.5bt & (var_equal '$vdjs_ramp_3_filter' ") {
		t.Fatalf("script %q", a.Script())
	}
	start := time.Now()
	if err := c.Apply(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if el := time.Since(start); el < 450*time.Millisecond {
		t.Errorf("verified after %v, before the ramp could finish", el)
	}
	if len(s.Executed()) != 1 || s.Get("deck 3 filter") != "0.1" {
		t.Errorf("executed %q, filter %s", s.Executed(), s.Get("deck 3 filter"))
	}
}

func TestNewerRampCancelsOlder(t *testing.T) {
	s, c := fake(t)
	s.Set("deck 3 get_bpm", "600")
	ctx := context.Background()
	d := vdjscript.Deck(3)
	if err := c.Do(ctx, d.Ramp(vdjscript.StemSlider(vdjscript.Bass), 0, 1, 8, vdjscript.RampOptions{})); err != nil {
		t.Fatal(err)
	}
	if err := c.Apply(ctx, d.Ramp(vdjscript.StemSlider(vdjscript.Bass), 0.5, 0.2, 1, vdjscript.RampOptions{})); err != nil {
		t.Fatal(err)
	}
	time.Sleep(900 * time.Millisecond) // the first ramp would have reached 1 by now
	if got := s.Get("deck 3 stem 'Bass'"); got != "0.2" {
		t.Errorf("bass = %s; the older ramp kept running", got)
	}
}

func TestRampShapesAndErrors(t *testing.T) {
	a := vdjscript.Deck(1).Crossfade(0, 1, 2, vdjscript.RampOptions{Steps: 2, Shape: dj.In(dj.EqualPower)})
	if !strings.Contains(a.Script(), " crossfader 70.71%") || strings.Contains(a.Script(), "deck 1 crossfader") {
		t.Errorf("crossfade %q", a.Script())
	}
	for _, bad := range []vdjscript.Action{
		vdjscript.Deck(3).Ramp(vdjscript.Volume, 0, 2, 4, vdjscript.RampOptions{}),
		vdjscript.Deck(3).Ramp(vdjscript.Volume, 0, 1, 0, vdjscript.RampOptions{}),
		vdjscript.Deck(3).Ramp(vdjscript.Slider{}, 0, 1, 4, vdjscript.RampOptions{}),
	} {
		if bad.Err() == nil {
			t.Errorf("%q: want error", bad.Script())
		}
	}
}
