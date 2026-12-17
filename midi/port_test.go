package midi

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/vdjtest"
)

type wire struct {
	writes [][]byte
	err    error
}

func (w *wire) Write(b []byte) error {
	if w.err != nil {
		return w.err
	}
	w.writes = append(w.writes, append([]byte(nil), b...))
	return nil
}
func (w *wire) Close() error { return nil }

func newPort(t *testing.T, opts ...Option) (*Port, *wire) {
	t.Helper()
	w := &wire{}
	p, err := New(w, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return p, w
}

func TestLayoutIsValid(t *testing.T) {
	if err := Validate(Layout()); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejectsSharedLSB(t *testing.T) {
	cs := []Control{
		{Name: "A", Kind: Slider, Number: 0x01, Action: "volume"},
		{Name: "B", Kind: Bar, Number: 0x21, Action: "get_vu_meter"},
	}
	if err := Validate(cs); err == nil {
		t.Fatal("slider LSB and bar on the same CC were accepted")
	}
}

func TestSliderSendsFourteenBits(t *testing.T) {
	p, w := newPort(t)
	if err := p.Do(context.Background(), vdjscript.Deck(2).SetVolume(0.5)); err != nil {
		t.Fatal(err)
	}
	// 0.5 * 16383 = 8191.5, rounded to 8192 = MSB 64, LSB 0, on channel 1.
	want := []byte{0xB1, 0x00, 64, 0xB1, 0x20, 0}
	if len(w.writes) != 1 || !bytes.Equal(w.writes[0], want) {
		t.Fatalf("got % x, want % x", w.writes, want)
	}
}

func TestTempoUsesPitchRange(t *testing.T) {
	for _, c := range []struct {
		rng, pct float64
		want     int
	}{
		{50, 100, 8192},  // centre
		{50, 150, 16383}, // top of ±50%
		{8, 104, 12287},  // 0.75 of 16383
	} {
		p, w := newPort(t, WithPitchRange(c.rng))
		if err := p.Do(context.Background(), vdjscript.Deck(1).SetTempo(c.pct)); err != nil {
			t.Fatalf("%v%% at ±%v: %v", c.pct, c.rng, err)
		}
		m := w.writes[0]
		if got := int(m[2])<<7 | int(m[5]); got != c.want || m[1] != 0x06 {
			t.Errorf("%v%% at ±%v: cc %#x value %d, want %d", c.pct, c.rng, m[1], got, c.want)
		}
	}
	p, w := newPort(t, WithPitchRange(8))
	if err := p.Do(context.Background(), vdjscript.Deck(1).SetTempo(110)); !errors.Is(err, ErrNotCarried) || len(w.writes) != 0 {
		t.Fatalf("tempo beyond the range: %v, %d writes", err, len(w.writes))
	}
}

func TestButtonsMatchBuilders(t *testing.T) {
	p, w := newPort(t)
	actions := []vdjscript.Action{vdjscript.Deck(1).Pause(), vdjscript.Deck(2).Play()}
	if err := p.Do(context.Background(), actions...); err != nil {
		t.Fatal(err)
	}
	if len(w.writes) != 1 || len(w.writes[0]) != 12 {
		t.Fatalf("cut pair not one write of two presses: % x", w.writes)
	}
	m := w.writes[0]
	if m[0] != 0x90 || m[2] != 0x7F || m[3] != 0x80 || m[6] != 0x91 || m[1] != p.byName["D1_PAUSE"].Number || m[7] != p.byName["D2_PLAY"].Number {
		t.Fatalf("got % x", m)
	}
	for _, a := range []vdjscript.Action{
		vdjscript.Deck(3).BeatJump(-8), vdjscript.Deck(3).SetLoop(0.5), vdjscript.Deck(4).MuteStem(vdjscript.Kick, true),
		vdjscript.Deck(1).JumpToHotCue(3), vdjscript.Deck(2).SetEffect(2, false), vdjscript.Deck(1).Touch(true),
		vdjscript.Deck(2).Nudge(-20 * time.Millisecond), vdjscript.Deck(3).MoveLoop(4), vdjscript.Deck(1).Backspin(2),
	} {
		if !p.Carries([]vdjscript.Action{a}) {
			t.Errorf("%q not carried", a.Script())
		}
	}
	w.writes = nil
	if err := p.Send([]vdjscript.Action{RestartNetworkControl}); err != nil {
		t.Fatal(err)
	}
	if len(w.writes) != 1 || w.writes[0][0] != 0x9F || w.writes[0][1] != 0x00 {
		t.Fatalf("network control restart: % x, want a press of mixer note 0", w.writes)
	}
}

func TestDoSendsNothingUnlessAllCarried(t *testing.T) {
	p, w := newPort(t)
	err := p.Do(context.Background(), vdjscript.Deck(1).SetVolume(1), vdjscript.Deck(1).BeatJump(3))
	if !errors.Is(err, ErrNotCarried) || len(w.writes) != 0 {
		t.Fatalf("got %v and %d writes", err, len(w.writes))
	}
	if p.Carries([]vdjscript.Action{vdjscript.Deck(1).SetVolume(2)}) {
		t.Fatal("invalid action carried")
	}
}

func TestImpactGuard(t *testing.T) {
	p, w := newPort(t, WithImpacts(vdjscript.DeckImpact))
	if err := p.Do(context.Background(), vdjscript.SetCrossfader(0.2)); !errors.Is(err, vdjscript.ErrImpact) || len(w.writes) != 0 {
		t.Fatalf("mixer action passed a deck-only guard: %v", err)
	}
}

func TestJogCarriesResidue(t *testing.T) {
	p, w := newPort(t, WithTickMS(1))
	for i := 0; i < 4; i++ {
		if err := p.Do(context.Background(), vdjscript.Deck(3).Wheel(250*time.Microsecond)); err != nil {
			t.Fatal(err)
		}
	}
	if len(w.writes) != 1 || !bytes.Equal(w.writes[0], []byte{0xB2, 0x40, 0x41}) {
		t.Fatalf("four quarter ticks: % x", w.writes)
	}
	w.writes = nil
	if err := p.Do(context.Background(), vdjscript.Deck(3).Wheel(-100*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, m := range w.writes {
		for i := 0; i < len(m); i += 3 {
			total += int(m[i+2]) - 0x40
		}
	}
	if total != -100 {
		t.Fatalf("ticks sum to %d, want -100", total)
	}
}

func TestJogWriteFailurePreservesResidue(t *testing.T) {
	p, w := newPort(t, WithTickMS(1))
	d := vdjscript.Deck(3)
	ctx := context.Background()
	if err := p.Do(ctx, d.Wheel(400*time.Microsecond)); err != nil {
		t.Fatal(err)
	}
	sendErr := errors.New("MIDI disconnected")
	w.err = sendErr
	step := d.Wheel(300 * time.Microsecond)
	if err := p.Do(ctx, step); !errors.Is(err, sendErr) {
		t.Fatalf("failed jog = %v, want %v", err, sendErr)
	}
	w.err = nil
	if err := p.Do(ctx, step); err != nil {
		t.Fatal(err)
	}
	if len(w.writes) != 1 || !bytes.Equal(w.writes[0], []byte{0xB2, 0x40, 0x41}) {
		t.Fatalf("jog after failure: % x, want one positive tick", w.writes)
	}
}

func TestConcurrentJogSendsKeepFractionalTravel(t *testing.T) {
	p, w := newPort(t, WithTickMS(1))
	const turns = 100
	var wg sync.WaitGroup
	for i := 1; i <= Decks; i++ {
		d := vdjscript.Deck(i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := d.Wheel(250 * time.Microsecond)
			for j := 0; j < turns; j++ {
				if err := p.Do(context.Background(), a); err != nil {
					t.Errorf("deck %d: %v", d, err)
					return
				}
			}
		}()
	}
	wg.Wait()
	var ticks [Decks]int
	for _, msg := range w.writes {
		ticks[msg[0]&0x0F] += int(msg[2]) - 0x40
	}
	for i, got := range ticks {
		if got != turns/4 {
			t.Errorf("deck %d: moved %d ticks, want %d", i+1, got, turns/4)
		}
	}
}

func TestJogRejectsInvalidCalibrationAndOversizePackets(t *testing.T) {
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := New(&wire{}, WithTickMS(v)); err == nil {
			t.Errorf("accepted %v ms per tick", v)
		}
	}
	d := vdjscript.Deck(3)
	p, w := newPort(t, WithTickMS(0.001))
	if err := p.Do(context.Background(), d.Wheel(2*time.Second)); !errors.Is(err, ErrNotCarried) {
		t.Errorf("oversize jog = %v, want ErrNotCarried", err)
	}
	step := d.Wheel(time.Second)
	if !p.Carries([]vdjscript.Action{step}) {
		t.Fatal("one jog should fit")
	}
	if err := p.Do(context.Background(), step, step); err == nil || len(w.writes) != 0 {
		t.Fatalf("oversize batch: err %v, writes %d, want error without sending", err, len(w.writes))
	}
}

func TestReceiveTracksOutputs(t *testing.T) {
	p, _ := newPort(t)
	ch, stop, err := p.Watch("D2_LED_PLAY")
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	at := time.Unix(100, 0)
	led, bar := p.byName["D2_LED_PLAY"], p.byName["D2_BAR_VU"]
	p.Receive([]byte{0x90 | led.Channel, led.Number, 0x7F, 0xB0 | bar.Channel, bar.Number, 127, 0x90 | 0, 0x7F, 0x7F}, at)
	if r := <-ch; r.Value != 1 || !r.At.Equal(at) {
		t.Fatalf("watch got %+v", r)
	}
	if r, ok := p.Value("D2_BAR_VU"); !ok || r.Value != 1 {
		t.Fatalf("bar %+v %v", r, ok)
	}
	p.Receive([]byte{0x90 | led.Channel, led.Number, 0}, at) // note on, velocity 0: off
	if r, _ := p.Value("D2_LED_PLAY"); r.Value != 0 {
		t.Fatal("velocity 0 did not turn the LED off")
	}
	if _, _, err := p.Watch("D2_PLAY"); err == nil {
		t.Fatal("watched an input")
	}
}

func TestFastPathRoutesCarriedCalls(t *testing.T) {
	s := vdjtest.NewServer()
	defer s.Close()
	p, w := newPort(t)
	c, err := vdjscript.NewNetworkControl(s.URL, s.Token, vdjscript.WithFastPath(p))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := c.Do(ctx, vdjscript.Deck(1).SetEQ(vdjscript.Low, 0)); err != nil {
		t.Fatal(err)
	}
	if len(w.writes) != 1 || len(s.Executed()) != 0 {
		t.Fatalf("carried call: %d MIDI writes, HTTP %v", len(w.writes), s.Executed())
	}
	if err := c.Do(ctx, vdjscript.Deck(1).SetEQ(vdjscript.Low, 0), vdjscript.Deck(1).BeatJump(3)); err != nil {
		t.Fatal(err)
	}
	if len(w.writes) != 1 || len(s.Executed()) != 1 {
		t.Fatalf("mixed call must go whole over HTTP: %d MIDI writes, HTTP %v", len(w.writes), s.Executed())
	}
	if err := c.WithoutFastPath().Do(ctx, vdjscript.Deck(1).SetVolume(0.2)); err != nil || len(w.writes) != 1 {
		t.Fatalf("WithoutFastPath used MIDI: %v", err)
	}
}

func TestCheckedInFilesMatchLayout(t *testing.T) {
	dir := t.TempDir()
	if err := WriteFiles(dir, DefaultDriverName, Layout()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{DefinitionFile, MappingFile} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		golden := filepath.Join("virtualdj", name)
		if os.Getenv("UPDATE_GOLDEN") != "" {
			if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(golden, got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatalf("%v (run UPDATE_GOLDEN=1 go test ./midi)", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is stale; run UPDATE_GOLDEN=1 go test ./midi", golden)
		}
	}
}

func TestDefinitionDeclaresFourteenBitSliders(t *testing.T) {
	def, err := Definition("bus", Layout())
	if err != nil {
		t.Fatal(err)
	}
	s := string(def)
	for _, want := range []string{
		`<slider cc="0x20" ccmsb="0x00" ghost="false" channel="0" name="D1_VOLUME" />`,
		`<jog cc="0x40" zero="0x40" full="4096" channel="2" name="D3_JOG" />`,
		`macdrivername="bus"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("definition lacks %s", want)
		}
	}
	m, _ := Mapping(Layout())
	if !strings.Contains(string(m), `<map value="D1_TEMPO" action="deck 1 pitch_slider" />`) {
		t.Error("mapping lacks tempo")
	}
	for _, banned := range []string{"mic", "record", "broadcast"} {
		if strings.Contains(string(m), `action="`+banned) || strings.Contains(string(m), " "+banned+" ") {
			t.Errorf("mapping touches %s", banned)
		}
	}
}

type querier struct {
	answer func(expr string) string
	during func() // runs while the query is in flight
}

func (q querier) QueryMany(ctx context.Context, exprs ...string) ([]string, error) {
	if q.during != nil {
		q.during()
	}
	out := make([]string, len(exprs))
	for i, e := range exprs {
		out[i] = q.answer(e)
	}
	return out, nil
}

func TestSeedReadsOutputsOverHTTP(t *testing.T) {
	p, _ := newPort(t)
	led, vu := p.byName["D2_LED_PLAY"], p.byName["D1_BAR_VU"]
	q := querier{
		answer: func(e string) string {
			switch e {
			case led.Action:
				return "yes"
			case vu.Action:
				return "1.7" // clamped
			case p.byName["D3_BAR_TEMPO"].Action:
				return "50%"
			case p.byName["D1_LED_PLAY"].Action:
				return "" // failed inside the batch
			}
			return "no"
		},
		// VirtualDJ pushes D2's VU while the query runs: the push is newer.
		during: func() {
			b := p.byName["D2_BAR_VU"]
			p.Receive([]byte{0xB0 | b.Channel, b.Number, 127}, time.Now().Add(time.Millisecond))
		},
	}
	err := p.Seed(context.Background(), q)
	if err == nil || !strings.Contains(err.Error(), "D1_LED_PLAY") {
		t.Fatalf("err %v, want D1_LED_PLAY unreadable", err)
	}
	for name, want := range map[string]float64{"D2_LED_PLAY": 1, "D1_BAR_VU": 1, "D3_BAR_TEMPO": 0.5, "D4_LED_PLAY": 0, "D2_BAR_VU": 1} {
		if r, ok := p.Value(name); !ok || r.Value != want {
			t.Errorf("%s = %+v %v, want %v", name, r, ok, want)
		}
	}
	if _, ok := p.Value("D1_LED_PLAY"); ok {
		t.Error("unreadable output was set")
	}
	if err := p.Seed(context.Background(), q, "D1_VOLUME"); err == nil {
		t.Error("seeded an input")
	}
	if err := p.Seed(context.Background(), q, "D2_LED_PLAY"); err != nil {
		t.Errorf("named seed: %v", err)
	}
}

func TestFeedbackDoesNotRegressOnLateDelivery(t *testing.T) {
	p, _ := newPort(t)
	led := p.byName["D2_LED_PLAY"]
	at := time.Now()
	p.Receive([]byte{0x90 | led.Channel, led.Number, 0x7F}, at)
	p.Receive([]byte{0x80 | led.Channel, led.Number, 0}, at.Add(-time.Millisecond))
	if r, ok := p.Value(led.Name); !ok || r.Value != 1 || !r.At.Equal(at) {
		t.Fatalf("late delivery replaced current reading: %+v, present %t", r, ok)
	}
}
