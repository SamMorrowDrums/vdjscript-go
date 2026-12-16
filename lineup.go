package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// StemsMode is VirtualDJ's stemsRealtimeSeparation option: what happens
// when a record without prepared stems is loaded.
type StemsMode string

const (
	// StemsAlways separates every record on load, without asking. With
	// stemsSavedStems on Automatic the separation is saved as prepared
	// stems for next time.
	StemsAlways StemsMode = "Always"
	// StemsOnDemand separates only when stems are first used, with a short
	// delay and reduced quality at the start.
	StemsOnDemand StemsMode = "On-Demand"
	// StemsPrepared uses prepared stems and offers, in a prompt on screen,
	// to prepare missing ones. Unanswered, the prompt prepares nothing,
	// which is no use to a program: prefer StemsAlways.
	StemsPrepared StemsMode = "Prepared"
	// StemsReducedQuality silently uses reduced-quality real-time stems
	// when no prepared stems exist.
	StemsReducedQuality StemsMode = "Reduced quality"
	// StemsDisabled never separates; modern waveforms go too.
	StemsDisabled StemsMode = "Fully disabled"
)

// StemsModes lists every StemsMode.
var StemsModes = []StemsMode{StemsAlways, StemsOnDemand, StemsPrepared, StemsReducedQuality, StemsDisabled}

// DefaultStemsMode is what this library recommends for programs: never
// prompt, and save what it separates.
const DefaultStemsMode = StemsAlways

// SetStemsMode sets stemsRealtimeSeparation and reads it back. It is an
// application setting: it applies to every deck, including ones playing.
func (c *NetworkControl) SetStemsMode(ctx context.Context, m StemsMode) error {
	ok := false
	for _, x := range StemsModes {
		ok = ok || x == m
	}
	if !ok {
		return fmt.Errorf("vdjscript: stems mode %q", m)
	}
	// Quoted only when it must be: VirtualDJ ignores some quoted values.
	arg, err := Token(string(m))
	if strings.Contains(string(m), " ") {
		arg, err = Text(string(m))
	}
	if err != nil {
		return err
	}
	return c.SetSetting(ctx, "stemsRealtimeSeparation", arg, string(m))
}

// StemsMode reads stemsRealtimeSeparation.
func (c *NetworkControl) StemsMode(ctx context.Context) (StemsMode, error) {
	s, err := c.Setting(ctx, "stemsRealtimeSeparation")
	return StemsMode(strings.TrimSpace(s)), err
}

// StemsStatus is what stems a loaded record has.
type StemsStatus struct {
	Available bool // stems can be used now, real-time or prepared
	Prepared  bool // prepared high-quality stems (VirtualDJ's 2.0 engine)
	// Ready is has_stems 'ready': the 2.0 engine has separated the playing
	// position. It reads false on the real-time 1.0 engine.
	Ready bool
}

// Stems reads a deck's stems status in one request.
func (c *NetworkControl) Stems(ctx context.Context, d Deck) (StemsStatus, error) {
	if !d.valid() {
		return StemsStatus{}, fmt.Errorf("vdjscript: deck %d outside 1..99", int(d))
	}
	got, err := c.QueryMany(ctx, d.prefix()+"has_stems", d.prefix()+`has_stems '2.0'`, d.prefix()+`has_stems 'ready'`)
	if err != nil {
		return StemsStatus{}, err
	}
	a, _ := boolean(got[0])
	p, _ := boolean(got[1])
	r, _ := boolean(got[2])
	return StemsStatus{a, p, r}, nil
}

// StemsNeed is how far LineUp waits for stems.
type StemsNeed int

const (
	StemsAny    StemsNeed = iota // don't wait
	StemsUsable                  // wait until stems are ready at the park point
	StemsHQ                      // wait for prepared high-quality stems
)

// LineUp describes a record to make ready on a deck.
type LineUp struct {
	Deck  Deck
	Track string // a file path or netsearch:// address
	// Volume is the deck fader once lined up: 0 keeps it hidden.
	Volume    float64
	KeyLock   bool
	Prelisten bool
	// Park is where to leave the playhead: a hot cue slot (ParkCue > 0)
	// or a beat (Park), which may be negative to sit before beat 0 for a
	// pickup.
	ParkCue int
	Park    float64
	// Tempo, if nonzero, is the pitch in percent of the record's own
	// tempo. KeyShift is semitones from the record's key.
	Tempo    float64
	KeyShift int
	Stems    StemsNeed
	// Timeout bounds the whole line-up; 0 is 90 seconds. Streamed records
	// can take seconds to load and much longer to separate.
	Timeout time.Duration
}

// Ready reports a lined-up record.
type Ready struct {
	State   DeckState
	Stems   StemsStatus
	Cleared []Diff // controls the clean slate had to reset
	Took    time.Duration
}

// ErrNotReady is returned when a record is loaded but its analysis or
// stems did not arrive in time. The Ready value still describes the deck.
var ErrNotReady = errors.New("vdjscript: record not ready")

// LineUp loads a record onto a paused deck and makes it ready to play: it
// waits for the analysis (a BPM), resets every control to a clean slate at
// the given volume, applies tempo and key, parks the playhead and, if
// asked, waits for stems. Everything is read back. It never starts the
// deck and refuses one that is playing.
func (c *NetworkControl) LineUp(ctx context.Context, l LineUp) (Ready, error) {
	start := time.Now()
	t := l.Timeout
	if t <= 0 {
		t = 90 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, t)
	defer cancel()
	d := l.Deck
	if !d.valid() {
		return Ready{}, fmt.Errorf("vdjscript: deck %d outside 1..99", int(d))
	}
	if p, err := c.Query(ctx, d.prefix()+"play"); err != nil {
		return Ready{}, err
	} else if on, _ := boolean(p); on {
		return Ready{}, fmt.Errorf("%w: deck %d", ErrPlaying, int(d))
	}
	if err := c.Apply(ctx, d.Load(l.Track)); err != nil {
		return Ready{}, err
	}
	var r Ready
	for {
		bpm, err := c.Query(ctx, d.prefix()+"get_bpm")
		if f, ok := num(bpm); err == nil && ok && f > 0 {
			break
		}
		if err := pause(ctx, 100*time.Millisecond); err != nil {
			return r, fmt.Errorf("%w: no analysis for %s", ErrNotReady, l.Track)
		}
	}
	cleared, err := c.CleanSlate(ctx, d, SlateOptions{Volume: l.Volume, KeyLock: l.KeyLock, Prelisten: l.Prelisten})
	r.Cleared = cleared
	if err != nil {
		return r, err
	}
	var moves []Action
	if l.Tempo != 0 {
		moves = append(moves, d.SetTempo(l.Tempo))
	}
	if l.KeyShift != 0 {
		moves = append(moves, d.SetKey(l.KeyShift))
	}
	if l.ParkCue > 0 {
		moves = append(moves, d.JumpToHotCue(l.ParkCue))
	} else {
		moves = append(moves, d.Goto(l.Park))
	}
	if err := c.Apply(ctx, moves...); err != nil {
		return r, err
	}
	for {
		if r.Stems, err = c.Stems(ctx, d); err != nil {
			return r, err
		}
		if l.Stems == StemsAny || l.Stems == StemsUsable && (r.Stems.Available || r.Stems.Ready || r.Stems.Prepared) || l.Stems == StemsHQ && r.Stems.Prepared {
			break
		}
		if err := pause(ctx, 250*time.Millisecond); err != nil {
			r.State, _ = c.State(context.WithoutCancel(ctx), d)
			r.Took = time.Since(start)
			return r, fmt.Errorf("%w: stems for %s", ErrNotReady, l.Track)
		}
	}
	r.State, err = c.State(ctx, d)
	r.Took = time.Since(start)
	return r, err
}

func pause(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
