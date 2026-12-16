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
	script string
	checks []check
	err    error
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
	_, err = c.Execute(ctx, script)
	return err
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
	if _, err := c.Execute(ctx, script); err != nil {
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
