package scratch

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	vdjscript "github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/midi"
)

var t0 = time.Date(2026, 12, 16, 22, 0, 0, 0, time.UTC)

// fake is a manual clock and a recording Doer. Each Do takes cost.
type fake struct {
	now    time.Time
	cost   time.Duration
	calls  []call
	failAt int // fail the nth Do (1-based), 0 never
	cancel func()
	stopAt time.Time // cancel once the clock passes this
}

type call struct {
	at      time.Time
	actions []vdjscript.Action
}

func (f *fake) Do(ctx context.Context, actions ...vdjscript.Action) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.calls = append(f.calls, call{f.now, actions})
	f.now = f.now.Add(f.cost)
	if f.failAt == len(f.calls) {
		return errors.New("boom")
	}
	return nil
}

func (f *fake) sleep(ctx context.Context, d time.Duration) error {
	if d > 0 {
		f.now = f.now.Add(d)
	}
	if f.cancel != nil && !f.stopAt.IsZero() && !f.now.Before(f.stopAt) {
		f.cancel()
	}
	return ctx.Err()
}

func (f *fake) player(gate *Gate) *Player {
	return &Player{Doer: f, Deck: 3, Gate: gate, now: func() time.Time { return f.now }, sleep: f.sleep}
}

// replay integrates the wheel turns and tracks touch and fader.
type state struct {
	at      time.Time
	pos     float64 // ms
	touched bool
	volume  float64
}

func (f *fake) replay() []state {
	var out []state
	s := state{volume: -1}
	for _, c := range f.calls {
		for _, a := range c.actions {
			if g, ok := a.Gesture(); ok {
				switch g.Control {
				case "wheel":
					s.pos += g.Value
				case "volume":
					s.volume = g.Value
				}
				continue
			}
			switch {
			case strings.HasSuffix(a.Script(), "touchwheel_touch on"):
				s.touched = true
			case strings.HasSuffix(a.Script(), "touchwheel_touch off"):
				s.touched = false
			}
		}
		s.at = c.at
		out = append(out, s)
	}
	return out
}

// curve is the score's expected position at local time t.
func curve(tl Timeline, beat float64, score []Stroke, t time.Time) (float64, bool) {
	var pos float64
	b := beat
	for _, s := range score {
		a, e := tl.TimeOf(b), tl.TimeOf(b+s.Beats)
		if t.Before(e) {
			frac := math.Max(0, float64(t.Sub(a))/float64(e.Sub(a)))
			return pos + s.position(frac), s.open(frac)
		}
		pos += s.position(1)
		b += s.Beats
	}
	return pos, true
}

func TestPlayFollowsCurve(t *testing.T) {
	tl := Tempo{Start: t0, BPM: 120}
	for _, cost := range []time.Duration{0, 12 * time.Millisecond} {
		for _, name := range Names() {
			score, err := Pattern(name, 300, 2)
			if err != nil {
				t.Fatal(err)
			}
			f := &fake{now: t0, cost: cost}
			p := f.player(&Gate{Open: 0.8, Closed: 0})
			if err := p.Play(context.Background(), tl, 4, score); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			states := f.replay()
			if first := f.calls[0]; !first.at.Equal(tl.TimeOf(4)) {
				t.Errorf("%s: first touch at %v, want beat 4 at %v", name, first.at, tl.TimeOf(4))
			}
			for _, s := range states[1 : len(states)-1] {
				// Each sample lands on the curve as it was when sent.
				want, _ := curve(tl, 4, score, s.at)
				if math.Abs(s.pos-want) > minMove+1e-9 {
					t.Fatalf("%s cost %v: at %v pos %.3f, want %.3f", name, cost, s.at.Sub(t0), s.pos, want)
				}
				if !s.touched {
					t.Fatalf("%s: platter released mid-score", name)
				}
			}
			end := states[len(states)-1]
			if math.Abs(end.pos-Travel(score)) > 1e-5 || end.touched || end.volume != 0.8 {
				t.Errorf("%s: end %+v, want pos %v, released, fader open", name, end, Travel(score))
			}
			if cost == 0 && end.at.Before(tl.TimeOf(6)) {
				t.Errorf("%s: ended at %v, before beat 6", name, end.at)
			}
		}
	}
}

func TestCutsLandOnTime(t *testing.T) {
	tl := Tempo{Start: t0, BPM: 120} // 500 ms a beat
	score := []Stroke{{Beats: 1, MS: 200, Cuts: []Cut{{0.25, 0.5}}}}
	f := &fake{now: t0}
	p := f.player(&Gate{Open: 1, Closed: 0})
	p.Step = 40 * time.Millisecond
	if err := p.Play(context.Background(), tl, 0, score); err != nil {
		t.Fatal(err)
	}
	var got []time.Duration
	for _, c := range f.calls {
		for _, a := range c.actions {
			if g, ok := a.Gesture(); ok && g.Control == "volume" {
				got = append(got, c.at.Sub(t0))
			}
		}
	}
	want := []time.Duration{0, 125 * time.Millisecond, 250 * time.Millisecond}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("fader moves at %v, want %v", got, want)
	}
}

func TestLeadsShiftJogAndFader(t *testing.T) {
	tl := Tempo{Start: t0, BPM: 120} // 500 ms a beat
	score := []Stroke{{Beats: 1, MS: 200, Cuts: []Cut{{0.25, 0.5}}}}
	f := &fake{now: t0.Add(-time.Second)}
	p := f.player(&Gate{Open: 1, Closed: 0})
	p.Step = 5 * time.Millisecond
	p.JogLead = 20 * time.Millisecond
	p.FaderLead = -20 * time.Millisecond
	if err := p.Play(context.Background(), tl, 0, score); err != nil {
		t.Fatal(err)
	}
	if got := f.calls[0].at.Sub(t0); got != -20*time.Millisecond {
		t.Errorf("first touch at %v, want -20ms", got)
	}
	var fader []time.Duration
	for _, c := range f.calls {
		for _, a := range c.actions {
			if g, ok := a.Gesture(); ok && g.Control == "volume" {
				fader = append(fader, c.at.Sub(t0))
			}
		}
	}
	if want := []time.Duration{-20 * time.Millisecond, 145 * time.Millisecond, 270 * time.Millisecond}; !reflect.DeepEqual(fader, want) {
		t.Errorf("fader moves at %v, want %v", fader, want)
	}
	states := f.replay()
	for _, s := range states[1 : len(states)-1] {
		want, _ := curve(tl, 0, score, s.at.Add(p.JogLead))
		if math.Abs(s.pos-want) > minMove+1e-9 {
			t.Fatalf("at %v pos %.3f, want %.3f (20 ms ahead)", s.at.Sub(t0), s.pos, want)
		}
	}
	end := states[len(states)-1]
	if end.at.Sub(t0) < 520*time.Millisecond || end.touched || math.Abs(end.pos-200) > 1e-5 {
		t.Errorf("end %+v at %v, want released at 520ms or later at 200 ms of record", end, end.at.Sub(t0))
	}
}

func TestLeadBounds(t *testing.T) {
	score, _ := Pattern("baby", 300, 1)
	for _, l := range []time.Duration{MaxLead + 1, -MaxLead - 1} {
		f := &fake{now: t0}
		p := f.player(nil)
		p.FaderLead = l
		if err := p.Play(context.Background(), Tempo{Start: t0, BPM: 120}, 0, score); err == nil || len(f.calls) > 0 {
			t.Errorf("lead %v: err %v, %d calls; want an error and no calls", l, err, len(f.calls))
		}
	}
}

func TestNoGateNoFader(t *testing.T) {
	score, _ := Pattern("transformer", 200, 1)
	f := &fake{now: t0}
	if err := f.player(nil).Play(context.Background(), Tempo{Start: t0, BPM: 100}, 0, score); err != nil {
		t.Fatal(err)
	}
	for _, c := range f.calls {
		for _, a := range c.actions {
			if strings.Contains(a.Script(), "volume") {
				t.Fatalf("fader moved without a gate: %q", a.Script())
			}
		}
	}
}

var errJogTransport = errors.New("test: MIDI jog write failed")

type enduranceWire struct {
	now               *time.Time
	touchOn, touchOff byte
	ticks, fader      int
	touched, failJog  bool
}

func (w *enduranceWire) Close() error { return nil }

func (w *enduranceWire) Write(msgs []byte) error {
	*w.now = w.now.Add(2 * time.Millisecond)
	for i := 0; i < len(msgs); i += 3 {
		if w.failJog && msgs[i] == 0xB2 && msgs[i+1] == 0x40 {
			w.failJog = false
			return errJogTransport
		}
	}
	for i := 0; i < len(msgs); i += 3 {
		status, key, value := msgs[i], msgs[i+1], msgs[i+2]
		switch {
		case status == 0xB2 && key == 0x40:
			w.ticks += int(value) - 0x40
		case status == 0xB2 && key == 0:
			w.fader = int(value)
		case status == 0x92 && key == w.touchOn:
			w.touched = true
		case status == 0x92 && key == w.touchOff:
			w.touched = false
		}
	}
	return nil
}

func TestFourHourMIDIScratchSequence(t *testing.T) {
	const repeats = 4 * 60
	const deck = vdjscript.Deck(3)
	const tickMS = 1800.0 / midi.JogFull
	f := &fake{now: t0.Add(-time.Second)}
	w := &enduranceWire{now: &f.now}
	for _, c := range midi.Layout() {
		switch c.Action {
		case deck.Touch(true).Script():
			w.touchOn = c.Number
		case deck.Touch(false).Script():
			w.touchOff = c.Number
		}
	}
	port, err := midi.New(w)
	if err != nil {
		t.Fatal(err)
	}
	p := f.player(&Gate{Open: 1})
	p.Doer = port
	p.Step = 2 * time.Millisecond
	p.JogLead, p.FaderLead = 20*time.Millisecond, -20*time.Millisecond
	tl := Tempo{Start: t0, BPM: 120}
	score := []Stroke{
		{Beats: 0.5, MS: 120.37, Cuts: []Cut{{0, 0.4}}},
		{Beats: 0.5, MS: -52.81},
	}
	var travel float64
	for i := 0; i <= repeats; i++ {
		fail := i%17 == 0
		w.failJog = fail
		if err := p.Play(context.Background(), tl, float64(i*120), score); fail {
			if !errors.Is(err, errJogTransport) {
				t.Fatalf("minute %d: want failed jog, got %v", i, err)
			}
		} else {
			if err != nil {
				t.Fatalf("minute %d: %v", i, err)
			}
			travel += Travel(score)
		}
		if w.touched || w.fader != 127 {
			t.Fatalf("minute %d: platter touched=%t, fader=%d, want released and open", i, w.touched, w.fader)
		}
		if got := float64(w.ticks) * tickMS; math.Abs(got-travel) > tickMS/2+0.001 {
			t.Fatalf("minute %d: travel %.3f ms, want %.3f ms within half a jog tick", i, got, travel)
		}
	}
	if f.now.Sub(t0) < 4*time.Hour {
		t.Fatal("sequence didn't reach four simulated hours")
	}
}

func TestReleaseOnCancel(t *testing.T) {
	score, _ := Pattern("baby", 300, 4)
	ctx, cancel := context.WithCancel(context.Background())
	f := &fake{now: t0, cancel: cancel, stopAt: t0.Add(700 * time.Millisecond)}
	err := f.player(&Gate{Open: 0.5}).Play(ctx, Tempo{Start: t0, BPM: 120}, 0, score)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err %v, want canceled", err)
	}
	end := f.replay()[len(f.calls)-1]
	if end.touched || end.volume != 0.5 {
		t.Errorf("after cancel %+v, want released and fader open", end)
	}
}

func TestReleaseOnError(t *testing.T) {
	score, _ := Pattern("chirp", 300, 2)
	f := &fake{now: t0, failAt: 5}
	err := f.player(&Gate{Open: 1}).Play(context.Background(), Tempo{Start: t0, BPM: 120}, 0, score)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err %v, want boom", err)
	}
	if len(f.calls) != 6 {
		t.Fatalf("%d calls, want the failing one and a release", len(f.calls))
	}
	if end := f.replay()[5]; end.touched || end.volume != 1 {
		t.Errorf("after error %+v, want released and fader open", end)
	}
}

func TestCancelBeforeStartTouchesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f := &fake{now: t0}
	score, _ := Pattern("baby", 100, 1)
	if err := f.player(nil).Play(ctx, Tempo{Start: t0, BPM: 120}, 8, score); !errors.Is(err, context.Canceled) {
		t.Fatalf("err %v", err)
	}
	if len(f.calls) != 0 {
		t.Errorf("sent %d calls before the start", len(f.calls))
	}
}

func TestHoldAndCue(t *testing.T) {
	f := &fake{now: t0}
	p := f.player(nil)
	p.Hold = true
	p.Cue = []vdjscript.Action{vdjscript.Deck(3).JumpToHotCue(2)}
	score := []Stroke{{Beats: 1, MS: 100}}
	if err := p.Play(context.Background(), Tempo{Start: t0, BPM: 120}, 0, score); err != nil {
		t.Fatal(err)
	}
	first := f.calls[0].actions
	if len(first) != 2 || !strings.HasSuffix(first[0].Script(), "touchwheel_touch on") || first[1].Script() != vdjscript.Deck(3).JumpToHotCue(2).Script() {
		t.Errorf("first call %q, want touch then cue", scripts(first))
	}
	if end := f.replay()[len(f.calls)-1]; !end.touched || math.Abs(end.pos-100) > 1e-5 {
		t.Errorf("held end %+v", end)
	}
}

func TestLongTurnsSplit(t *testing.T) {
	f := &fake{now: t0}
	p := f.player(nil)
	p.Step = time.Second
	score := []Stroke{{Beats: 1, MS: 5000}}
	if err := p.Play(context.Background(), Tempo{Start: t0, BPM: 60}, 0, score); err != nil {
		t.Fatal(err)
	}
	for _, c := range f.calls {
		for _, a := range c.actions {
			if a.Err() != nil {
				t.Fatal(a.Err())
			}
		}
	}
	if end := f.replay()[len(f.calls)-1]; math.Abs(end.pos-5000) > 1e-5 {
		t.Errorf("end pos %v", end.pos)
	}
}

func TestValidate(t *testing.T) {
	bad := [][]Stroke{
		nil,
		{{Beats: 0, MS: 1}},
		{{Beats: 1, MS: math.NaN()}},
		{{Beats: 1, MS: 1, Ease: "wobble"}},
		{{Beats: 1, MS: 1, Cuts: []Cut{{0.5, 0.4}}}},
		{{Beats: 1, MS: 1, Cuts: []Cut{{0.2, 0.6}, {0.5, 0.8}}}},
	}
	for _, s := range bad {
		if Validate(s) == nil {
			t.Errorf("Validate(%+v) = nil", s)
		}
	}
	if err := (&Player{Doer: &fake{}, Deck: 3}).Play(context.Background(), Tempo{Start: t0}, 0, []Stroke{{Beats: 1, MS: 1}}); err == nil {
		t.Error("zero-BPM timeline accepted")
	}
}

func TestPatterns(t *testing.T) {
	want := []string{"baby", "chirp", "crab", "flare", "forward", "orbit", "scribble", "stab", "tear", "transformer", "twiddle"}
	if got := Names(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Names() = %v", got)
	}
	for _, n := range want {
		s, err := Pattern(n, 250, 2)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(Travel(s)) > 1e-9 || math.Abs(Beats(s)-2) > 1e-9 {
			t.Errorf("%s: travel %v beats %v, want 0 and 2", n, Travel(s), Beats(s))
		}
	}
	if _, err := Pattern("wobble", 250, 2); err == nil {
		t.Error("unknown pattern accepted")
	}
}

func TestScoreJSON(t *testing.T) {
	in := `[{"beats":0.5,"ms":200,"ease":"out"},{"beats":0.5,"ms":-200,"ease":"inout","cuts":[{"from":0,"to":1}]}]`
	var score []Stroke
	if err := json.Unmarshal([]byte(in), &score); err != nil {
		t.Fatal(err)
	}
	if want, _ := Pattern("forward", 200, 1); !reflect.DeepEqual(score, want) {
		t.Errorf("decoded %+v, want forward %+v", score, want)
	}
}

func scripts(as []vdjscript.Action) []string {
	var s []string
	for _, a := range as {
		s = append(s, a.Script())
	}
	return s
}

func TestComboAndBuild(t *testing.T) {
	c, err := Combo([]Step{{Pattern: "baby", MS: 200, Beats: 1, Repeat: 4}, {Pattern: "crab", MS: 200, Beats: 2}})
	if err != nil || len(c) != 10 || Beats(c) != 6 || math.Abs(Travel(c)) > 1e-9 {
		t.Fatalf("combo: %d strokes, %v beats, travel %v, err %v", len(c), Beats(c), Travel(c), err)
	}
	if _, err := Combo([]Step{{Pattern: "crab", MS: 200, Beats: 1}, {Pattern: "nope", MS: 200, Beats: 1}}); err == nil || !strings.Contains(err.Error(), "step 1") {
		t.Fatalf("bad step error %v", err)
	}
	b, err := Build([]string{"baby", "chirp", "orbit", "transformer"}, 200, 4)
	if err != nil {
		t.Fatal(err)
	}
	// 4-beat cells x1, 2 x2, 1 x4, 0.5 x8: four bars, each stroke pair halving.
	if Beats(b) != 16 || len(b) != 2+4+8+16 || b[0].Beats != 2 || b[len(b)-1].Beats != 0.25 {
		t.Fatalf("build: %v beats, %d strokes, first %v last %v", Beats(b), len(b), b[0].Beats, b[len(b)-1].Beats)
	}
	if err := ValidateAtTempo(b, 128); err != nil {
		t.Fatalf("build at 128 BPM: %v", err)
	}
}
