package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

func isControl(r rune) bool { return unicode.IsControl(r) }

// Action is one VDJScript action, optionally paired with a read-back that
// proves it took effect. Builders such as Deck.SetVolume never fail
// directly: an invalid argument is carried in the Action and returned by
// Do or Apply, so actions compose without error plumbing.
type Action struct {
	script  string
	checks  []check
	err     error
	gesture *Gesture
}

// Gesture is a continuous control move: a slider set to a value, on one
// deck or (Deck 0) on the mixer. The slider builders (Deck.SetVolume,
// SetGain, SetFilter, SetEQ, SetStem, SetEffectSlider, SetTempo,
// SetCrossfader, SetMasterVolume) record one, so a FastPath (such as
// package midi) can carry the musical value rather than the VDJScript
// text. Wrapped and scheduled actions (After, AfterBeats, Ramp) have none.
type Gesture struct {
	Deck Deck // 0 for the mixer
	// Control is the VDJScript verb: "volume", "gain", "filter", "eq_low",
	// "stem 'Bass'", "effect_slider 1 2", "crossfader", "master_volume",
	// "pitch" for tempo, or "wheel" for a platter turn.
	Control string
	// Value is the slider position from 0 to 1, except for "pitch", where
	// it is the tempo as a percentage of the record's own (100 is
	// original), and "wheel", where it is the signed record time the
	// platter turns by, in milliseconds.
	Value float64
}

// Gesture returns the action's gesture, if it is a single slider move.
func (a Action) Gesture() (Gesture, bool) {
	if a.err != nil || a.gesture == nil {
		return Gesture{}, false
	}
	return *a.gesture, true
}

func (a Action) with(g Gesture) Action {
	if a.err == nil {
		a.gesture = &g
	}
	return a
}

// Doer sends actions without verifying them. *NetworkControl implements it
// (over a fast path too, when one is set), and so does *midi.Port alone,
// so musical code can be written once for either transport.
type Doer interface {
	Do(ctx context.Context, actions ...Action) error
}

var _ Doer = (*NetworkControl)(nil)

// FastPath carries actions to VirtualDJ with less latency than Network
// Control, such as a MIDI port (package midi). NetworkControl sends a
// whole call through the fast path only when Carries accepts every
// action in it, so a call is never split and order is kept; otherwise
// the call goes over Network Control as usual. The impact guard
// (WithImpacts) checks the call first either way, and Apply still reads
// back over Network Control.
type FastPath interface {
	Carries(actions []Action) bool
	Send(actions []Action) error
}

// WithFastPath sends calls whose actions f carries through f.
func WithFastPath(f FastPath) Option { return func(c *NetworkControl) { c.fast = f } }

// WithoutFastPath returns a copy of c that sends everything over Network
// Control.
func (c *NetworkControl) WithoutFastPath() *NetworkControl {
	cp := *c
	cp.fast = nil
	return &cp
}

func (c *NetworkControl) carried(actions []Action) bool {
	return c.fast != nil && c.fast.Carries(actions)
}

// send delivers an admitted script and its actions by the fastest route.
func (c *NetworkControl) send(ctx context.Context, script string, actions []Action) error {
	if c.carried(actions) {
		if err := ctx.Err(); err != nil {
			return err
		}
		return c.fast.Send(actions)
	}
	_, err := c.Execute(ctx, script)
	return err
}

type check struct {
	reads   []string // read after the action
	before  []string // read before the action, for relative moves
	ok      func(before, after []string) bool
	want    string        // human description of the expected state
	timeout time.Duration // overrides the client's verify timeout
	delay   time.Duration // the action is scheduled this far ahead
	beats   float64       // or this many beats ahead, at the BPM read last in before
}

// Script returns the VDJScript text, or "" when the action is invalid.
func (a Action) Script() string {
	if a.err != nil {
		return ""
	}
	return a.script
}

// Err reports an invalid argument detected when the action was built.
func (a Action) Err() error { return a.err }

// Verified reports whether Apply can confirm this action by read-back.
func (a Action) Verified() bool { return a.err == nil && len(a.checks) > 0 }

// Script wraps trusted, hand-written VDJScript as an unverified Action.
func Script(s string) Action {
	if strings.TrimSpace(s) == "" {
		return Action{err: errors.New("vdjscript: empty script")}
	}
	return Action{script: s}
}

func invalid(format string, args ...any) Action {
	return Action{err: fmt.Errorf("vdjscript: "+format, args...)}
}

// VerifyError reports an action that ran but whose read-back did not show
// the expected state before the verify timeout.
type VerifyError struct {
	Script string   // the action that did not verify
	Want   string   // the expected state
	Got    []string // the last read-back values
}

func (e *VerifyError) Error() string {
	return fmt.Sprintf("vdjscript: %q did not verify: want %s, read %q", e.Script, e.Want, e.Got)
}

func join(actions []Action) (string, error) {
	if len(actions) == 0 {
		return "", errors.New("vdjscript: no actions")
	}
	parts := make([]string, len(actions))
	for i, a := range actions {
		if a.err != nil {
			return "", a.err
		}
		if a.script == "" {
			return "", fmt.Errorf("vdjscript: action %d is empty", i)
		}
		parts[i] = a.script
	}
	return strings.Join(parts, " & "), nil
}

// Do runs actions in order as one script in one round trip, so they land
// in the same audio frame. It does not verify the result. It is not a
// transaction: if VirtualDJ rejects one action, earlier ones may have run.
func (c *NetworkControl) Do(ctx context.Context, actions ...Action) error {
	script, err := join(actions)
	if err != nil {
		return err
	}
	if err := c.admit(script); err != nil {
		return err
	}
	return c.send(ctx, script, actions)
}

// Apply runs actions like Do, then reads back every verifiable action in
// one batched query, polling until all match or the verify timeout
// passes. Actions without a read-back (see Action.Verified) are sent but
// not confirmed. Relative actions such as BeatJump add one read before
// the actions run. A *VerifyError names the first action that did not
// take effect.
func (c *NetworkControl) Apply(ctx context.Context, actions ...Action) error {
	script, err := join(actions)
	if err != nil {
		return err
	}
	if err := c.admit(script); err != nil {
		return err
	}
	type pending struct {
		script    string
		c         *check
		before    []string
		readAt, n int
	}
	var ps []pending
	var pre []string
	for _, a := range actions {
		for _, ch := range a.checks {
			ch := ch
			p := pending{script: a.script, c: &ch, readAt: len(pre), n: len(ch.before)}
			pre = append(pre, ch.before...)
			ps = append(ps, p)
		}
	}
	var preVals []string
	if len(pre) > 0 {
		if preVals, err = c.QueryMany(ctx, pre...); err != nil {
			return fmt.Errorf("vdjscript: reading state before actions: %w", err)
		}
	}
	for i := range ps {
		ps[i].before = preVals[ps[i].readAt : ps[i].readAt+ps[i].n]
		if b := ps[i].c.beats; b > 0 {
			bpm, ok := num(ps[i].before[len(ps[i].before)-1])
			if !ok || bpm <= 0 {
				return fmt.Errorf("vdjscript: no BPM to time %q", ps[i].script)
			}
			ps[i].c.delay = time.Duration(b * 60 / bpm * float64(time.Second))
		}
	}
	if err := c.send(ctx, script, actions); err != nil {
		return err
	}
	if len(ps) == 0 {
		return nil
	}
	start := time.Now()
	for {
		var reads []string
		for _, p := range ps {
			reads = append(reads, p.c.reads...)
		}
		vals, err := c.QueryMany(ctx, reads...)
		if err != nil {
			return fmt.Errorf("vdjscript: verifying actions: %w", err)
		}
		var failed *VerifyError
		var remaining []pending
		at := 0
		for _, p := range ps {
			got := vals[at : at+len(p.c.reads)]
			at += len(p.c.reads)
			if time.Since(start) >= p.c.delay && p.c.ok(p.before, got) {
				continue
			}
			timeout := c.verifyTimeout
			if p.c.timeout > timeout {
				timeout = p.c.timeout
			}
			if time.Since(start) >= p.c.delay+timeout && failed == nil {
				failed = &VerifyError{Script: p.script, Want: p.c.want, Got: got}
			}
			remaining = append(remaining, p)
		}
		if len(remaining) == 0 {
			return nil
		}
		if failed != nil {
			return failed
		}
		ps = remaining
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}
