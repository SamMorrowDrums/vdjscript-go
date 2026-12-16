package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// VerbName is a documented VDJScript verb. Every verb has a generated
// constant (VerbPlay, VerbSamplerPlay, ...) whose comment gives its Impact
// and live-probe Status; see VERBS.md for the full table.
type VerbName string

// Arg is one typed VDJScript argument. Invalid values are carried inside
// the Arg and reported by the Action or Expr that uses it.
type Arg struct {
	s   string
	err error
}

func badArg(format string, a ...any) Arg { return Arg{err: fmt.Errorf("vdjscript: "+format, a...)} }

// Num is a plain number, such as a slot or a step count.
func Num(f float64) Arg {
	if !finite(f) {
		return badArg("number %v", f)
	}
	return Arg{s: strconv.FormatFloat(f, 'f', -1, 64)}
}

// Int is a whole number.
func Int(n int) Arg { return Arg{s: strconv.Itoa(n)} }

// Signed is a number that always carries its sign. VirtualDJ treats a
// signed value as relative (goto +4, beatjump -8).
func Signed(f float64) Arg {
	if !finite(f) {
		return badArg("number %v", f)
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if f >= 0 {
		s = "+" + s
	}
	return Arg{s: s}
}

// Percent is a slider position in percent, 0 to 100.
func Percent(p float64) Arg {
	if !finite(p) || p < -100 || p > 200 {
		return badArg("percent %v", p)
	}
	return Arg{s: strconv.FormatFloat(math.Round(p*100)/100, 'f', -1, 64) + "%"}
}

// Beats is a length in beats ("4bt").
func Beats(b float64) Arg {
	if !finite(b) {
		return badArg("beats %v", b)
	}
	return Arg{s: strconv.FormatFloat(b, 'f', -1, 64) + "bt"}
}

// Millis is a time in milliseconds ("250ms").
func Millis(d time.Duration) Arg { return Arg{s: strconv.FormatInt(ms(d).Milliseconds(), 10) + "ms"} }

// Switch is "on" or "off".
func Switch(on bool) Arg { return Arg{s: onOff(on)} }

// Str is a quoted text argument, such as an effect, stem or variable name.
func Str(s string) Arg {
	q, ok := quote(s)
	if !ok {
		return badArg("text argument is empty or contains quotes, backslashes or control characters")
	}
	return Arg{s: q}
}

func command(v VerbName, args []Arg) (string, error) {
	c, err := Default()
	if err != nil {
		return "", err
	}
	if _, ok := c.Lookup(string(v)); !ok {
		return "", fmt.Errorf("vdjscript: unknown verb %q", v)
	}
	parts := []string{string(v)}
	for _, a := range args {
		if a.err != nil {
			return "", a.err
		}
		if a.s == "" {
			return "", fmt.Errorf("vdjscript: empty argument to %s", v)
		}
		parts = append(parts, a.s)
	}
	return strings.Join(parts, " "), nil
}

// Run builds any documented verb as an unverified Action without a deck
// prefix, for global verbs such as crossfader or sampler_play.
func Run(v VerbName, args ...Arg) Action {
	s, err := command(v, args)
	if err != nil {
		return Action{err: err}
	}
	return Action{script: s}
}

// Run builds any documented verb on this deck as an unverified Action.
func (d Deck) Run(v VerbName, args ...Arg) Action {
	if !d.valid() {
		return invalid("deck %d outside 1..99", int(d))
	}
	a := Run(v, args...)
	if a.err != nil {
		return a
	}
	a.script = d.prefix() + a.script
	return a
}

// Expr is a query expression for Read.
type Expr struct {
	s   string
	err error
}

// Get builds a query of any documented verb, without a deck prefix.
func Get(v VerbName, args ...Arg) Expr {
	s, err := command(v, args)
	return Expr{s: s, err: err}
}

// Get builds a query of any documented verb on this deck.
func (d Deck) Get(v VerbName, args ...Arg) Expr {
	if !d.valid() {
		return Expr{err: fmt.Errorf("vdjscript: deck %d outside 1..99", int(d))}
	}
	e := Get(v, args...)
	e.s = d.prefix() + e.s
	return e
}

// Read evaluates expressions in one round trip. As with QueryMany, an
// expression VirtualDJ cannot evaluate reads as "".
func (c *NetworkControl) Read(ctx context.Context, exprs ...Expr) ([]string, error) {
	s := make([]string, len(exprs))
	for i, e := range exprs {
		if e.err != nil {
			return nil, e.err
		}
		s[i] = e.s
	}
	return c.QueryMany(ctx, s...)
}

// ErrImpact is returned when an action contains a verb whose Impact the
// client was not configured to allow (see WithImpacts).
var ErrImpact = errors.New("vdjscript: verb impact not allowed")

// WithImpacts makes Do and Apply refuse, before sending, any action that
// contains a verb outside the allowed impacts, including verbs written
// by hand with Script. Unknown verbs are refused too. Use it to keep a
// test or a rehearsal away from the audience, the library or the system.
func WithImpacts(allowed ...Impact) Option {
	return func(c *NetworkControl) {
		c.allowed = map[Impact]bool{}
		for _, i := range allowed {
			c.allowed[i] = true
		}
	}
}

// Impacts lists the Impact of every verb in a script, in order.
func Impacts(script string) ([]Impact, error) {
	cat, err := Default()
	if err != nil {
		return nil, err
	}
	var out []Impact
	for _, seg := range strings.Split(blankQuotes(script), "&") {
		f := strings.Fields(strings.NewReplacer("?", " ? ", ":", " : ", "(", " ", ")", " ").Replace(seg))
		for len(f) >= 2 && f[0] == "deck" {
			f = f[2:]
		}
		for i := 0; i < len(f); i++ {
			if i > 0 && f[i-1] != "?" && f[i-1] != ":" {
				continue
			}
			w := f[i]
			if w == "?" || w == ":" || w == "" {
				continue
			}
			for w == "deck" && i+2 < len(f) {
				i += 2
				w = f[i]
			}
			if strings.ContainsAny(w[:1], "0123456789+-'\"`") {
				continue
			}
			v, ok := cat.Lookup(w)
			if !ok {
				return out, fmt.Errorf("%w: unknown verb %q", ErrImpact, w)
			}
			out = append(out, v.Impact)
		}
	}
	return out, nil
}

func (c *NetworkControl) admit(script string) error {
	if c.allowed == nil {
		return nil
	}
	imps, err := Impacts(script)
	if err != nil {
		return err
	}
	for _, i := range imps {
		if !c.allowed[i] {
			return fmt.Errorf("%w: %s", ErrImpact, i)
		}
	}
	return nil
}

// blankQuotes replaces quoted text with a placeholder word, so separators
// inside a path or name ("netsearch://x", 'a & b') are not read as syntax.
func blankQuotes(s string) string {
	var b strings.Builder
	var q rune
	for _, r := range s {
		switch {
		case q != 0:
			if r == q {
				q = 0
			}
		case r == '\'' || r == '"' || r == '`':
			q = r
			b.WriteString("'q")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
