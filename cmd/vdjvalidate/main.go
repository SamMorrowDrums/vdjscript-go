// Command vdjvalidate checks every verifiable vdjscript deck action
// against a running VirtualDJ and prints a Markdown evidence table.
//
// It only touches the one deck you name, refuses to start if that deck is
// audible (volume above 0) or the tempo master, never changes global
// controls such as the crossfader, master volume or tempo master (so
// MakeMaster is not exercised), and restores each
// value it changes. Run it on a spare deck.
//
//	VDJ_NETWORK_CONTROL_TOKEN=... vdjvalidate -deck 3 [-load netsearch://td12345]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
)

type row struct {
	control, script, result string
	latency                 time.Duration
}

func main() {
	url := flag.String("url", "http://127.0.0.1:8080", "Network Control base URL")
	tokenEnv := flag.String("token-env", "VDJ_NETWORK_CONTROL_TOKEN", "environment variable holding the bearer token")
	deck := flag.Int("deck", 0, "spare deck to validate on (required)")
	load := flag.String("load", "", "optional track to load first (path or netsearch://td<id>)")
	flag.Parse()
	if err := run(*url, os.Getenv(*tokenEnv), vdjscript.Deck(*deck), *load); err != nil {
		fmt.Fprintln(os.Stderr, "vdjvalidate:", err)
		os.Exit(1)
	}
}

func run(url, token string, d vdjscript.Deck, load string) error {
	if d < 1 || d > 99 {
		return errors.New("-deck is required")
	}
	c, err := vdjscript.NewNetworkControl(url, token)
	if err != nil {
		return err
	}
	ctx := context.Background()
	before, err := c.State(ctx, d)
	if err != nil {
		return err
	}
	if before.Volume > 0 || before.Master {
		return fmt.Errorf("deck %d is audible or master (volume %.2f, master %v); use a silent spare deck", d, before.Volume, before.Master)
	}
	var rows []row
	try := func(control string, a vdjscript.Action, restore ...vdjscript.Action) {
		start := time.Now()
		err := c.Apply(ctx, a)
		r := row{control: control, script: a.Script(), latency: time.Since(start), result: "verified"}
		if err != nil {
			r.result = "FAILED: " + err.Error()
		}
		rows = append(rows, r)
		if len(restore) > 0 {
			err := c.Apply(ctx, restore...)
			if err != nil { // restores are idempotent; retry once after a stall
				err = c.Apply(ctx, restore...)
			}
			if err != nil {
				rows = append(rows, row{control: control + " (restore)", script: restore[0].Script(), result: "FAILED: " + err.Error()})
			}
		}
	}
	setup := func(a vdjscript.Action) {
		if err := c.Apply(ctx, a); err != nil {
			rows = append(rows, row{control: "setup", script: a.Script(), result: "FAILED: " + err.Error()})
		}
	}
	silent := func() error {
		s, err := c.State(ctx, d)
		if err != nil {
			return err
		}
		if s.Volume > 0 {
			return fmt.Errorf("deck %d volume is %.2f; refusing to play", d, s.Volume)
		}
		return nil
	}

	if load != "" {
		try("Load", d.Load(load))
		if before, err = c.State(ctx, d); err != nil {
			return err
		}
	}
	if !before.Loaded {
		return fmt.Errorf("deck %d has no track; pass -load", d)
	}
	if before.Playing {
		try("Pause", d.Pause())
	}

	try("SetVolume", d.SetVolume(0.37), d.SetVolume(0))
	try("SetGain", d.SetGain(0.62), d.SetGain(before.Gain))
	for _, b := range vdjscript.EQBands {
		try("SetEQ "+string(b), d.SetEQ(b, 0.2), d.SetEQ(b, before.EQ[b]))
	}
	try("SetFilter", d.SetFilter(0.3), d.SetFilter(before.Filter))
	for _, s := range vdjscript.Stems {
		prior := before.Stems[s]
		try("SetStem "+string(s), d.SetStem(s, 0.15), d.SetStem(s, prior.Value))
		try("MuteStem "+string(s), d.MuteStem(s, !prior.Muted), d.MuteStem(s, prior.Muted))
	}
	try("ResetStems", d.ResetStems(), restoreStems(d, before)...)
	try("SetTempo", d.SetTempo(103), d.SetTempo(before.Tempo))
	try("SetKey", d.SetKey(2), d.SetKey(before.KeyShift))
	try("SetKeyLock", d.SetKeyLock(!before.KeyLock), d.SetKeyLock(before.KeyLock))

	try("Goto", d.Goto(32), d.Goto(before.Beat))
	try("Goto negative", d.Goto(-6.5), d.Goto(before.Beat))
	try("Goto 0", d.Goto(0), d.Goto(before.Beat))
	setup(d.Goto(16))
	try("BeatJump +8", d.BeatJump(8))
	try("BeatJump -4", d.BeatJump(-4), d.Goto(before.Beat))

	setup(d.Goto(32))
	try("SetLoop", d.SetLoop(8))
	try("HalveLoop", d.HalveLoop())
	try("DoubleLoop", d.DoubleLoop())
	try("ExitLoop", d.ExitLoop())
	try("Reloop", d.Reloop(), d.ExitLoop(), d.Goto(before.Beat))

	cues, err := c.HotCues(ctx, d, 99)
	if err != nil {
		return err
	}
	slot := 0
	for i := len(cues) - 1; i >= 0; i-- {
		if !cues[i] {
			slot = i + 1
			break
		}
	}
	if slot > 0 {
		try("SetHotCue", d.SetHotCue(slot, 30*time.Second))
		try("NameHotCue", d.NameHotCue(slot, "vdjvalidate"))
		try("JumpToHotCue", d.JumpToHotCue(slot))
		try("DeleteHotCue", d.DeleteHotCue(slot), d.Goto(before.Beat))
	}

	for slotFX := 1; slotFX <= 3; slotFX++ {
		l, err := c.EffectLayout(ctx, d, slotFX)
		if err != nil || l.Name != "" {
			continue // only use an empty effect slot
		}
		none := vdjscript.Effect("none")
		try("SelectEffect", d.SelectEffect(slotFX, vdjscript.Echo))
		try("SetEffectSlider", d.SetEffectSlider(slotFX, 1, 0.8))
		try("SetEffect on", d.SetEffect(slotFX, true))
		try("EffectsOff", d.EffectsOff())
		try("SetEffect off", d.SetEffect(slotFX, false), vdjscript.Script(fmt.Sprintf("deck %d effect_select %d '%s'", d, slotFX, none)))
		break
	}

	if err := silent(); err != nil {
		return err
	}
	try("Play (volume 0)", d.Play(), d.Pause(), d.Goto(before.Beat))

	after, err := c.State(ctx, d)
	if err != nil {
		return err
	}
	fmt.Printf("Deck %d, %s - %s\n\n| Control | Script | Result | Round trip |\n|---|---|---|---|\n", d, before.Artist, before.Title)
	failed := 0
	for _, r := range rows {
		if strings.HasPrefix(r.result, "FAILED") {
			failed++
		}
		fmt.Printf("| %s | `%s` | %s | %s |\n", r.control, r.script, strings.ReplaceAll(r.result, "|", "/"), r.latency.Round(time.Millisecond))
	}
	fmt.Printf("\n%d checks, %d failed. Volume after: %.2f, playing: %v, beat %.2f (start %.2f).\n", len(rows), failed, after.Volume, after.Playing, after.Beat, before.Beat)
	if failed > 0 {
		return fmt.Errorf("%d checks failed", failed)
	}
	return nil
}

func restoreStems(d vdjscript.Deck, s vdjscript.DeckState) []vdjscript.Action {
	var out []vdjscript.Action
	for _, st := range vdjscript.Stems {
		out = append(out, d.SetStem(st, s.Stems[st].Value), d.MuteStem(st, s.Stems[st].Muted))
	}
	return out
}
