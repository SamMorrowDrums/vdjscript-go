// Package midi drives VirtualDJ over MIDI, as a virtual controller.
//
// VirtualDJ applies a MIDI control within a millisecond of receiving it,
// where a Network Control action takes about 12 ms (both measured on
// VirtualDJ 2026 by polling the read-back), so MIDI suits the
// time-critical live controls: faders, EQ, filter, stems, tempo, play,
// pause, loops, stem mutes and the crossfader, all with 14-bit sliders.
// VirtualDJ also pushes state back as it changes (play and loop LEDs, a
// beat flash, stem mutes, VU meters, levels, position), which Port.Value
// and Port.Watch expose.
//
// A Port works three ways:
//
//   - MIDI only: port.Do(ctx, actions...) sends the gestures that the root
//     package's builders record, and returns ErrNotCarried, sending
//     nothing, for anything else.
//   - Network Control only: don't use this package.
//   - Both: vdjscript.NewNetworkControl(url, token,
//     vdjscript.WithFastPath(port)). Every call whose actions the port
//     carries goes over MIDI; everything else, and every Apply read-back,
//     goes over Network Control. Callers write the same
//     vdjscript.Deck(2).SetEQ(vdjscript.Low, 0) either way.
//
// Both *Port and *vdjscript.NetworkControl satisfy vdjscript.Doer.
//
// VirtualDJ learns the controls from a device definition and a mapping,
// generated from Layout (WriteFiles, Install; copies are in virtualdj/).
// It only looks for MIDI ports when it starts, and does not reattach a
// port that disappears, so use a port that outlives your program, such as
// a macOS IAC Driver bus, and start VirtualDJ after it exists.
package midi

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/SamMorrowDrums/vdjscript-go"
)

// Kind is how VirtualDJ reads or writes a control.
type Kind int

const (
	// Slider is a 14-bit control-change pair: MSB on Number, LSB on
	// Number+32. Soft takeover is off, so it always moves the deck.
	Slider Kind = iota
	// Button is a note: note on with velocity 127 presses it.
	Button
	// LED is an output: VirtualDJ sends note on (127) when the mapped
	// query turns true and note off when it turns false.
	LED
	// Bar is an output: VirtualDJ sends the mapped query's value, 0 to 1,
	// as a 7-bit control change whenever it changes.
	Bar
	// Jog is a relative wheel: each control change turns it by value-64
	// ticks (so 0x41 is one tick forward and 0x3F one back), JogFull
	// ticks to a rotation.
	Jog
)

// JogFull is how many ticks the definition declares for one rotation of
// the platter. Fine ticks keep a scratch smooth at 1 kHz.
const JogFull = 4096

func (k Kind) String() string {
	return [...]string{"slider", "button", "led", "bar", "jog"}[k]
}

// Control is one element of the virtual controller.
type Control struct {
	Name    string // element name in the definition and the mapping
	Kind    Kind
	Channel byte // MIDI channel, 0 to 15
	Number  byte // CC for sliders (the MSB) and bars, note for buttons and LEDs
	// Action is the VDJScript VirtualDJ runs for an input, or evaluates
	// for an output. A button's Action is exactly the Script of the
	// builder it stands for, such as vdjscript.Deck(2).BeatJump(4), so an
	// action built that way is carried by pressing the button.
	Action string

	gesture vdjscript.Gesture // the slider move a slider carries; Value unused
}

// Decks 1 to 4 send on channels 0 to 3 and the mixer on 15. VirtualDJ
// answers on 4 to 7 and 14, so on a single loopback bus (such as one IAC
// bus) its outputs never trigger an input.
const (
	// Decks is how many decks Layout covers.
	Decks    = 4
	mixerIn  = 15
	mixerOut = 14
)

func deckIn(d int) byte  { return byte(d - 1) }
func deckOut(d int) byte { return byte(d + 3) }

var stems = []vdjscript.Stem{vdjscript.Vocal, vdjscript.Instru, vdjscript.Bass, vdjscript.Kick, vdjscript.HiHat}

// Button sets of the default layout. Other sizes go over Network Control.
var (
	LoopSizes = []float64{0.25, 0.5, 1, 2, 4, 8, 16, 32}
	JumpBeats = []float64{1, 2, 4, 8, 16, 32}      // each forward and back
	MoveBeats = []float64{1, 4}                    // loop moves, each way
	NudgesMS  = []int{5, 10, 20, 50}               // each way
	Backspins = []int{1, 2, 4}                     // beats
	HotCues   = 8                                  // goto_cue 1..8, never set
	Effects   = 3                                  // effect slots
	FXSliders = 2                                  // sliders per effect slot
	NamedFX   = []vdjscript.Effect{vdjscript.Echo} // effect_active 'name' on/off
)

// Layout returns the default virtual controller, chosen from what a live
// set times to the beat.
//
// Each deck has a jog wheel for scratching (touchwheel, with touch on and
// off buttons), 14-bit sliders for volume, gain, filter, the three EQ
// bands, the five stem levels, tempo and the first FXSliders sliders of
// each effect slot. Its buttons are play, pause, loop exit, loop double
// and half, each of LoopSizes, beat jumps and loop moves each way, nudges,
// backspins, jumps to hot cues 1 to HotCues (goto_cue: never writes a
// cue), each effect slot on and off, each of NamedFX on and off, and each
// stem's mute on and off. Its outputs are LEDs for play, loaded, stems
// ready, audible, loop, each stem mute and each effect slot, and bars for
// the beat flash, the position in the bar, the VU meter, song position,
// tempo and each stem's level. The mixer has crossfader and master volume
// sliders and a master VU bar. Nothing touches the microphone, recording
// or broadcasting.
func Layout() []Control {
	var cs []Control
	for d := 1; d <= Decks; d++ {
		in, out := deckIn(d), deckOut(d)
		prefix := fmt.Sprintf("deck %d ", d)
		dk := vdjscript.Deck(d)
		name := func(s string) string { return fmt.Sprintf("D%d_%s", d, s) }
		slider := func(n byte, nm, verb, action string) {
			cs = append(cs, Control{Name: name(nm), Kind: Slider, Channel: in, Number: n,
				Action: prefix + action, gesture: vdjscript.Gesture{Deck: dk, Control: verb}})
		}
		note := byte(0x00)
		button := func(nm string, a vdjscript.Action) {
			if a.Err() != nil {
				panic(a.Err())
			}
			cs = append(cs, Control{Name: name(nm), Kind: Button, Channel: in, Number: note, Action: a.Script()})
			note++
		}
		output := func(k Kind, n byte, nm, query string) {
			cs = append(cs, Control{Name: name(nm), Kind: k, Channel: out, Number: n, Action: prefix + query})
		}

		slider(0x00, "VOLUME", "volume", "volume")
		slider(0x01, "GAIN", "gain", "gain")
		slider(0x02, "FILTER", "filter", "filter")
		slider(0x03, "EQ_LOW", "eq_low", "eq_low")
		slider(0x04, "EQ_MID", "eq_mid", "eq_mid")
		slider(0x05, "EQ_HIGH", "eq_high", "eq_high")
		slider(0x06, "TEMPO", "pitch", "pitch_slider")
		for i, s := range stems {
			v := "stem '" + string(s) + "'"
			slider(0x07+byte(i), "STEM_"+upper(s), v, v)
		}
		n := byte(0x0C)
		for fx := 1; fx <= Effects; fx++ {
			for sl := 1; sl <= FXSliders; sl++ {
				v := fmt.Sprintf("effect_slider %d %d", fx, sl)
				slider(n, fmt.Sprintf("FX%d_SLIDER%d", fx, sl), v, v)
				n++
			}
		}

		cs = append(cs, Control{Name: name("JOG"), Kind: Jog, Channel: in, Number: 0x40,
			Action: prefix + "touchwheel", gesture: vdjscript.Gesture{Deck: dk, Control: "wheel"}})

		button("TOUCH_ON", dk.Touch(true))
		button("TOUCH_OFF", dk.Touch(false))
		button("PLAY", dk.Play())
		button("PAUSE", dk.Pause())
		button("LOOP_EXIT", dk.ExitLoop())
		button("LOOP_DOUBLE", dk.DoubleLoop())
		button("LOOP_HALF", dk.HalveLoop())
		for _, b := range LoopSizes {
			button("LOOP_"+beatName(b), dk.SetLoop(b))
		}
		for _, b := range JumpBeats {
			button("JUMP_FWD_"+beatName(b), dk.BeatJump(b))
			button("JUMP_BACK_"+beatName(b), dk.BeatJump(-b))
		}
		for _, b := range MoveBeats {
			button("LOOP_MOVE_FWD_"+beatName(b), dk.MoveLoop(b))
			button("LOOP_MOVE_BACK_"+beatName(b), dk.MoveLoop(-b))
		}
		for _, m := range NudgesMS {
			button(fmt.Sprintf("NUDGE_FWD_%dMS", m), dk.Nudge(time.Duration(m)*time.Millisecond))
			button(fmt.Sprintf("NUDGE_BACK_%dMS", m), dk.Nudge(-time.Duration(m)*time.Millisecond))
		}
		for _, b := range Backspins {
			button(fmt.Sprintf("BACKSPIN_%d", b), dk.Backspin(b))
		}
		for c := 1; c <= HotCues; c++ {
			button(fmt.Sprintf("GOTO_CUE_%d", c), dk.JumpToHotCue(c))
		}
		for fx := 1; fx <= Effects; fx++ {
			button(fmt.Sprintf("FX%d_ON", fx), dk.SetEffect(fx, true))
			button(fmt.Sprintf("FX%d_OFF", fx), dk.SetEffect(fx, false))
		}
		for _, fx := range NamedFX {
			e := strings.ToUpper(string(fx))
			button(e+"_ON", dk.Run(vdjscript.VerbEffectActive, vdjscript.Str(string(fx)), vdjscript.Switch(true)))
			button(e+"_OFF", dk.Run(vdjscript.VerbEffectActive, vdjscript.Str(string(fx)), vdjscript.Switch(false)))
		}
		for _, s := range stems {
			button("MUTE_"+upper(s)+"_ON", dk.MuteStem(s, true))
			button("MUTE_"+upper(s)+"_OFF", dk.MuteStem(s, false))
		}

		output(LED, 0x00, "LED_PLAY", "play")
		output(LED, 0x01, "LED_LOADED", "loaded")
		output(LED, 0x02, "LED_STEMS_READY", "has_stems 'ready'")
		output(LED, 0x03, "LED_AUDIBLE", "is_audible")
		output(LED, 0x04, "LED_LOOP", "loop")
		for i, s := range stems {
			output(LED, 0x08+byte(i), "LED_MUTE_"+upper(s), "mute_stem '"+string(s)+"'")
		}
		for fx := 1; fx <= Effects; fx++ {
			output(LED, 0x10+byte(fx-1), fmt.Sprintf("LED_FX%d", fx), fmt.Sprintf("effect_active %d", fx))
		}
		output(Bar, 0x00, "BAR_BEAT", "get_beat")
		output(Bar, 0x01, "BAR_BEAT_BAR", "get_beat_bar")
		output(Bar, 0x02, "BAR_VU", "get_vu_meter")
		output(Bar, 0x03, "BAR_POSITION", "get_position")
		output(Bar, 0x04, "BAR_TEMPO", "pitch_slider")
		for i, s := range stems {
			output(Bar, 0x08+byte(i), "BAR_LEVEL_"+upper(s), "get_level '"+string(s)+"'")
		}
	}
	mix := func(n byte, nm, verb string) {
		cs = append(cs, Control{Name: "MIX_" + nm, Kind: Slider, Channel: mixerIn, Number: n,
			Action: verb, gesture: vdjscript.Gesture{Control: verb}})
	}
	mix(0x00, "CROSSFADER", "crossfader")
	mix(0x01, "MASTER_VOLUME", "master_volume")
	cs = append(cs,
		Control{Name: "MIX_BAR_VU", Kind: Bar, Channel: mixerOut, Number: 0x00, Action: "get_vu_meter"},
		Control{Name: "MIX_NETWORK_CONTROL_RESTART", Kind: Button, Channel: mixerIn, Number: 0x00, Action: NetworkControlRestart},
		Control{Name: "MIX_LED_NETWORK_CONTROL", Kind: LED, Channel: mixerOut, Number: 0x00, Action: "deck master effect_active 'Network Control'"},
	)
	return cs
}

func beatName(b float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(b, 'f', -1, 64), ".", "_")
}

func upper(s vdjscript.Stem) string { return strings.ToUpper(string(s)) }

// Validate reports duplicate names or MIDI addresses, which VirtualDJ
// would silently resolve to one control, and out-of-range addresses.
func Validate(cs []Control) error {
	names := map[string]bool{}
	addrs := map[string]string{}
	for _, c := range cs {
		if c.Name == "" || names[c.Name] {
			return fmt.Errorf("midi: empty or duplicate control name %q", c.Name)
		}
		names[c.Name] = true
		if c.Channel > 15 || c.Number > 0x7F || c.Kind == Slider && c.Number > 31 || strings.TrimSpace(c.Action) == "" {
			return fmt.Errorf("midi: %s: invalid address or empty action", c.Name)
		}
		var as []string
		switch c.Kind {
		case Slider:
			as = []string{cc(c.Channel, c.Number), cc(c.Channel, c.Number+32)}
		case Bar, Jog:
			as = []string{cc(c.Channel, c.Number)}
		default:
			as = []string{fmt.Sprintf("note %d/%#02x", c.Channel, c.Number)}
		}
		for _, a := range as {
			if prev, ok := addrs[a]; ok {
				return fmt.Errorf("midi: %s and %s share %s", prev, c.Name, a)
			}
			addrs[a] = c.Name
		}
	}
	return nil
}

func cc(ch, n byte) string { return fmt.Sprintf("cc %d/%#02x", ch, n) }
