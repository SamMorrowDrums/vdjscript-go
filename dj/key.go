package dj

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Key is a musical key in twelve-tone equal temperament.
type Key struct {
	Tonic int  // pitch class, 0 = C, 1 = C#/Db ... 11 = B
	Minor bool // minor (Aeolian) rather than major
}

var sharps = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

var letters = map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}

func mod(a, n int) int { return ((a % n) + n) % n }

// ParseKey reads VirtualDJ's notation ("F#m", "Abm", "C", "Bb"), long forms
// ("A minor", "Eb major"), Camelot ("8A") and Open Key ("1m", "1d").
func ParseKey(s string) (Key, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return Key{}, fmt.Errorf("dj: empty key")
	}
	if k, ok := parseWheel(t); ok {
		return k, nil
	}
	l, ok := letters[strings.ToUpper(t[:1])[0]]
	if !ok {
		return Key{}, fmt.Errorf("dj: key %q", s)
	}
	rest := t[1:]
	for len(rest) > 0 {
		switch {
		case strings.HasPrefix(rest, "#"), strings.HasPrefix(rest, "♯"):
			l++
			rest = rest[len(strings.SplitN(rest, "", 2)[0]):]
			continue
		case strings.HasPrefix(rest, "b"), strings.HasPrefix(rest, "♭"):
			l--
			rest = rest[len(strings.SplitN(rest, "", 2)[0]):]
			continue
		}
		break
	}
	switch strings.ToLower(strings.TrimSpace(rest)) {
	case "", "maj", "major", "d":
		return Key{Tonic: mod(l, 12)}, nil
	case "m", "min", "minor":
		return Key{Tonic: mod(l, 12), Minor: true}, nil
	}
	return Key{}, fmt.Errorf("dj: key %q", s)
}

func parseWheel(t string) (Key, bool) {
	last := t[len(t)-1]
	n, err := strconv.Atoi(t[:len(t)-1])
	if err != nil || n < 1 || n > 12 {
		return Key{}, false
	}
	switch last {
	case 'A', 'a':
		return Camelot{n, false}.Key(), true
	case 'B', 'b':
		return Camelot{n, true}.Key(), true
	case 'm':
		return Camelot{mod(n+6, 12) + 1, false}.Key(), true
	case 'd':
		return Camelot{mod(n+6, 12) + 1, true}.Key(), true
	}
	return Key{}, false
}

// String is the key in VirtualDJ's sharp notation: "F#m", "C".
func (k Key) String() string {
	s := sharps[mod(k.Tonic, 12)]
	if k.Minor {
		s += "m"
	}
	return s
}

// Transpose moves the key by whole semitones.
func (k Key) Transpose(semitones int) Key { return Key{mod(k.Tonic+semitones, 12), k.Minor} }

// Relative is the relative major or minor (Am and C).
func (k Key) Relative() Key {
	if k.Minor {
		return Key{mod(k.Tonic+3, 12), false}
	}
	return Key{mod(k.Tonic-3, 12), true}
}

// Camelot is a position on the Camelot wheel: 8A is A minor, 8B C major.
type Camelot struct {
	Number int  // 1..12
	Major  bool // B side
}

// Camelot is the key's wheel position. A semitone up is seven steps round
// the wheel; a fifth up is one.
func (k Key) Camelot() Camelot {
	t := k.Tonic
	if k.Minor {
		t += 3
	}
	return Camelot{1 + mod(7+7*t, 12), !k.Minor}
}

// Key is the key at this wheel position.
func (c Camelot) Key() Key {
	t := mod((c.Number-8)*7, 12) // inverse of 7 mod 12 is 7
	if c.Major {
		return Key{t, false}
	}
	return Key{mod(t-3, 12), true}
}

func (c Camelot) String() string {
	if c.Major {
		return strconv.Itoa(c.Number) + "B"
	}
	return strconv.Itoa(c.Number) + "A"
}

// OpenKey is the key in Traktor's Open Key notation: A minor is "1m".
func (k Key) OpenKey() string {
	c := k.Camelot()
	n := 1 + mod(c.Number-8, 12)
	if c.Major {
		return strconv.Itoa(n) + "d"
	}
	return strconv.Itoa(n) + "m"
}

// Relation is how an incoming key sits against the playing key. The
// grouping follows Mixed In Key's guide; it is a DJ convention, not music
// theory, and a clash between two melodies can still happen inside it.
// https://mixedinkey.com/book/use-advanced-harmonic-mixing-techniques/
type Relation int

const (
	SameKey   Relation = iota // same wheel position
	Adjacent                  // ±1 on the wheel, same mode: a fifth apart
	Relative                  // same number, other mode
	Diagonal                  // B to the next A, or A to the previous B (8B→9A, 8A→7B)
	WholeTone                 // same mode, ±2 semitones (a wheel step of ±2): an "energy boost"
	Semitone                  // same mode, ±1 semitone (±7 steps): an energy boost, riskier
	Clash                     // anything else
)

func (r Relation) String() string {
	return [...]string{"same key", "adjacent", "relative", "diagonal", "whole tone", "semitone", "clash"}[r]
}

// Harmonic reports the three moves Mixed In Key calls safe: same key,
// adjacent and relative.
func (r Relation) Harmonic() bool { return r <= Relative }

// Relate classifies moving from the playing key to the incoming one.
func Relate(playing, incoming Key) Relation {
	a, b := playing.Camelot(), incoming.Camelot()
	d := mod(b.Number-a.Number, 12)
	if a.Major == b.Major {
		switch d {
		case 0:
			return SameKey
		case 1, 11:
			return Adjacent
		case 2, 10:
			return WholeTone
		case 5, 7:
			return Semitone
		}
		return Clash
	}
	switch {
	case d == 0:
		return Relative
	case a.Major && d == 1, !a.Major && d == 11:
		return Diagonal
	}
	return Clash
}

// Shift is a candidate transposition of the incoming record.
type Shift struct {
	Semitones int
	Key       Key
	Relation  Relation
}

// BestShift finds the smallest transposition, within ±max semitones, that
// puts incoming in a relation at least as good as worst against playing.
// Ties go to the better relation, then to the downward shift (which sounds
// less strained). ok is false when nothing qualifies.
func BestShift(playing, incoming Key, max int, worst Relation) (Shift, bool) {
	best, ok := Shift{}, false
	for s := -max; s <= max; s++ {
		k := incoming.Transpose(s)
		r := Relate(playing, k)
		if r > worst {
			continue
		}
		c := Shift{s, k, r}
		if !ok || abs(s) < abs(best.Semitones) || abs(s) == abs(best.Semitones) && r < best.Relation {
			best, ok = c, true
		}
	}
	return best, ok
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Sounding is the key a listener hears. Never trust a deck's key label:
// the heard key is the record's native key, plus the deck's key shift,
// plus, with key lock off, the pitch change from playing at ratio of its
// native tempo. Cents is the remainder from the nearest semitone; a record
// more than about ±25 cents out sits between keys.
func Sounding(native Key, keyShift float64, ratio float64, keyLock bool) (k Key, cents float64) {
	s := keyShift
	if !keyLock && ratio > 0 {
		s += Semitones(ratio)
	}
	n := math.Round(s)
	return native.Transpose(int(n)), (s - n) * 100
}
