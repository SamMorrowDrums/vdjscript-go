package vdjscript_test

import (
	"context"
	"fmt"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/vdjtest"
)

// Drop a record in on a hot cue with the vocal cut, verified.
func ExampleNetworkControl_Apply() {
	vdj := vdjtest.NewServer() // replace with your Network Control URL and token
	defer vdj.Close()
	c, _ := vdjscript.NewNetworkControl(vdj.URL, vdj.Token)
	ctx := context.Background()
	deck := vdjscript.Deck(2)

	err := c.Apply(ctx,
		deck.SetHotCue(1, 32*time.Second),
		deck.JumpToHotCue(1),
		deck.MuteStem(vdjscript.Vocal, true),
		deck.Play(),
	)
	fmt.Println(err)
	fmt.Println(vdj.Executed()[0])
	// Output:
	// <nil>
	// deck 2 set_cue 1 32000ms & deck 2 goto_cue 1 & deck 2 mute_stem 'Vocal' on & deck 2 play
}

// Invalid values are caught before anything is sent.
func ExampleAction_Err() {
	a := vdjscript.Deck(1).SetVolume(1.5)
	fmt.Println(a.Err())
	// Output: vdjscript: volume 1.5 outside 0..1
}

func ExampleNetworkControl_State() {
	vdj := vdjtest.NewServer()
	defer vdj.Close()
	vdj.Set("deck 1 loaded", "yes")
	vdj.Set("deck 1 get_bpm", "124")
	c, _ := vdjscript.NewNetworkControl(vdj.URL, vdj.Token)

	s, _ := c.State(context.Background(), 1)
	fmt.Println(s.Loaded, s.BPM, s.Stems[vdjscript.Bass].Value)
	// Output: true 124 0.5
}
