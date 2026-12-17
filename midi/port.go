package midi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
)

// ErrNotCarried is returned by Port.Do for an action the layout has no
// control for: a value-carrying action other than a slider move, a
// button the layout lacks, a tempo outside the pitch range, a jog too
// large for one packet, or anything scheduled or wrapped. Nothing in the
// call is sent.
var ErrNotCarried = errors.New("midi: action has no MIDI control")

// Conn is a MIDI connection to VirtualDJ. Write sends complete messages,
// which must arrive in order and together, as one packet where the
// transport allows.
type Conn interface {
	Write(msgs []byte) error
	Close() error
}

// Reading is the last value VirtualDJ pushed or Seed read for an output:
// 0 or 1 for an LED and 0 to 1 for a bar, with its observation time.
type Reading struct {
	Value float64
	At    time.Time
}

// Port is the virtual controller: it sends live controls to VirtualDJ and
// keeps the state VirtualDJ pushes back. It is safe for concurrent use.
type Port struct {
	conn       Conn
	pitchRange float64
	tickMS     float64
	allowed    map[vdjscript.Impact]bool

	sliders map[sliderKey]Control
	buttons map[string]Control // by lower-cased script
	outputs map[address]Control
	byName  map[string]Control

	sendMu  sync.Mutex
	residue map[string]float64

	mu       sync.Mutex
	readings map[string]Reading
	watchers map[string][]chan Reading
}

type sliderKey struct {
	deck    vdjscript.Deck
	control string
}

type address struct {
	status byte // 0x90 for notes, 0xB0 for control changes, without the channel
	ch, n  byte
}

// Option configures a Port.
type Option func(*Port)

// WithPitchRange sets VirtualDJ's pitch range in percent (the pitchRange
// setting; 50 means ±50%), which converts a tempo to a slider position.
// It must match VirtualDJ's, or tempos land at the wrong speed; the
// default is 50. Read it with vdjscript.Deck(1).Run(vdjscript.VerbPitchRange)
// or the settings package.
func WithPitchRange(percent float64) Option { return func(p *Port) { p.pitchRange = percent } }

// WithTickMS sets how much record time, in milliseconds, one jog tick
// turns the platter. The default, 1800/JogFull (1.8 s of record per
// rotation, 33⅓ rpm), was measured exact on VirtualDJ 2026 with the
// generated definition.
func WithTickMS(ms float64) Option { return func(p *Port) { p.tickMS = ms } }

// WithImpacts makes Do refuse, before sending, any action containing a
// verb outside the allowed impacts, like vdjscript.WithImpacts.
// (Through vdjscript.WithFastPath, the NetworkControl's own guard
// applies.)
func WithImpacts(allowed ...vdjscript.Impact) Option {
	return func(p *Port) {
		p.allowed = map[vdjscript.Impact]bool{}
		for _, i := range allowed {
			p.allowed[i] = true
		}
	}
}

// WithLayout replaces the default layout. VirtualDJ must have the
// matching definition and mapping (WriteFiles).
func WithLayout(cs []Control) Option { return func(p *Port) { p.byName = nil; p.layout(cs) } }

// New returns a Port over conn. Feed VirtualDJ's messages to Receive to
// track pushed state; Open does that itself.
func New(conn Conn, opts ...Option) (*Port, error) {
	p := &Port{conn: conn, pitchRange: 50, tickMS: 1800.0 / JogFull, readings: map[string]Reading{}, residue: map[string]float64{}, watchers: map[string][]chan Reading{}}
	for _, o := range opts {
		o(p)
	}
	if p.byName == nil {
		p.layout(Layout())
	}
	if err := Validate(p.controls()); err != nil {
		return nil, err
	}
	if !(p.pitchRange > 0 && p.pitchRange <= 100) {
		return nil, fmt.Errorf("midi: pitch range %v%% outside (0, 100]", p.pitchRange)
	}
	if !(p.tickMS > 0) || math.IsInf(p.tickMS, 1) {
		return nil, fmt.Errorf("midi: jog tick duration %v ms must be finite and positive", p.tickMS)
	}
	return p, nil
}

func (p *Port) layout(cs []Control) {
	p.sliders = map[sliderKey]Control{}
	p.buttons = map[string]Control{}
	p.outputs = map[address]Control{}
	p.byName = map[string]Control{}
	for _, c := range cs {
		p.byName[c.Name] = c
		switch c.Kind {
		case Slider, Jog:
			p.sliders[sliderKey{c.gesture.Deck, c.gesture.Control}] = c
		case Button:
			p.buttons[normal(c.Action)] = c
		case LED:
			p.outputs[address{0x90, c.Channel, c.Number}] = c
		case Bar:
			p.outputs[address{0xB0, c.Channel, c.Number}] = c
		}
	}
}

func (p *Port) controls() []Control {
	out := make([]Control, 0, len(p.byName))
	for _, c := range p.byName {
		out = append(out, c)
	}
	return out
}

func normal(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// Close closes the connection after any in-flight send finishes.
func (p *Port) Close() error {
	p.sendMu.Lock()
	defer p.sendMu.Unlock()
	return p.conn.Close()
}

// The CoreMIDI packet length is a 16-bit byte count. A jog message takes
// three bytes and moves up to 63 ticks. Leave room for rounding residue.
const maxPacketBytes = 65535
const maxJogTicks = 63*(maxPacketBytes/3) - 1

func (p *Port) control(a vdjscript.Action) (Control, float64, bool) {
	if a.Err() != nil {
		return Control{}, 0, false
	}
	if g, ok := a.Gesture(); ok {
		c, ok := p.sliders[sliderKey{g.Deck, g.Control}]
		if !ok {
			return Control{}, 0, false
		}
		if c.Kind == Jog {
			ticks := g.Value / p.tickMS
			return c, ticks, math.Abs(ticks) <= maxJogTicks
		}
		v := g.Value
		if g.Control == "pitch" {
			v = 0.5 + (g.Value-100)/(2*p.pitchRange)
		}
		return c, v, v >= 0 && v <= 1
	}
	c, ok := p.buttons[normal(a.Script())]
	return c, 0, ok
}

func appendJog(out []byte, c Control, n int) []byte {
	for n != 0 {
		step := n
		if step > 63 {
			step = 63
		} else if step < -63 {
			step = -63
		}
		out = append(out, 0xB0|c.Channel, c.Number, byte(0x40+step))
		n -= step
	}
	return out
}

// Carries reports whether every action has a control. It implements
// vdjscript.FastPath.
func (p *Port) Carries(actions []vdjscript.Action) bool {
	if len(actions) == 0 {
		return false
	}
	for _, a := range actions {
		if _, _, ok := p.control(a); !ok {
			return false
		}
	}
	return true
}

// Send presses and moves the actions' controls in order, in one write, so
// a pair such as Deck(1).Pause() and Deck(2).Play() lands together. It
// implements vdjscript.FastPath, and sends nothing unless every action is
// carried.
func (p *Port) Send(actions []vdjscript.Action) error {
	return p.send(context.Background(), actions)
}

func (p *Port) send(ctx context.Context, actions []vdjscript.Action) error {
	if len(actions) == 0 {
		return errors.New("midi: no actions")
	}
	p.sendMu.Lock()
	defer p.sendMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	var msgs []byte
	pending := make(map[string]float64)
	for i, a := range actions {
		c, value, ok := p.control(a)
		if !ok {
			return fmt.Errorf("%w: action %d %q", ErrNotCarried, i, a.Script())
		}
		switch c.Kind {
		case Jog:
			r, ok := pending[c.Name]
			if !ok {
				r = p.residue[c.Name]
			}
			ticks := value + r
			n := int(math.Round(ticks))
			if (max(n, -n)+62)/63 > (maxPacketBytes-len(msgs))/3 {
				return fmt.Errorf("midi: action %d would exceed one MIDI packet (%d bytes)", i, maxPacketBytes)
			}
			msgs = appendJog(msgs, c, n)
			pending[c.Name] = ticks - float64(n)
		case Slider:
			n := int(math.Round(value * 16383))
			cc := 0xB0 | c.Channel
			msgs = append(msgs, cc, c.Number, byte(n>>7), cc, c.Number+32, byte(n&0x7F))
		default:
			msgs = append(msgs, 0x90|c.Channel, c.Number, 0x7F, 0x80|c.Channel, c.Number, 0)
		}
		if len(msgs) > maxPacketBytes {
			return fmt.Errorf("midi: action %d would exceed one MIDI packet (%d bytes)", i, maxPacketBytes)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(msgs) != 0 {
		if err := p.conn.Write(msgs); err != nil {
			return err
		}
	}
	// Fractional turns are carried forward only after an admitted send.
	for name, r := range pending {
		p.residue[name] = r
	}
	return nil
}

// Do sends the actions over MIDI alone, refusing the whole call with
// ErrNotCarried if any action has no control. It does not verify: MIDI has
// no reply. Read pushed state with Value or Watch, or use
// vdjscript.WithFastPath and Apply to verify over Network Control.
func (p *Port) Do(ctx context.Context, actions ...vdjscript.Action) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.allowed != nil {
		for _, a := range actions {
			if a.Err() != nil {
				return a.Err()
			}
			imps, err := vdjscript.Impacts(a.Script())
			if err != nil {
				return err
			}
			for _, i := range imps {
				if !p.allowed[i] {
					return fmt.Errorf("%w: %s", vdjscript.ErrImpact, i)
				}
			}
		}
	}
	for _, a := range actions {
		if a.Err() != nil {
			return a.Err()
		}
	}
	return p.send(ctx, actions)
}

var _ vdjscript.FastPath = (*Port)(nil)
var _ vdjscript.Doer = (*Port)(nil)

// Receive takes messages VirtualDJ sent (any number, back to back) and
// updates the outputs they belong to. Messages for other controls are
// ignored.
func (p *Port) Receive(msgs []byte, at time.Time) {
	for i := 0; i+2 < len(msgs); {
		st := msgs[i]
		if st&0x80 == 0 {
			i++
			continue
		}
		kind, ch, n, v := st&0xF0, st&0x0F, msgs[i+1], msgs[i+2]
		i += 3
		var value float64
		switch kind {
		case 0x90:
			if v > 0 {
				value = 1
			}
		case 0x80:
			kind = 0x90
		case 0xB0:
			value = float64(v) / 127
		default:
			continue
		}
		c, ok := p.outputs[address{kind, ch, n}]
		if !ok {
			continue
		}
		p.set(c.Name, Reading{Value: value, At: at})
	}
}

// Querier evaluates VDJScript queries in one round trip;
// *vdjscript.NetworkControl implements it.
type Querier interface {
	QueryMany(ctx context.Context, exprs ...string) ([]string, error)
}

// Seed reads the current value of every output (or only the named ones)
// over q, so Value and Watch know the state before VirtualDJ pushes its
// first change. A reading VirtualDJ pushes while Seed is querying is newer
// and is kept. Outputs whose query returns nothing or text that is not a
// value are left unset and named in the error.
func (p *Port) Seed(ctx context.Context, q Querier, names ...string) error {
	if q == nil {
		return errors.New("midi: Seed requires a querier")
	}
	var cs []Control
	if len(names) == 0 {
		for _, c := range p.outputs {
			cs = append(cs, c)
		}
		sort.Slice(cs, func(i, j int) bool { return cs[i].Name < cs[j].Name })
	} else {
		for _, n := range names {
			c, ok := p.byName[n]
			if !ok || (c.Kind != LED && c.Kind != Bar) {
				return fmt.Errorf("midi: %q is not an output", n)
			}
			cs = append(cs, c)
		}
	}
	exprs := make([]string, len(cs))
	for i, c := range cs {
		exprs[i] = c.Action
	}
	start := time.Now()
	vals, err := q.QueryMany(ctx, exprs...)
	if err != nil {
		return err
	}
	if len(vals) != len(cs) {
		return fmt.Errorf("midi: seed got %d values for %d outputs", len(vals), len(cs))
	}
	var bad []string
	for i, c := range cs {
		v, ok := parseOutput(c.Kind, vals[i])
		if !ok {
			bad = append(bad, c.Name)
			continue
		}
		p.set(c.Name, Reading{Value: v, At: start})
	}
	if len(bad) > 0 {
		return fmt.Errorf("midi: seed could not read %s", strings.Join(bad, ", "))
	}
	return nil
}

// parseOutput turns a query's text into an LED's 0 or 1 or a bar's 0 to 1.
func parseOutput(k Kind, s string) (float64, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	var v float64
	switch s {
	case "yes", "on", "true":
		v = 1
	case "no", "off", "false":
		v = 0
	default:
		f, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		v = f
		if strings.HasSuffix(s, "%") {
			v /= 100
		}
	}
	if k == LED {
		if v != 0 {
			return 1, true
		}
		return 0, true
	}
	return math.Max(0, math.Min(1, v)), true
}

func (p *Port) set(name string, r Reading) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if old, ok := p.readings[name]; ok && r.At.Before(old.At) {
		return
	}
	p.readings[name] = r
	for _, w := range p.watchers[name] {
		select {
		case w <- r:
		default: // a slow watcher misses readings rather than stalling input
		}
	}
}

// Value returns the latest pushed or seeded reading for an output, by
// name (such as "D2_LED_PLAY" or "D1_BAR_VU"). VirtualDJ pushes a value
// only when it changes, so a missing reading means none has arrived yet.
func (p *Port) Value(name string) (Reading, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	r, ok := p.readings[name]
	return r, ok
}

// Watch delivers each new reading of an output until stop is called. A
// reader that falls more than 64 readings behind misses the excess.
func (p *Port) Watch(name string) (readings <-chan Reading, stop func(), err error) {
	if c, ok := p.byName[name]; !ok || c.Kind != LED && c.Kind != Bar {
		return nil, nil, fmt.Errorf("midi: no output named %q", name)
	}
	ch := make(chan Reading, 64)
	p.mu.Lock()
	p.watchers[name] = append(p.watchers[name], ch)
	p.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			p.mu.Lock()
			defer p.mu.Unlock()
			ws := p.watchers[name]
			for i, w := range ws {
				if w == ch {
					p.watchers[name] = append(ws[:i], ws[i+1:]...)
					break
				}
			}
			close(ch)
		})
	}, nil
}
