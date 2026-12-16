package scratch_test

import (
	"context"
	"encoding/json"
	"log"
	"os"

	vdjscript "github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/scratch"
)

// Scratch a hot cue on deck 3 in time with the record on deck 1: a bar
// of baby scratches then a bar of chirps, from deck 1's next bar.
func Example() {
	ctx := context.Background()
	// Add vdjscript.WithFastPath(port) for smooth scratching over MIDI.
	vdj, err := vdjscript.NewNetworkControl("http://127.0.0.1:8080", os.Getenv("VDJ_NETWORK_CONTROL_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}
	clock := vdj.Clock(1)
	if err := clock.Fit(ctx, 9); err != nil {
		log.Fatal(err)
	}
	baby, _ := scratch.Pattern("baby", 250, 1)
	chirp, _ := scratch.Pattern("chirp", 250, 1)
	score := append(scratch.Repeat(baby, 4), scratch.Repeat(chirp, 4)...)

	p := &scratch.Player{
		Doer: vdj,
		Deck: 3,
		Gate: &scratch.Gate{Open: 0.8, Closed: 0},
		Cue:  []vdjscript.Action{vdjscript.Deck(3).JumpToHotCue(1)},
	}
	start := float64(int(clock.Beat()/4)+1) * 4
	if err := p.Play(ctx, clock, start, score); err != nil {
		log.Fatal(err)
	}
}

// Scores are plain data, so another program can send its own.
func ExampleStroke() {
	var score []scratch.Stroke
	_ = json.Unmarshal([]byte(`[
		{"beats": 0.25, "ms": 200, "ease": "out"},
		{"beats": 0.75, "ms": -200, "ease": "inout", "cuts": [{"from": 0, "to": 1}]}
	]`), &score)
	if err := scratch.Validate(score); err != nil {
		log.Fatal(err)
	}
}
