package vdjscript

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// The forms below were validated live against VirtualDJ 2026 over Network
// Control; see VALIDATION.md and cmd/vdjvalidate.

func (d Deck) valid() bool { return d >= 1 && d <= 99 }

func (d Deck) prefix() string { return "deck " + strconv.Itoa(int(d)) + " " }

func (d Deck) action(script string, c *check) Action {
	if !d.valid() {
		return invalid("deck %d outside 1..99", int(d))
	}
	a := Action{script: d.prefix() + script}
	if c != nil {
		for i, r := range c.reads {
			c.reads[i] = d.prefix() + r
		}
		for i, r := range c.before {
			c.before[i] = d.prefix() + r
		}
		a.checks = []check{*c}
	}
	return a
}

// Play starts the deck. Verified by the play state.
func (d Deck) Play() Action {
	return d.action("play", &check{reads: []string{"play"}, ok: is(true), want: "playing"})
}

// Pause stops the deck. Verified by the play state.
func (d Deck) Pause() Action {
	return d.action("pause", &check{reads: []string{"play"}, ok: is(false), want: "paused"})
}

func (d Deck) slider(verb string, v float64) Action {
	arg, ok := fraction(v)
	if !ok {
		return invalid("%s %v outside 0..1", verb, v)
	}
	return d.action(verb+" "+arg, &check{reads: []string{verb}, ok: near(v, sliderTolerance), want: fmt.Sprintf("%s %.2f", verb, v)}).with(Gesture{Deck: d, Control: verb, Value: v})
}

// SetVolume moves the channel fader: 0 is silent, 1 is full.
func (d Deck) SetVolume(v float64) Action { return d.slider("volume", v) }

// SetGain sets the trim: 0.5 is unity.
func (d Deck) SetGain(v float64) Action { return d.slider("gain", v) }

// SetEQ sets one EQ band: 0.5 is flat, 0 is a full cut.
func (d Deck) SetEQ(band EQBand, v float64) Action {
	switch band {
	case Low, Mid, High:
		return d.slider("eq_"+string(band), v)
	}
	return invalid("EQ band %q is not low, mid or high", band)
}

// SetFilter sets the deck's colour filter: 0.5 is off, lower is low-pass,
// higher is high-pass.
func (d Deck) SetFilter(v float64) Action { return d.slider("filter", v) }

// SetStem sets one stem's level: 0.5 is the record's own balance, 0 is gone.
func (d Deck) SetStem(s Stem, v float64) Action {
	if !s.valid() {
		return invalid("unknown stem %q", s)
	}
	return d.slider("stem '"+string(s)+"'", v)
}

// MuteStem mutes or restores one stem without moving its level.
func (d Deck) MuteStem(s Stem, mute bool) Action {
	if !s.valid() {
		return invalid("unknown stem %q", s)
	}
	v := "mute_stem '" + string(s) + "'"
	return d.action(v+" "+onOff(mute), &check{reads: []string{v}, ok: is(mute), want: v + " " + onOff(mute)})
}

// ResetStems unmutes every stem and centres every stem level.
func (d Deck) ResetStems() Action {
	if !d.valid() {
		return invalid("deck %d outside 1..99", int(d))
	}
	var parts, reads []string
	for _, s := range Stems {
		parts = append(parts, fmt.Sprintf("mute_stem '%s' off", s), fmt.Sprintf("stem '%s' 50%%", s))
		reads = append(reads, fmt.Sprintf("mute_stem '%s'", s), fmt.Sprintf("stem '%s'", s))
	}
	return d.action(strings.Join(parts, " & "+d.prefix()), &check{reads: reads, want: "every stem unmuted at 0.50",
		ok: func(_, got []string) bool {
			for i := 0; i < len(got); i += 2 {
				m, ok := boolean(got[i])
				v, ok2 := num(got[i+1])
				if !ok || m || !ok2 || math.Abs(v-0.5) > sliderTolerance {
					return false
				}
			}
			return true
		}})
}

// SetTempo sets absolute playback speed as a percentage of the record's
// own tempo: 100 is original, 102 is 2% faster. Limited by the pitch
// range setting.
func (d Deck) SetTempo(percent float64) Action {
	if !finite(percent) || percent < 0 || percent > 200 {
		return invalid("tempo %v%% outside 0..200", percent)
	}
	return d.action("pitch "+strconv.FormatFloat(percent, 'f', -1, 64)+"%",
		&check{reads: []string{"get_pitch_value"}, ok: near(percent, 0.011), want: fmt.Sprintf("tempo %.2f%%", percent)}).with(Gesture{Deck: d, Control: "pitch", Value: percent})
}

// SetKey shifts the key by semitones from the record's own: 0 restores it.
func (d Deck) SetKey(semitones int) Action {
	if semitones < -12 || semitones > 12 {
		return invalid("key shift %d outside ±12", semitones)
	}
	return d.action("key "+strconv.Itoa(semitones),
		&check{reads: []string{"get_key_modifier"}, ok: near(float64(semitones), 0.01), want: fmt.Sprintf("key shift %d", semitones)})
}

// SetKeyLock keeps the key fixed while the tempo changes.
func (d Deck) SetKeyLock(on bool) Action {
	return d.action("key_lock "+onOff(on), &check{reads: []string{"key_lock"}, ok: is(on), want: "key_lock " + onOff(on)})
}

// MakeMaster makes the deck the tempo master that sync follows. VirtualDJ
// may move master on its own when masterdeck_auto is on.
func (d Deck) MakeMaster() Action {
	return d.action("masterdeck on", &check{reads: []string{"masterdeck"}, ok: is(true), want: "master deck"})
}

// Goto places the playhead on an absolute beat of the grid, including
// negative beats before the first downbeat. A signed goto in VirtualDJ is
// relative, so negative targets are anchored at beat 0 first. On a
// playing deck the read-back accepts up to one beat of travel.
func (d Deck) Goto(beat float64) Action {
	if !finite(beat) || math.Abs(beat) > 100000 {
		return invalid("goto beat %v", beat)
	}
	s := "goto " + strconv.FormatFloat(beat, 'f', -1, 64)
	if beat < 0 {
		s = "goto 0 & " + d.prefix() + s
	}
	return d.action(s, &check{reads: []string{"get_beatpos"}, want: fmt.Sprintf("beat %.2f", beat),
		ok: func(_, got []string) bool {
			v, ok := num(got[0])
			return ok && v >= beat-0.05 && v <= beat+1
		}})
}

// BeatJump moves the playhead by a signed number of beats.
func (d Deck) BeatJump(beats float64) Action {
	if !finite(beats) || beats == 0 || math.Abs(beats) > 1024 {
		return invalid("beatjump %v must be nonzero and within ±1024", beats)
	}
	s := strconv.FormatFloat(beats, 'f', -1, 64)
	if beats > 0 {
		s = "+" + s // unsigned beatjump does not move
	}
	return d.action("beatjump "+s, &check{before: []string{"get_beatpos"}, reads: []string{"get_beatpos"},
		want: "moved " + s + " beats", ok: func(before, got []string) bool {
			b, ok1 := num(before[0])
			a, ok2 := num(got[0])
			return ok1 && ok2 && a-b >= beats-0.05 && a-b <= beats+1
		}})
}

// Nudge shifts the playhead by a small signed time without changing the
// tempo, to correct phase by ear. Not verified: the move is smaller than
// read-back jitter on a playing deck.
func (d Deck) Nudge(by time.Duration) Action {
	m := ms(by).Milliseconds()
	if m == 0 || m < -500 || m > 500 {
		return invalid("nudge %v must be nonzero and within ±500ms", by)
	}
	return d.action(fmt.Sprintf("nudge %+dms", m), nil)
}

// Scratch jumps the playhead by a signed time. Verified on a paused deck:
// scratch +100ms moves it exactly 100 ms. It is one jump, not a hand
// movement; for scratching use Touch and Wheel.
func (d Deck) Scratch(by time.Duration) Action {
	m := ms(by).Milliseconds()
	if m == 0 || m < -4000 || m > 4000 {
		return invalid("scratch %v must be nonzero and within ±4s", by)
	}
	return d.action(fmt.Sprintf("scratch %+dms", m), nil)
}

// WheelUnitsPerMS is how many touchwheel units move the record by one
// millisecond over Network Control, measured on VirtualDJ 2026 (about
// 0.023 ms per unit; 10000 units moved a paused deck 226 to 249 ms).
const WheelUnitsPerMS = 1 / 0.023

// Touch puts a hand on the platter (on) or lifts it (off). While touched a
// playing record stops and follows Wheel; lifted, it plays on from where
// the hand left it. Verified on a playing deck.
func (d Deck) Touch(on bool) Action {
	return d.action("touchwheel_touch "+onOff(on), nil)
}

// Wheel turns the platter by a signed amount of record time, as a hand
// does while scratching: forward plays that much of the record, back
// rewinds it. On a touched deck the record follows exactly; untouched,
// it bends a playing record or moves a paused one. Over Network Control
// each call takes about 12 ms, so a gesture plays as audible steps; over
// MIDI (midi.Port) the same gesture is sent as a smooth jog stream.
// Verified on paused and playing decks.
func (d Deck) Wheel(by time.Duration) Action {
	ms := float64(by) / float64(time.Millisecond)
	if ms == 0 || ms < -2000 || ms > 2000 {
		return invalid("wheel %v must be nonzero and within ±2s", by)
	}
	units := int(math.Round(ms * WheelUnitsPerMS))
	return d.action(fmt.Sprintf("touchwheel %+d", units), nil).with(Gesture{Deck: d, Control: "wheel", Value: ms})
}

// Backspin spins the record back over a number of beats. The deck keeps
// playing afterwards. Not verified.
func (d Deck) Backspin(beats int) Action {
	if beats < 1 || beats > 32 {
		return invalid("backspin %d beats outside 1..32", beats)
	}
	return d.action(fmt.Sprintf("backspin %dbt", beats), nil)
}

// SetLoop loops the given beats. Which beats depends on VirtualDJ's
// loopBackMode setting, which SetLoopDirection sets: LoopForward loops the
// beats from the playhead on, LoopBack (VirtualDJ's default) the beats
// just played, jumping the playhead back. Verified by the loop state and
// length, which read the same either way, so set the direction first.
func (d Deck) SetLoop(beats float64) Action {
	if !finite(beats) || beats < 1.0/32 || beats > 128 {
		return invalid("loop %v beats outside 1/32..128", beats)
	}
	return d.action("loop "+strconv.FormatFloat(beats, 'f', -1, 64), &check{reads: []string{"loop", "get_loop"},
		want: fmt.Sprintf("looping %v beats", beats), ok: func(_, got []string) bool {
			on, ok := boolean(got[0])
			n, ok2 := num(got[1])
			return ok && on && ok2 && math.Abs(n-beats) < 0.01
		}})
}

// LoopDirection is which way SetLoop (and loop buttons) take their beats
// from the playhead: VirtualDJ's loopBackMode setting.
type LoopDirection string

const (
	// LoopForward loops the beats from the playhead on (loopBackMode no).
	// Time the call on the beat the loop should start.
	LoopForward LoopDirection = "no"
	// LoopBack loops the beats just played, ending at the playhead, and
	// jumps back to their start (loopBackMode yes, VirtualDJ's default).
	LoopBack LoopDirection = "yes"
	// LoopSmart lets VirtualDJ choose (loopBackMode smart).
	LoopSmart LoopDirection = "smart"
)

// SetLoopDirection sets which way loops run, for every deck. It is a
// setting, so it persists until changed; set it before a set rather than
// per loop. Verified by reading the setting back.
func SetLoopDirection(dir LoopDirection) Action {
	switch dir {
	case LoopForward, LoopBack, LoopSmart:
	default:
		return invalid("loop direction %q is not LoopForward, LoopBack or LoopSmart", string(dir))
	}
	return Action{script: "setting 'loopBackMode' " + string(dir), checks: []check{{
		reads: []string{"setting 'loopBackMode'"}, want: "loopBackMode " + string(dir),
		ok: func(_, got []string) bool {
			v := strings.TrimSpace(got[0])
			if b, ok := boolean(v); ok && dir != LoopSmart {
				return b == (dir == LoopBack)
			}
			return v == string(dir)
		},
	}}}
}

// ExitLoop leaves the active loop; the record plays on.
func (d Deck) ExitLoop() Action {
	return d.action("loop_exit", &check{reads: []string{"loop"}, ok: is(false), want: "not looping"})
}

func (d Deck) loopScale(verb string, factor float64) Action {
	return d.action(verb, &check{before: []string{"get_loop"}, reads: []string{"get_loop"},
		want: verb, ok: func(before, got []string) bool {
			b, ok1 := num(before[0])
			a, ok2 := num(got[0])
			return ok1 && ok2 && math.Abs(a-b*factor) < 0.01
		}})
}

// HalveLoop halves the loop length.
func (d Deck) HalveLoop() Action { return d.loopScale("loop_half", 0.5) }

// MoveLoop shifts the active loop by a signed number of beats, keeping its
// length. Not verified.
func (d Deck) MoveLoop(beats float64) Action {
	if !finite(beats) || beats == 0 || math.Abs(beats) > 1024 {
		return invalid("loop move %v must be nonzero and within ±1024", beats)
	}
	return d.action("loop_move "+strconv.FormatFloat(beats, 'f', -1, 64), nil)
}

// DoubleLoop doubles the loop length.
func (d Deck) DoubleLoop() Action { return d.loopScale("loop_double", 2) }

// Reloop re-enters the most recent loop.
func (d Deck) Reloop() Action {
	return d.action("reloop", &check{reads: []string{"loop"}, ok: is(true), want: "looping"})
}

func cueSlot(slot int) bool { return slot >= 1 && slot <= 99 }

// SetHotCue stores hot cue slot at a time in the record. Verified by the
// cue's position.
func (d Deck) SetHotCue(slot int, at time.Duration) Action {
	if !cueSlot(slot) || at < 0 {
		return invalid("hot cue %d at %v", slot, at)
	}
	m := ms(at).Milliseconds()
	return d.action(fmt.Sprintf("set_cue %d %dms", slot, m), &check{reads: []string{fmt.Sprintf("cue_pos %d mseconly", slot)},
		ok: near(float64(m), 2), want: fmt.Sprintf("cue %d at %dms", slot, m)})
}

// NameHotCue labels a hot cue. Names cannot contain quotes or backslashes.
func (d Deck) NameHotCue(slot int, name string) Action {
	q, ok := quote(name)
	if !cueSlot(slot) || !ok {
		return invalid("hot cue %d name", slot)
	}
	return d.action(fmt.Sprintf("cue_name %d %s", slot, q), &check{reads: []string{fmt.Sprintf("cue_name %d", slot)},
		want: "cue name " + name, ok: func(_, got []string) bool { return got[0] == name }})
}

// DeleteHotCue clears a hot cue slot.
func (d Deck) DeleteHotCue(slot int) Action {
	if !cueSlot(slot) {
		return invalid("hot cue slot %d outside 1..99", slot)
	}
	return d.action(fmt.Sprintf("delete_cue %d", slot), &check{reads: []string{fmt.Sprintf("has_cue %d", slot)},
		ok: is(false), want: fmt.Sprintf("cue %d empty", slot)})
}

// JumpToHotCue moves the playhead to a hot cue without changing play
// state. Use it with Play in one Do for a cue-play drop. (The hot_cue verb
// re-sets the cue over Network Control, so it is not used.)
func (d Deck) JumpToHotCue(slot int) Action {
	if !cueSlot(slot) {
		return invalid("hot cue slot %d outside 1..99", slot)
	}
	return d.action(fmt.Sprintf("goto_cue %d", slot), &check{
		reads: []string{"get_time 'elapsed' 1000", fmt.Sprintf("cue_pos %d mseconly", slot)},
		want:  fmt.Sprintf("at cue %d", slot), ok: func(_, got []string) bool {
			at, ok1 := num(got[0])
			cue, ok2 := num(got[1])
			return ok1 && ok2 && at >= cue-5 && at <= cue+1000
		}})
}

// SelectEffect puts an effect in slot 1..3. Verified by the slot's name.
func (d Deck) SelectEffect(slot int, fx Effect) Action {
	q, ok := quote(strings.ToLower(string(fx)))
	if slot < 1 || slot > 3 || !ok {
		return invalid("effect slot %d %q", slot, fx)
	}
	return d.action(fmt.Sprintf("effect_select %d %s", slot, q), &check{reads: []string{fmt.Sprintf("get_effect_name %d", slot)},
		want: fmt.Sprintf("slot %d holds %s", slot, fx), ok: func(_, got []string) bool { return strings.EqualFold(got[0], string(fx)) }})
}

// SetEffect switches an effect slot on or off.
func (d Deck) SetEffect(slot int, on bool) Action {
	if slot < 1 || slot > 3 {
		return invalid("effect slot %d outside 1..3", slot)
	}
	v := fmt.Sprintf("effect_active %d", slot)
	return d.action(v+" "+onOff(on), &check{reads: []string{v}, ok: is(on), want: v + " " + onOff(on)})
}

// SetEffectSlider sets a slider of the effect in a slot: 0..1. Slider
// numbers and meanings are plugin-specific; read them with EffectLayout.
func (d Deck) SetEffectSlider(slot, slider int, v float64) Action {
	if slot < 1 || slot > 3 || slider < 1 || slider > 16 {
		return invalid("effect slot %d slider %d", slot, slider)
	}
	return d.slider(fmt.Sprintf("effect_slider %d %d", slot, slider), v)
}

// EffectsOff switches every effect slot off.
func (d Deck) EffectsOff() Action {
	return d.action("effect_disable_all", &check{reads: []string{"effect_active 1", "effect_active 2", "effect_active 3"},
		want: "no active effects", ok: func(_, got []string) bool {
			for _, g := range got {
				if on, ok := boolean(g); !ok || on {
					return false
				}
			}
			return true
		}})
}

// Load loads a file path or a VirtualDJ URL such as netsearch://td<id> for
// a TIDAL track. Streaming loads take seconds, so the read-back waits up to
// 15s for the deck to report the new path.
func (d Deck) Load(path string) Action {
	if strings.TrimSpace(path) == "" || strings.ContainsAny(path, "\"`") || strings.ContainsFunc(path, isControl) {
		return invalid("load path is empty or contains quotes or control characters")
	}
	return d.action(`load "`+path+`"`, &check{reads: []string{"loaded", "get_filepath"}, timeout: 15 * time.Second,
		want: "loaded " + path, ok: func(_, got []string) bool {
			on, ok := boolean(got[0])
			return ok && on && (got[1] == path || strings.HasSuffix(got[1], strings.TrimPrefix(path, "netsearch://")))
		}})
}

// Unload empties the deck. UndoLoad brings the track back at the same beat.
func (d Deck) Unload() Action {
	return d.action("unload", &check{reads: []string{"loaded"}, ok: is(false), want: "empty deck"})
}

// UndoLoad reverts the deck's last load, unload, CloneFrom or move,
// restoring the previous track and position. Not verified: the previous
// track is not known in advance.
func (d Deck) UndoLoad() Action { return d.action("undo_load", nil) }

// CloneFrom loads src's track onto this deck at the same position, for
// doubles and beat juggling. Verified by the file path.
func (d Deck) CloneFrom(src Deck) Action {
	if !src.valid() || src == d {
		return invalid("clone deck %d from deck %d", int(d), int(src))
	}
	a := d.action("clone_from_deck "+strconv.Itoa(int(src)), nil)
	if a.err == nil {
		a.checks = []check{{reads: []string{d.prefix() + "get_filepath", src.prefix() + "get_filepath"},
			want: fmt.Sprintf("deck %d's track", int(src)),
			ok:   func(_, got []string) bool { return got[0] != "" && got[0] == got[1] }}}
	}
	return a
}

// SwapDecks exchanges two decks' tracks and positions. Repeating it swaps
// them back. Verified by both decks' file paths.
func SwapDecks(a, b Deck) Action {
	if !a.valid() || !b.valid() || a == b {
		return invalid("swap decks %d and %d", int(a), int(b))
	}
	pa, pb := a.prefix()+"get_filepath", b.prefix()+"get_filepath"
	return Action{script: fmt.Sprintf("swap_decks %d %d", int(a), int(b)), checks: []check{{
		before: []string{pa, pb}, reads: []string{pa, pb}, want: fmt.Sprintf("decks %d and %d swapped", int(a), int(b)),
		ok: func(before, got []string) bool { return got[0] == before[1] && got[1] == before[0] },
	}}}
}

// SetGainDB sets the trim in decibels: 0 is unity. Not verified: the
// slider position for a given dB depends on the gain curve.
func (d Deck) SetGainDB(db float64) Action {
	if !finite(db) || db < -24 || db > 24 {
		return invalid("gain %v dB outside ±24", db)
	}
	return d.action("set_gain "+strconv.FormatFloat(db, 'f', -1, 64), nil)
}
