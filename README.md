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
| Reads | `State`, `Mixer`, `QueryMany`, `Query` |
| Settings | `Setting`, `SetSetting` (live, verified by read-back) |

\* Not verifiable by read-back: the move is smaller than read-back jitter,
or it is sound rather than state.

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

## Licence

[MIT](LICENSE). VirtualDJ and its plugin are separate products and are not
included. This project is not affiliated with or endorsed by Atomix
Productions.
