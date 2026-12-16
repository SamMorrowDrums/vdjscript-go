# Live validation

Every verifiable deck control was run with `cmd/vdjvalidate` against
VirtualDJ 2026 (macOS) over Network Control on loopback. Each was applied
with `Apply` and confirmed by read-back, then restored. The run used a
spare deck at volume 0 while another set played on other decks.

| Control | Script | Result | Round trip |
|---|---|---|---|
| SetVolume | `deck 3 volume 37%` | verified | 21ms |
| SetGain | `deck 3 gain 62%` | verified | 22ms |
| SetEQ low | `deck 3 eq_low 20%` | verified | 24ms |
| SetEQ mid | `deck 3 eq_mid 20%` | verified | 23ms |
| SetEQ high | `deck 3 eq_high 20%` | verified | 33ms |
| SetFilter | `deck 3 filter 30%` | verified | 22ms |
| SetStem Vocal | `deck 3 stem 'Vocal' 15%` | verified | 23ms |
| MuteStem Vocal | `deck 3 mute_stem 'Vocal' on` | verified | 24ms |
| SetStem Instru | `deck 3 stem 'Instru' 15%` | verified | 22ms |
| MuteStem Instru | `deck 3 mute_stem 'Instru' on` | verified | 35ms |
| SetStem Bass | `deck 3 stem 'Bass' 15%` | verified | 11ms |
| MuteStem Bass | `deck 3 mute_stem 'Bass' on` | verified | 21ms |
| SetStem Kick | `deck 3 stem 'Kick' 15%` | verified | 20ms |
| MuteStem Kick | `deck 3 mute_stem 'Kick' on` | verified | 23ms |
| SetStem HiHat | `deck 3 stem 'HiHat' 15%` | verified | 25ms |
| MuteStem HiHat | `deck 3 mute_stem 'HiHat' on` | verified | 35ms |
| ResetStems | `deck 3 mute_stem 'Vocal' off & deck 3 stem 'Vocal' 50% & deck 3 mute_stem 'Instru' off & deck 3 stem 'Instru' 50% & deck 3 mute_stem 'Bass' off & deck 3 stem 'Bass' 50% & deck 3 mute_stem 'Kick' off & deck 3 stem 'Kick' 50% & deck 3 mute_stem 'HiHat' off & deck 3 stem 'HiHat' 50%` | verified | 22ms |
| SetTempo | `deck 3 pitch 103%` | verified | 22ms |
| SetKey | `deck 3 key 2` | verified | 20ms |
| SetKeyLock | `deck 3 key_lock off` | verified | 20ms |
| Goto | `deck 3 goto 32` | verified | 31ms |
| Goto negative | `deck 3 goto 0 & deck 3 goto -6.5` | verified | 22ms |
| Goto 0 | `deck 3 goto 0` | verified | 23ms |
| BeatJump +8 | `deck 3 beatjump +8` | verified | 33ms |
| BeatJump -4 | `deck 3 beatjump -4` | verified | 36ms |
| SetLoop | `deck 3 loop 8` | verified | 21ms |
| HalveLoop | `deck 3 loop_half` | verified | 34ms |
| DoubleLoop | `deck 3 loop_double` | verified | 45ms |
| ExitLoop | `deck 3 loop_exit` | verified | 23ms |
| Reloop | `deck 3 reloop` | verified | 22ms |
| SetHotCue | `deck 3 set_cue 99 30000ms` | verified | 22ms |
| NameHotCue | `deck 3 cue_name 99 'vdjvalidate'` | verified | 33ms |
| JumpToHotCue | `deck 3 goto_cue 99` | verified | 24ms |
| DeleteHotCue | `deck 3 delete_cue 99` | verified | 23ms |
| SelectEffect | `deck 3 effect_select 1 'echo'` | verified | 24ms |
| SetEffectSlider | `deck 3 effect_slider 1 1 80%` | verified | 33ms |
| SetEffect on | `deck 3 effect_active 1 on` | verified | 24ms |
| EffectsOff | `deck 3 effect_disable_all` | verified | 22ms |
| SetEffect off | `deck 3 effect_active 1 off` | verified | 24ms |
| Play (volume 0) | `deck 3 play` | verified | 32ms |

40 checks verified. Volume after: 0.00, playing: false, beat -49.57 (start -49.57).

The run also had one restore step (`mute_stem 'Instru' off`) that hit the
then-2 s HTTP timeout while VirtualDJ was busy streaming. The default
timeout is now 5 s, and the validator retries its idempotent restores once.

Round trips include the action and its batched read-back, about 2 requests.

## Not in this run

| Control | Why | Confidence |
|---|---|---|
| `Load` | The spare deck was already loaded by a mapping job | The read-back form (`loaded` and `get_filepath` returning `netsearch://td<id>`) is confirmed by `State` on live decks |
| `MakeMaster`, `SetCrossfader`, `SetMasterVolume` | Global: they would disturb the set playing on other decks | Verified at runtime by `Apply` read-back. The read forms (`masterdeck`, `crossfader`, `master_volume`) are confirmed live by `State` and `Mixer` |
| `Nudge`, `Scratch`, `Backspin` | No read-back: the move is smaller than playhead jitter, or it is sound rather than state | Forms verified live in earlier probing; `Do` only |

## Full verb sweep

With nothing playing, every documented verb that was not yet covered (490
of them) was queried for its read-back, and 175 stateful ones were toggled
or moved, then restored and read back. The deck-structure and scheduling
forms behind the typed API were also checked live:

| Form | Result |
|---|---|
| `unload`, `undo_load` | `undo_load` restores track and beat exactly |
| `swap_decks 3 4` | swaps tracks and positions; repeating it swaps back |
| `deck 3 clone_from_deck 4` | same track and beat on deck 3; `undo_load` reverts |
| `set_gain 3`, `set_gain 0` | absolute dB (+3.0, unity) |
| `goto 29ms` | elapsed 29 ms |
| `wait 250ms & …`, `wait 1000ms & …` | fired at 295 ms and 1041 ms (35 ms measurement overhead) |
| `deck 3 wait 2bt & …` at 150 BPM, `deck 1 wait 2bt & …` at 86.8 BPM | 837 ms, 1418 ms (800, 1383 expected) |
| `repeat_start_instant 'n' 100ms 3 & …` | runs at once, then twice more |
| `set '$v' 3`, `set '$v' +2`, `get_var '$v'` | 3, then 5 |

Microphone, recording, broadcast and audio-device verbs were only queried,
never run. Per-verb results are in [VERBS.md](VERBS.md).

Run it on your own installation:

```sh
VDJ_NETWORK_CONTROL_TOKEN=... go run github.com/SamMorrowDrums/vdjscript-go/cmd/vdjvalidate -deck 4 -load netsearch://td<id>
```
