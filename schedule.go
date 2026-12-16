package vdjscript

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// VirtualDJ runs wait and repeat_start on its own clock, so scheduled
// actions land with VirtualDJ's timing rather than HTTP latency. Measured
// on VirtualDJ 2026, a 250ms wait fired within the ~35ms resolution of
// the measurement, and beat waits follow the named deck's tempo.

// After schedules actions to run d from now inside VirtualDJ, sent in one
// request. Apply verifies the actions after the delay.
func After(d time.Duration, actions ...Action) Action {
	m := ms(d).Milliseconds()
	if m < 1 || m > 3600000 {
		return invalid("after %v must be 1ms..1h", d)
	}
	script, err := join(actions)
	if err != nil {
		return Action{err: err}
	}
	a := Action{script: fmt.Sprintf("wait %dms & %s", m, script)}
	for _, x := range actions {
		for _, c := range x.checks {
			c.delay += time.Duration(m) * time.Millisecond
			a.checks = append(a.checks, c)
		}
	}
	return a
}

// AfterBeats schedules actions to run after a number of this deck's beats,
// at its current tempo (a paused deck still counts at its BPM). The delay
// depends on tempo, so the result is not verified; read State afterwards.
func (d Deck) AfterBeats(beats float64, actions ...Action) Action {
	if !d.valid() {
		return invalid("deck %d outside 1..99", int(d))
	}
	if !finite(beats) || beats <= 0 || beats > 1024 {
		return invalid("after %v beats must be within 0..1024", beats)
	}
	script, err := join(actions)
	if err != nil {
		return Action{err: err}
	}
	return Action{script: d.prefix() + "wait " + strconv.FormatFloat(beats, 'f', -1, 64) + "bt & " + script}
}

func scriptName(s string) (string, bool) {
	if s == "" || strings.ContainsFunc(s, func(r rune) bool {
		return !(r == '$' || r == '_' || r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
	}) {
		return "", false
	}
	return "'" + s + "'", true
}

// Repeat runs actions now and then every interval inside VirtualDJ, times
// times in total, or until StopRepeat when times is 0. Starting a repeat
// with a running name replaces it. Not verified.
func Repeat(name string, every time.Duration, times int, actions ...Action) Action {
	n, ok := scriptName(name)
	m := ms(every).Milliseconds()
	if !ok || m < 10 || times < 0 {
		return invalid("repeat %q every %v x%d", name, every, times)
	}
	script, err := join(actions)
	if err != nil {
		return Action{err: err}
	}
	count := ""
	if times > 0 {
		count = " " + strconv.Itoa(times)
	}
	return Action{script: fmt.Sprintf("repeat_start_instant %s %dms%s & %s", n, m, count, script)}
}

// StopRepeat stops a repeat started with Repeat.
func StopRepeat(name string) Action {
	n, ok := scriptName(name)
	if !ok {
		return invalid("repeat name %q", name)
	}
	return Action{script: "repeat_stop " + n}
}

// GotoTime places the playhead at a time in the record, accurate to the
// millisecond. On a playing deck the read-back allows one second of travel.
func (d Deck) GotoTime(at time.Duration) Action {
	m := ms(at).Milliseconds()
	if at < 0 || m > 24*3600*1000 {
		return invalid("goto time %v", at)
	}
	return d.action(fmt.Sprintf("goto %dms", m), &check{reads: []string{"get_time 'elapsed' 1000"},
		want: fmt.Sprintf("at %dms", m), ok: func(_, got []string) bool {
			v, ok := num(got[0])
			return ok && v >= float64(m)-2 && v <= float64(m)+1000
		}})
}

// SetVar sets a VirtualDJ script variable. Names starting with $ are
// global; others belong to the deck the script runs on. Variables are how
// skins, pads and mappings share state with your program.
func SetVar(name string, v float64) Action {
	n, ok := scriptName(name)
	if !ok || !finite(v) {
		return invalid("variable %q = %v", name, v)
	}
	val := strconv.FormatFloat(v, 'f', -1, 64)
	return Action{script: "set " + n + " " + val, checks: []check{{reads: []string{"get_var " + n},
		ok: near(v, 1e-9+math.Abs(v)*1e-6), want: fmt.Sprintf("%s = %s", name, val)}}}
}

// Var reads a script variable; unset variables read 0.
func (c *NetworkControl) Var(ctx context.Context, name string) (float64, error) {
	n, ok := scriptName(name)
	if !ok {
		return 0, fmt.Errorf("vdjscript: variable name %q", name)
	}
	s, err := c.Query(ctx, "get_var "+n)
	if err != nil {
		return 0, err
	}
	v, good := num(s)
	if !good {
		return 0, fmt.Errorf("vdjscript: variable %q reads %q", name, s)
	}
	return v, nil
}
