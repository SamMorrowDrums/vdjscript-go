# VDJScript for Go

Fast, typed, verified control of [VirtualDJ](https://www.virtualdj.com/) from
Go, through the
[Network Control plugin](https://www.virtualdj.com/wiki/NetworkControlPlugin).
Standard library only.

```sh
go get github.com/SamMorrowDrums/vdjscript-go
```

Network Control requires VirtualDJ 2023 or newer, a Pro licence, and the
plugin installed and enabled. Prefer loopback; HTTP does not encrypt the
bearer token.

## Quick start

```go
c, err := vdjscript.NewNetworkControl("http://127.0.0.1:8080", os.Getenv("VDJ_NETWORK_CONTROL_TOKEN"))
if err != nil {
	log.Fatal(err)
}
ctx := context.Background()
deck := vdjscript.Deck(2)

// Park on the downbeat before bar 1, cut the bass, and start, in one
// round trip, then confirm every change by read-back.
err = c.Apply(ctx,
	deck.Goto(-16),
	deck.SetStem(vdjscript.Bass, 0),
	deck.Play(),
)
var ve *vdjscript.VerifyError
if errors.As(err, &ve) {
	log.Printf("%s did not take effect: read %q", ve.Script, ve.Got)
}

state, err := c.State(ctx, deck) // 39 fields in one round trip
fmt.Println(state.Title, state.BPM, state.Beat, state.Stems[vdjscript.Vocal].Level)
```

## Design

- **Typed vocabulary.** `Deck`, `Stem` (`Vocal`, `Instru`, `Bass`, `Kick`,
  `HiHat`), `EQBand` (`Low`, `Mid`, `High`) and `Effect` (`Echo`, `Reverb`,
  ...) are typed constants, listed on
  [pkg.go.dev](https://pkg.go.dev/github.com/SamMorrowDrums/vdjscript-go).
  Sliders always take a fraction from 0 to 1, with 0.5 as centre. Tempo is
  a percentage of the record's own tempo (100 is original). Times are
  `time.Duration`. Beats are grid beats and can be negative before beat 0.
- **Actions compose.** Every builder returns an `Action`. An invalid argument
  is carried inside the `Action` and returned by `Do` or `Apply` before
  anything is sent, so a bad value never reaches VirtualDJ.
- **Verified.** `Apply` reads back every action in one batched query and
  polls until the state matches. It returns a `*VerifyError` if the state
  doesn't match within the verify timeout (250 ms by default). This matters
  because VirtualDJ's own boolean result is not reliable: effect toggles can
  report `false` and still take effect. `Do` is the fire-and-forget form.
  `Action.Verified()` reports which actions have a read-back.
- **VirtualDJ's quirks are handled.**
  - A signed `goto` is relative, so `Goto(-16)` anchors at beat 0 first.
  - An unsigned `beatjump` doesn't move, so the sign is always written.
  - `hot_cue` re-sets its cue over Network Control, so `JumpToHotCue` uses
    `goto_cue`.
  - Cue positions are read in milliseconds.
  - Booleans read as `yes`/`no` from a query but `on`/`off` inside
    `get_text`, and both are accepted.
- **Errors are typed.** `*ScriptError` carries VirtualDJ's code
  (`CodeUnsupported`, `CodeBadArgument`, `CodeBusy`, `CodeNoValue`), and
  `errors.Is(err, ErrScript)` matches any of them.

## Scheduling inside VirtualDJ

`wait` and `repeat_start` run on VirtualDJ's own clock, so a scheduled
action lands with VirtualDJ's timing, not HTTP latency. Send the action
ahead of time and let VirtualDJ fire it:

```go
// Drop deck 2 in exactly 4 of its beats from now, and cut deck 1's bass
// 300ms later, in one request.
c.Do(ctx,
	vdjscript.Deck(2).AfterBeats(4, vdjscript.Deck(2).Play()),
	vdjscript.After(300*time.Millisecond, vdjscript.Deck(1).SetStem(vdjscript.Bass, 0)),
)
```

Measured on VirtualDJ 2026, `After(250ms)` fired within the ~35 ms
resolution of the measurement. Beat waits follow the named deck's tempo:
2 beats at 150 BPM took 837 ms against 800 ms expected. `Apply` verifies
`After` actions once their delay has passed. `Repeat`/`StopRepeat` run
actions on an interval, and `SetVar`/`Var` share script variables with
skins, pads and mappings.

### Beat-synced ramps and crossfades

`Deck.Ramp` moves any slider (fader, filter, gain, EQ band, stem, effect
slider, crossfader) from one value to another over beats of a deck's
clock, in one request, scheduled inside VirtualDJ:

```go
// Bring deck 2 in over 16 beats on the equal-power law, then take deck
// 1's bass out over the last 4.
c.Apply(ctx,
	vdjscript.Deck(2).Ramp(vdjscript.Volume, 0, 1, 16, vdjscript.RampOptions{Shape: dj.In(dj.EqualPower)}),
	vdjscript.Deck(1).AfterBeats(12, vdjscript.Deck(1).Ramp(vdjscript.StemSlider(vdjscript.Bass), 0.5, 0, 4, vdjscript.RampOptions{})),
)
```

A newer ramp of the same slider cancels an older one, and `StopRamp`
freezes it where it is: each step fires only while a per-slider
generation variable still names its ramp. `Apply` verifies the end value
once the ramp has had time to run at the deck's BPM.

VDJScript gotcha, found live: `a ? b : c & d` puts `& d` inside the else
branch, so `d` never runs when `a` is true. The library always
parenthesises conditionals.

### Acting on the beat from Go

When a program must decide at the last moment, `Clock` fits a playing
deck's beat position to the local clock and `Clock.At` sends actions to
land on a given beat: half a round trip early, refitted every 4 s, and
refused with `ErrJumped` after a goto, loop or restart. Measured landings
were within ±8 ms. Fit before the first event; a lazy fit landed 23.6 ms
late.

`MeasureKicks` and `LockKicks` line up two beat-matched decks by their
real kicks, not their grids. They fold each deck's pre-fader kick-stem
level onto the beat (silent at volume 0), compare the attacks, and
nudge with exact relative gotos until within tolerance, reporting when a
lock did not converge.

### Scratching

Package `scratch` plays beat-timed scratches: platter moves
(`Deck.Touch`, `Deck.Wheel`) and fader cuts (`Deck.SetVolume`) sampled
from a score and anchored to a beat on any `Timeline`, such as another
deck's `Clock`, so one deck can scratch along to the record on another.
A score is a plain, JSON-friendly list of strokes, each moving the record
a signed number of milliseconds over a number of beats with an easing
curve (which sets the pitch) and optional cuts. Alternatively set `Stroke.Rate`
instead of `MS`: `1` is normal forward playback speed, and
`-scratch.RateFromSemitones(12)` is double speed in reverse. The player
converts rate to distance from the stroke's actual scheduled duration.
`Stroke.Speed` reports the instantaneous speed along the curve, and
`ValidateAtTempo` checks travel and peak speed at a fixed BPM.
`scratch.Pattern` returns
baby, forward, chirp, transformer, flare, orbit (two-click flare), crab,
twiddle, scribble, tear and stab as scores. `scratch.Combo` joins
patterns into a routine, and `scratch.Build` plays a bar of each with
the cells halving each bar, for a build into a drop. `Player.Cue` puts the record on a hot cue or chop point first.

```go
chirp, _ := scratch.Pattern("chirp", 250, 1) // 250 ms of record, one beat
p := &scratch.Player{Doer: c, Deck: 3, Gate: &scratch.Gate{Open: 0.8},
	Cue: []vdjscript.Action{vdjscript.Deck(3).JumpToHotCue(1)}}
err = p.Play(ctx, clock, 64, scratch.Repeat(chirp, 4)) // from deck 1's beat 64
```

The player refreshes timing at each stroke boundary, before either the
jog or fader needs that stroke. A timeline shift of more than a quarter
beat at the boundary returns `vdjscript.ErrJumped`; a `Clock` must be
fitted by the caller and does not refit itself during `Play`. Treat
`scratch.ErrExpired` as a skipped phrase: an entirely elapsed score
sends no controls. The player attempts to lift the platter and reopen
the fader on cancellation or error. It samples every millisecond; over
Network Control each call takes about 12 ms, so scratches play as
audible steps, and sound smooth only over MIDI (`midi.Port`, or
`WithFastPath`). A bare MIDI port must carry
all the required controls and cues; unsupported actions are rejected
before the first touch. Use Network Control with `WithFastPath` for
unmapped cues.

`scratch.MeasureLead` fits recorded positions to an expected curve offline.
It returns the best delay (a positive value suggests a positive `JogLead`)
and the remaining RMS position error. `JogLead` and `FaderLead`
send turns and cuts early (negative: late) to cancel output latency;
over MIDI on VirtualDJ the jog trailed by about 20 ms, and `JogLead: 20ms,
FaderLead: -20ms` brought the RMS error down to 3 to 5 ms.

## Making a record ready

`LineUp` loads a record onto a paused deck and returns when it is ready
to play. It waits for the analysis, resets the deck to a clean slate at
the volume you choose, applies tempo and key, parks on a beat (negative
for a pickup) or a hot cue, and optionally waits for stems. Everything is
read back, and it refuses a playing deck.

`CleanSlate`, `Snapshot` and `Restore` manage everything a previous record
can leave behind: EQ, filter, gain, every stem slider and stem mute pad
(separate state from the sliders), effects, key shift, key lock, loop,
reverse, slip and prelisten. They read the deck first and write only what
differs, so toggles are never flipped blindly, in one request, then read
back and retry once. `DryRun` reports without writing.

Stems: `SetStemsMode` chooses what VirtualDJ does when a record without
prepared stems loads. The library recommends `StemsAlways`: separate on
load and, with `stemsSavedStems` on Automatic, save the result as prepared
stems. VirtualDJ's default, `StemsPrepared`, only offers to prepare stems
in a prompt on screen, and an unanswered prompt prepares nothing.
`Stems` reads whether a deck has stems, prepared stems, and stems ready
at the playhead.

## The arithmetic of mixing

Package [`dj`](dj) is pure functions for deciding and timing moves, for
any DJ software. Conventions are labelled as conventions, with sources.

- Keys: parse VirtualDJ, Camelot and Open Key notation; the Camelot
  wheel; `Relate` (same, adjacent, relative, diagonal, whole-tone and
  semitone energy moves, clash); `BestShift`, the smallest transposition
  that makes two records compatible; and `Sounding`, the key a listener
  actually hears. That is the native key plus the deck's key shift, plus
  the pitch change from tempo without key lock. Never trust a deck's key
  label.
- Tempo: semitones ↔ speed ratio, `MatchTempo` with half and double time.
- Grids: `Phase` between decks, bars and phrases on a verified downbeat,
  the next phrase line, `Snap` and `Entry` for pickups.
- Levels: dB, the linear, equal-power and cut crossfade laws, and
  loudness matching with a true-peak ceiling.
- `Ramp` step plans, and `FindLoops`, which ranks grid-aligned loop
  candidates by how well each bar repeats L bars later.
- `Fold`, `Onset` and `Peak` for beat-phase profiles.

## Latency

VirtualDJ processes one Network Control request at a time. On loopback, a
request takes about 16–24 ms (median 24 ms, p95 37 ms, measured on
VirtualDJ 2026, macOS). Parallel requests queue behind each other. So:

- **Batch reads.** `QueryMany` and `State` read many values in one request
  for the same cost as one value: 20 values still take about 24 ms, and a
  full `DeckState` takes about 6–12 ms.
- **Chain actions.** `Do` and `Apply` join actions with `&` into one
  script, so they take effect in the same audio frame.
- **Verification costs one extra read.** That is two or more when a value
  takes time to settle, plus one read before for relative moves such as
  `BeatJump` and `HalveLoop`. Use `Do` on a timing-critical beat, and
  `Apply` when you need proof.
- The client keeps one warm keep-alive connection, uses no proxy, and
  disables compression. `Query` retries `CodeBusy` twice. `Execute`, `Do`
  and `Apply` never retry.

## MIDI fast path

VirtualDJ applies a MIDI control within about 0.6 ms of receiving it. A
Network Control action is applied 11 to 13 ms after it is sent (median
12.3 ms, p95 13.7 ms; same action and read-back, 60 trials each, VirtualDJ
2026 on macOS). The `midi` package is a virtual controller for the
time-critical live controls:

- 14-bit sliders: volume, gain, filter, EQ, stem levels, tempo,
  effect sliders, crossfader and master volume.
- Buttons generated from this package's builders: play, pause, loops,
  loop double, halve and move, beat jumps, nudges, backspins, goto hot
  cue, effects on and off, stem mutes, and touch on and off.
- A jog wheel per deck, for scratching.
- State pushed back by VirtualDJ as it changes: play, loaded, stems
  ready, audible, loop, mutes and effects as LEDs; beat, bar phase, VU,
  position, tempo and stem levels as bars.

Nothing is mapped to the microphone, recording or broadcasting.

Musical code is written once. The same `vdjscript.Deck(2).SetEQ(vdjscript.Low, 0)`
runs three ways:

```go
// Network Control only.
c, _ := vdjscript.NewNetworkControl(url, token)

// MIDI only: every action must have a control, or Do returns
// midi.ErrNotCarried and sends nothing.
p, _ := midi.Open(midi.DefaultPortName)
p.Do(ctx, vdjscript.Deck(1).Pause(), vdjscript.Deck(2).Play())

// Both: calls the port carries go over MIDI, everything else over
// Network Control; Apply still verifies over Network Control.
c, _ = vdjscript.NewNetworkControl(url, token, vdjscript.WithFastPath(p))
```

Both `*vdjscript.NetworkControl` and `*midi.Port` satisfy `vdjscript.Doer`.
A call goes over MIDI only if every action in it is carried, so a cut pair
always lands together, in one packet. `Clock.At` sends carried calls at
the beat minus `Clock.FastLead` instead of the Network Control lead.

What each path cannot do:

| | Network Control | MIDI |
|---|---|---|
| Latency | about 12 ms per call | under 1 ms |
| Reads and queries | yes | only the pushed outputs (`Port.Value`, `Port.Watch`) |
| Errors and verification | yes (`Apply`) | none: MIDI has no reply |
| Text: load, search, names | yes | no |
| Arbitrary values and verbs | yes | only the mapped controls and sizes |
| Precision | exact | 14-bit sliders (tempo steps of 0.006% at ±50%) |
| Changes | any time | the mapping loads only when VirtualDJ starts |

For a full reset before a performance, send the carried part over MIDI
and verify everything with `c.WithoutFastPath().Apply(...)`.

Setup on macOS:

1. In Audio MIDI Setup, open the IAC Driver and tick "Device is online",
   keeping its one bus, "Bus 1" (`midi.DefaultPortName` is
   `"IAC Driver Bus 1"`).
2. `go run ./cmd/vdjmidi install`, which writes the definition and
   mapping (also checked in under `midi/virtualdj/`) into VirtualDJ's
   folder. The definition names the device, `"IAC Driver"`
   (`midi.DefaultDriverName`), because VirtualDJ matches the device and
   not the port: a definition naming `"IAC Driver Bus 1"` did not attach.
3. Restart VirtualDJ. It looks for MIDI ports only when it starts, and
   does not reattach a port that disappears, which is why the IAC bus is
   used rather than a port owned by your program.
4. `go run ./cmd/vdjmidi watch [PORT]` prints what VirtualDJ pushes.

For a live set, use `midi.OpenExisting(midi.DefaultPortName)` to fail
startup if either IAC endpoint is missing. `midi.Open` can instead
create a virtual port for use when VirtualDJ hasn't started yet.
An existing bus is not proof of a working mapping: verify feedback
before relying on it in a set. `vdjmidi restart-http` requires an
existing bus and does not verify that HTTP came back.

VirtualDJ pushes an LED or bar only when its value changes, so
`Port.Value` reports nothing for a control until it first changes after
`Open`. `Port.Seed(ctx, c)` reads every output (or the named ones) over
HTTP in one batch to fill them in; values VirtualDJ pushes during the
query win.

After a restart, the Network Control master effect can report active
while its HTTP server is not listening. The mapping's ONINIT cycles it
off and on (`midi.OnInit`), and `vdjmidi restart-http [PORT]` (or sending
`midi.RestartNetworkControl`) does the same at any time over MIDI alone.

Measured on VirtualDJ 2026 over an IAC bus, deck 3 at volume 0: 14-bit
filter moves read back over HTTP after 11, 511 and 21 ms (the 511 ms
outlier is unexplained; it may be a slow apply or a slow read), volume
moves read back correctly, a relative button fires exactly once, and
stem-mute LEDs arrive as soon as the state changes.

The tempo conversion needs VirtualDJ's pitch range (`midi.WithPitchRange`,
default 50); tempos of 97.5, 100, 100.37 and 104% read back exactly
(`get_pitch_value`) within 10 to 12 ms. The default jog tick
(`midi.WithTickMS`, 1800/4096 ms) is exact: paused-deck turns of 50 to
1000 ms either way, and a 1 kHz stream of 100 × 5 ms, moved the record
exactly as far (`get_time 'elapsed'`; plain `get_time` is the length).
Over HTTP, `Deck.Wheel` moves 1.4% short at 500 ms and over, and exactly
at 50 ms.

With VirtualDJ's `autoHeadphones` set to `always`, touching a platter
moves PFL to that deck. That is headphone routing only, but a caller
keeping a deck out of the headphones should switch PFL off after a touch.

## Controls

Each deck control below has a read-back check unless it is marked
otherwise. [VALIDATION.md](VALIDATION.md) records a live run of every
control against VirtualDJ 2026.

| Area | Controls |
|---|---|
| Transport | `Load`, `Play`, `Pause`, `Goto`, `BeatJump`, `Nudge`*, `Scratch`*, `Backspin`* |
| Mixer | `SetVolume`, `SetGain`, `SetEQ`, `SetFilter`, `SetCrossfader`, `SetMasterVolume` |
| Stems | `SetStem`, `MuteStem`, `ResetStems` |
| Tempo and key | `SetTempo`, `SetKey`, `SetKeyLock`, `MakeMaster` |
| Loops | `SetLoop`, `HalveLoop`, `DoubleLoop`, `ExitLoop`, `Reloop` |
| Deck structure | `Unload`, `UndoLoad`, `CloneFrom`, `SwapDecks`, `SetGainDB`*, `GotoTime` |
| Scheduling | `After`, `Deck.AfterBeats`*, `Repeat`*, `StopRepeat`*, `SetVar`, `Var` |
| Hot cues | `SetHotCue`, `NameHotCue`, `DeleteHotCue`, `JumpToHotCue`; read with `HotCue`, `HotCues` |
| Effects | `SelectEffect`, `SetEffect`, `SetEffectSlider`, `EffectsOff`; read with `EffectLayout` |
| Ramps | `Deck.Ramp`, `Deck.Crossfade`, `Deck.StopRamp` |
| Readiness | `LineUp`, `CleanSlate`, `Snapshot`, `Restore`, `Stems`, `SetStemsMode` |
| Timing | `Clock`, `Clock.At`, `MeasureKicks`, `LockKicks` |
| Reads | `State`, `Mixer`, `Read`, `QueryMany`, `Query` |
| Settings | `Setting`, `SetSetting` (live, verified by read-back) |

\* Not verifiable by read-back: the move is smaller than read-back jitter,
or it is sound rather than state.

Every documented verb has a typed constant, such as `VerbSamplerPlay`, whose
doc comment gives its impact, its live-probe status, its typed wrapper and a
link to its entry in VirtualDJ's manual. `Run`, `Deck.Run`, `Get`,
`Deck.Get` and `Read` build any verb from typed arguments (`Int`, `Num`,
`Signed`, `Percent`, `Beats`, `Millis`, `Switch` and `Str`). `WithImpacts`
makes a client refuse, before sending, any script containing a verb
outside the allowed impacts, including hand-written ones.

Anything else in VDJScript is available. [VERBS.md](VERBS.md) lists every
documented verb with its `Impact` (read, script, deck, audience, monitor,
library, settings, interface, hardware or system), the typed API that
covers it, and what live probing found. `Verb.Impact` and `Verb.Status`
carry the same data in code, so a program can refuse, for example, any
`AudienceImpact` or `LibraryImpact` verb in a test run. `Script(...)` wraps hand-written
script as an `Action`, and the bundled `Catalogue` (from `Default()`) lists
all 925 documented verbs and their aliases by section. Its `Command` and
`DeckCommand` build scripts from the catalogue. Catalogue inclusion does
not guarantee semantics on a given installation.

## Testing without VirtualDJ

`vdjtest.NewServer()` is an in-memory Network Control. It models deck,
mixer, loop, cue, stem and effect state and reproduces VirtualDJ's quirks,
so your code can be unit-tested against it:

```go
s := vdjtest.NewServer()
defer s.Close()
c, _ := vdjscript.NewNetworkControl(s.URL, s.Token)
```

## Validating on your installation

```sh
VDJ_NETWORK_CONTROL_TOKEN=... go run github.com/SamMorrowDrums/vdjscript-go/cmd/vdjvalidate -deck 4
```

The validator exercises every verifiable deck control on one spare deck
and prints a Markdown table with round-trip times. It:

- refuses a deck that is audible or the tempo master
- never touches the crossfader, master volume or tempo master
- restores what it changes

## Offline settings

Settings such as key matching, auto BPM match, quantize, pitch range and
reset-on-load shape live performance. The separate
`github.com/SamMorrowDrums/vdjscript-go/settings` module edits
`settings.xml` while VirtualDJ is closed:

```go
f, err := settings.Open(path) // or settings.DefaultPath()
err = f.Set(settings.KeyMatching, "standard")
err = f.SetBool(settings.QuantizeLoop, true)
err = f.SetFloat(settings.PitchRange, 8)
err = f.Save() // atomic, keeps settings.xml.bak, refuses if the file changed on disk
```

All 509 option names in a VirtualDJ 2026 file are typed `Name` constants.
Edits are byte-preserving and set VirtualDJ's `modified` marker. Errors
never include option values, which can be account tokens. While
VirtualDJ is running, use `SetSetting` instead: VirtualDJ rewrites the
file when it exits.

A catalogue, generated from `settings/options.csv`, describes every name.
`Lookup` and `Options` give each option's `Kind` (bool, int, float, choice,
path, secret and so on), its exact choice strings, its unit and whether it is
`Live`, meaning it changes playback or mixing during a set. Each choice
option has a typed value set, such as
`settings.StemsRealtimeSeparationOnDemand`. `settings.Choice`
validates a value before you write it. `File.Entries` lists what a file
contains.

## Licence

[MIT](LICENSE). VirtualDJ and its plugin are separate products and are not
included. This project is not affiliated with or endorsed by Atomix
Productions.
