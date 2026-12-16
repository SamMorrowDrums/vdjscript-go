package vdjscript

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DeckState is one consistent snapshot of a deck, read in a single round
// trip so every field describes the same moment.
type DeckState struct {
	Loaded               bool
	Path, Title, Artist  string
	Playing              bool
	BPM                  float64 // current tempo, after pitch
	Tempo                float64 // percent of the record's own tempo
	Key                  string  // current musical key, e.g. "F#m"
	KeyShift             int     // semitones from the record's key
	KeyLock              bool
	Beat                 float64 // grid position; negative before beat 0
	Elapsed, Remaining   time.Duration
	Length               time.Duration
	Volume, Gain, Filter float64
	EQ                   map[EQBand]float64
	Master, Sync         bool
	Looping              bool
	LoopBeats            float64 // active loop, or the size the next loop uses
	Stems                map[Stem]StemState
}

// StemState is one stem's mixer state. Level is measured before the
// channel fader, so it reads on a deck at volume 0.
type StemState struct {
	Value float64 // stem slider, 0..1
	Muted bool
	Level float64 // instantaneous pre-fader level, 0..1
}

type field struct {
	expr string
	set  func(*DeckState, string) bool
}

func str(p func(*DeckState) *string) func(*DeckState, string) bool {
	return func(s *DeckState, v string) bool { *p(s) = v; return true }
}

func flag(p func(*DeckState) *bool) func(*DeckState, string) bool {
	return func(s *DeckState, v string) bool { b, ok := boolean(v); *p(s) = b; return ok }
}

func float(p func(*DeckState) *float64) func(*DeckState, string) bool {
	return func(s *DeckState, v string) bool { f, ok := num(v); *p(s) = f; return ok }
}

func millis(p func(*DeckState) *time.Duration) func(*DeckState, string) bool {
	return func(s *DeckState, v string) bool {
		f, ok := num(v)
		*p(s) = time.Duration(f * float64(time.Millisecond))
		return ok && f >= 0
	}
}

var stateFields = func() []field {
	fs := []field{
		{"loaded", flag(func(s *DeckState) *bool { return &s.Loaded })},
		{"get_filepath", str(func(s *DeckState) *string { return &s.Path })},
		{"get_title", str(func(s *DeckState) *string { return &s.Title })},
		{"get_artist", str(func(s *DeckState) *string { return &s.Artist })},
		{"play", flag(func(s *DeckState) *bool { return &s.Playing })},
		{"get_bpm", float(func(s *DeckState) *float64 { return &s.BPM })},
		{"get_pitch_value", float(func(s *DeckState) *float64 { return &s.Tempo })},
		{"get_key", str(func(s *DeckState) *string { return &s.Key })},
		{"get_key_modifier", func(s *DeckState, v string) bool {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			s.KeyShift = n
			return err == nil
		}},
		{"key_lock", flag(func(s *DeckState) *bool { return &s.KeyLock })},
		{"get_beatpos", float(func(s *DeckState) *float64 { return &s.Beat })},
		{"get_time 'elapsed' 1000", millis(func(s *DeckState) *time.Duration { return &s.Elapsed })},
		{"get_time 'remain' 1000", millis(func(s *DeckState) *time.Duration { return &s.Remaining })},
		{"get_time 'total' 1000", millis(func(s *DeckState) *time.Duration { return &s.Length })},
		{"volume", float(func(s *DeckState) *float64 { return &s.Volume })},
		{"gain", float(func(s *DeckState) *float64 { return &s.Gain })},
		{"filter", float(func(s *DeckState) *float64 { return &s.Filter })},
		{"masterdeck", flag(func(s *DeckState) *bool { return &s.Master })},
		{"sync", flag(func(s *DeckState) *bool { return &s.Sync })},
		{"loop", flag(func(s *DeckState) *bool { return &s.Looping })},
		{"get_loop", float(func(s *DeckState) *float64 { return &s.LoopBeats })},
	}
	for _, b := range EQBands {
		b := b
		fs = append(fs, field{"eq_" + string(b), func(s *DeckState, v string) bool {
			f, ok := num(v)
			s.EQ[b] = f
			return ok
		}})
	}
	for _, st := range Stems {
		st := st
		q := "'" + string(st) + "'"
		fs = append(fs,
			field{"stem " + q, func(s *DeckState, v string) bool {
				f, ok := num(v)
				x := s.Stems[st]
				x.Value = f
				s.Stems[st] = x
				return ok
			}},
			field{"mute_stem " + q, func(s *DeckState, v string) bool {
				b, ok := boolean(v)
				x := s.Stems[st]
				x.Muted = b
				s.Stems[st] = x
				return ok
			}},
			field{"get_level " + q, func(s *DeckState, v string) bool {
				f, ok := num(v)
				x := s.Stems[st]
				x.Level = f
				s.Stems[st] = x
				return ok
			}})
	}
	return fs
}()

// emptyWhenUnloaded are fields VirtualDJ leaves empty on an empty deck.
var emptyWhenUnloaded = map[string]bool{"get_filepath": true, "get_title": true, "get_artist": true, "get_key": true}

// State reads the whole deck in one round trip.
func (c *NetworkControl) State(ctx context.Context, d Deck) (DeckState, error) {
	if !d.valid() {
		return DeckState{}, fmt.Errorf("vdjscript: deck %d outside 1..99", int(d))
	}
	exprs := make([]string, len(stateFields))
	for i, f := range stateFields {
		exprs[i] = d.prefix() + f.expr
	}
	vals, err := c.QueryMany(ctx, exprs...)
	if err != nil {
		return DeckState{}, err
	}
	s := DeckState{EQ: map[EQBand]float64{}, Stems: map[Stem]StemState{}}
	var bad []string
	for i, f := range stateFields {
		if vals[i] == "" && (emptyWhenUnloaded[f.expr] || !s.Loaded) {
			continue
		}
		if !f.set(&s, vals[i]) {
			bad = append(bad, f.expr)
		}
	}
	if len(bad) > 0 {
		return s, fmt.Errorf("vdjscript: deck %d: unreadable %s", int(d), strings.Join(bad, ", "))
	}
	return s, nil
}

// HotCue reads a hot cue's position; ok is false for an empty slot.
func (c *NetworkControl) HotCue(ctx context.Context, d Deck, slot int) (at time.Duration, ok bool, err error) {
	if !d.valid() || !cueSlot(slot) {
		return 0, false, fmt.Errorf("vdjscript: deck %d hot cue %d", int(d), slot)
	}
	v, err := c.Query(ctx, fmt.Sprintf("%scue_pos %d mseconly", d.prefix(), slot))
	if HasCode(err, CodeNoValue) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	f, good := num(v)
	if !good {
		return 0, false, fmt.Errorf("vdjscript: hot cue %d position %q", slot, v)
	}
	return time.Duration(f * float64(time.Millisecond)), true, nil
}

// HotCues reads which of slots 1..n hold a cue, in one round trip.
func (c *NetworkControl) HotCues(ctx context.Context, d Deck, n int) ([]bool, error) {
	if !d.valid() || n < 1 || n > 99 {
		return nil, fmt.Errorf("vdjscript: deck %d hot cues 1..%d", int(d), n)
	}
	exprs := make([]string, n)
	for i := range exprs {
		exprs[i] = fmt.Sprintf("%shas_cue %d", d.prefix(), i+1)
	}
	vals, err := c.QueryMany(ctx, exprs...)
	if err != nil {
		return nil, err
	}
	out := make([]bool, n)
	for i, v := range vals {
		b, ok := boolean(v)
		if !ok {
			return nil, fmt.Errorf("vdjscript: has_cue %d read %q", i+1, v)
		}
		out[i] = b
	}
	return out, nil
}

// EffectLayout describes the controls of the effect in a slot.
type EffectLayout struct {
	Name    string
	Sliders []string
	Buttons []string
	Active  bool
}

// EffectLayout reads an effect slot's name, slider and button names in
// one round trip, so SetEffectSlider can be addressed by name.
func (c *NetworkControl) EffectLayout(ctx context.Context, d Deck, slot int) (EffectLayout, error) {
	if !d.valid() || slot < 1 || slot > 3 {
		return EffectLayout{}, fmt.Errorf("vdjscript: deck %d effect slot %d", int(d), slot)
	}
	p := d.prefix()
	exprs := []string{
		fmt.Sprintf("%sget_effect_name %d", p, slot), fmt.Sprintf("%seffect_active %d", p, slot),
		fmt.Sprintf("%sget_effect_slider_count %d", p, slot), fmt.Sprintf("%sget_effect_button_count %d", p, slot),
	}
	const maxControls = 8
	for i := 1; i <= maxControls; i++ {
		exprs = append(exprs, fmt.Sprintf("%sget_effect_slider_name %d %d", p, slot, i))
	}
	for i := 1; i <= maxControls; i++ {
		exprs = append(exprs, fmt.Sprintf("%sget_effect_button_name %d %d", p, slot, i))
	}
	v, err := c.QueryMany(ctx, exprs...)
	if err != nil {
		return EffectLayout{}, err
	}
	if v[0] == "" || strings.EqualFold(v[0], "none") {
		return EffectLayout{}, nil
	}
	l := EffectLayout{Name: v[0]}
	l.Active, _ = boolean(v[1])
	ns, err1 := strconv.Atoi(v[2])
	nb, err2 := strconv.Atoi(v[3])
	if err1 != nil || err2 != nil || ns < 0 || nb < 0 || ns > maxControls || nb > maxControls {
		return l, fmt.Errorf("vdjscript: effect %q layout counts %q, %q", v[0], v[2], v[3])
	}
	l.Sliders = append([]string(nil), v[4:4+ns]...)
	l.Buttons = append([]string(nil), v[4+maxControls:4+maxControls+nb]...)
	return l, nil
}

// Mixer controls are global: they affect what the audience hears.

// SetCrossfader moves the crossfader: 0 is fully left, 1 fully right.
func SetCrossfader(v float64) Action { return global("crossfader", v) }

// SetMasterVolume sets the master output level.
func SetMasterVolume(v float64) Action { return global("master_volume", v) }

func global(verb string, v float64) Action {
	arg, ok := fraction(v)
	if !ok {
		return invalid("%s %v outside 0..1", verb, v)
	}
	return Action{script: verb + " " + arg, checks: []check{{reads: []string{verb}, ok: near(v, sliderTolerance), want: fmt.Sprintf("%s %.2f", verb, v)}}}.with(Gesture{Control: verb, Value: v})
}

// MixerState is the global mixer.
type MixerState struct {
	Crossfader, MasterVolume float64
	MasterLevel              float64 // instantaneous master output level
}

// Mixer reads the global mixer in one round trip.
func (c *NetworkControl) Mixer(ctx context.Context) (MixerState, error) {
	v, err := c.QueryMany(ctx, "crossfader", "master_volume", "get_vu_meter")
	if err != nil {
		return MixerState{}, err
	}
	var m MixerState
	var ok [3]bool
	m.Crossfader, ok[0] = num(v[0])
	m.MasterVolume, ok[1] = num(v[1])
	m.MasterLevel, ok[2] = num(v[2])
	if !ok[0] || !ok[1] || !ok[2] {
		return m, fmt.Errorf("vdjscript: mixer read %q", v)
	}
	return m, nil
}
