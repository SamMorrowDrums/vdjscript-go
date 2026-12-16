package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Control is one piece of deck state that Snapshot, Restore and CleanSlate
// manage: how to read it, how to write a value back, and its neutral value.
type Control struct {
	Name    string // the query, without the deck prefix: "stem 'Vocal'"
	Toggle  bool   // reads yes/no; written on/off
	Neutral string // clean-slate value: "0.5", "no", "0"
	write   func(v string) (string, bool)
}

func slider(name string, neutral string) Control {
	return Control{Name: name, Neutral: neutral, write: func(v string) (string, bool) {
		f, ok := num(v)
		if !ok {
			return "", false
		}
		return name + " " + strconv.FormatFloat(math.Round(f*10000)/100, 'f', -1, 64) + "%", true
	}}
}

func toggle(name, verb string) Control {
	return Control{Name: name, Toggle: true, Neutral: "no", write: func(v string) (string, bool) {
		on, ok := boolean(v)
		return verb + " " + onOff(on), ok
	}}
}

// DeckControls is everything a record, a mix or a stray click can leave on
// a deck that changes how the next record sounds. Stem mute pads are
// separate state from the stem sliders: a deck can read 0.5 on every slider
// with only_stem on, so both are listed.
func DeckControls() []Control {
	cs := []Control{
		slider("volume", "1"), slider("gain", "0.5"), slider("filter", "0.5"),
	}
	for _, b := range EQBands {
		cs = append(cs, slider("eq_"+string(b), "0.5"))
	}
	for _, s := range Stems {
		q := "'" + string(s) + "'"
		cs = append(cs, slider("stem "+q, "0.5"), toggle("mute_stem "+q, "mute_stem "+q))
	}
	for i := 1; i <= 3; i++ {
		n := "effect_active " + strconv.Itoa(i)
		cs = append(cs, toggle(n, n))
	}
	cs = append(cs,
		Control{Name: "get_key_modifier", Neutral: "0", write: func(v string) (string, bool) {
			f, ok := num(v)
			return "key " + strconv.Itoa(int(math.Round(f))), ok
		}},
		Control{Name: "key_lock", Toggle: true, Neutral: "yes", write: func(v string) (string, bool) {
			on, ok := boolean(v)
			return "key_lock " + onOff(on), ok
		}},
		Control{Name: "loop", Toggle: true, Neutral: "no", write: func(v string) (string, bool) {
			// A loop can be ended but not recreated from a flag.
			on, ok := boolean(v)
			return "loop_exit", ok && !on
		}},
		toggle("reverse", "reverse"), toggle("slip_mode", "slip_mode"), toggle("pfl", "pfl"),
	)
	return cs
}

// Snapshot is the value of every Control on one deck at one moment.
type Snapshot struct {
	Deck   Deck
	Values map[string]string // by Control.Name
}

// Snapshot reads every Control on the deck in one request.
func (c *NetworkControl) Snapshot(ctx context.Context, d Deck) (Snapshot, error) {
	if !d.valid() {
		return Snapshot{}, fmt.Errorf("vdjscript: deck %d outside 1..99", int(d))
	}
	cs := DeckControls()
	q := make([]string, len(cs))
	for i, ct := range cs {
		q[i] = d.prefix() + ct.Name
	}
	got, err := c.QueryMany(ctx, q...)
	if err != nil {
		return Snapshot{}, err
	}
	s := Snapshot{Deck: d, Values: map[string]string{}}
	for i, ct := range cs {
		s.Values[ct.Name] = strings.TrimSpace(got[i])
	}
	return s, nil
}

func same(ct Control, got, want string) bool {
	if ct.Toggle {
		g, ok1 := boolean(got)
		w, ok2 := boolean(want)
		return ok1 && ok2 && g == w
	}
	g, ok1 := num(got)
	w, ok2 := num(want)
	return ok1 && ok2 && math.Abs(g-w) < 0.006
}

// Diff is a control whose value differs from the wanted one.
type Diff struct {
	Control   string
	Got, Want string
}

func (d Diff) String() string { return fmt.Sprintf("%s: %s, want %s", d.Control, d.Got, d.Want) }

// ErrPlaying is returned when a clean slate or restore would audibly change
// a playing deck. Set AllowPlaying to do it anyway.
var ErrPlaying = errors.New("vdjscript: deck is playing")

// RestoreOptions tune Restore and CleanSlate.
type RestoreOptions struct {
	AllowPlaying bool // write to a deck that is playing
	DryRun       bool // report differences without writing
}

// Restore puts every Control back to the snapshot's value. It reads the
// deck first and writes only what differs, all in one request, so toggles
// are never flipped blindly; then it reads back and retries what did not
// take once. It returns what it changed, and an error listing anything
// still wrong. A loop that was on cannot be recreated and is reported.
func (c *NetworkControl) Restore(ctx context.Context, s Snapshot, o RestoreOptions) ([]Diff, error) {
	return c.converge(ctx, s.Deck, s.Values, o)
}

// SlateOptions describe the clean slate for CleanSlate.
type SlateOptions struct {
	Volume    float64 // deck fader, 0..1; 0 for a hidden deck
	KeyLock   bool    // key lock on, which most mixing wants
	Prelisten bool    // headphone cue (PFL) on, for measuring a hidden deck
	RestoreOptions
}

// CleanSlate sets every Control on a deck to neutral: EQ, filter, gain and
// every stem at 50% with no mute pads, effects off, no key shift, no loop,
// reverse or slip, and prelisten as asked. (Censor and loop roll cannot
// be read back over Network Control, so they are not managed.) Call it before loading or
// lining up a record so nothing from the last one leaks into it.
func (c *NetworkControl) CleanSlate(ctx context.Context, d Deck, o SlateOptions) ([]Diff, error) {
	want := map[string]string{}
	for _, ct := range DeckControls() {
		want[ct.Name] = ct.Neutral
	}
	want["volume"] = strconv.FormatFloat(math.Max(0, math.Min(1, o.Volume)), 'f', -1, 64)
	want["key_lock"], want["pfl"] = "no", "no"
	if o.KeyLock {
		want["key_lock"] = "yes"
	}
	if o.Prelisten {
		want["pfl"] = "yes"
	}
	return c.converge(ctx, d, want, o.RestoreOptions)
}

func (c *NetworkControl) converge(ctx context.Context, d Deck, want map[string]string, o RestoreOptions) ([]Diff, error) {
	if !d.valid() {
		return nil, fmt.Errorf("vdjscript: deck %d outside 1..99", int(d))
	}
	if !o.AllowPlaying && !o.DryRun {
		p, err := c.Query(ctx, d.prefix()+"play")
		if err != nil {
			return nil, err
		}
		if on, _ := boolean(p); on {
			return nil, fmt.Errorf("%w: deck %d", ErrPlaying, int(d))
		}
	}
	cs := DeckControls()
	var changed []Diff
	for attempt := 0; attempt < 2; attempt++ {
		now, err := c.Snapshot(ctx, d)
		if err != nil {
			return changed, err
		}
		var diffs []Diff
		var script []string
		for _, ct := range cs {
			w, ok := want[ct.Name]
			if !ok || same(ct, now.Values[ct.Name], w) {
				continue
			}
			diffs = append(diffs, Diff{ct.Name, now.Values[ct.Name], w})
			if s, ok := ct.write(w); ok {
				script = append(script, d.prefix()+s)
			}
		}
		if len(diffs) == 0 {
			return changed, nil
		}
		if o.DryRun {
			return diffs, nil
		}
		if attempt == 1 || len(script) == 0 {
			return changed, fmt.Errorf("vdjscript: deck %d did not converge: %s", int(d), joinDiffs(diffs))
		}
		if err := c.admit(strings.Join(script, " & ")); err != nil {
			return changed, err
		}
		if _, err := c.Execute(ctx, strings.Join(script, " & ")); err != nil {
			return changed, err
		}
		if attempt == 0 {
			changed = diffs
		}
	}
	return changed, nil
}

func joinDiffs(ds []Diff) string {
	s := make([]string, len(ds))
	for i, d := range ds {
		s[i] = d.String()
	}
	return strings.Join(s, "; ")
}
