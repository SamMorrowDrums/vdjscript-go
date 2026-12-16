package dj

import (
	"math"
	"testing"
	"time"
)

func TestWheelCoversEveryKey(t *testing.T) {
	want := map[string]string{
		"G#m": "1A", "Abm": "1A", "B": "1B", "D#m": "2A", "F#": "2B", "Gb": "2B", "Bbm": "3A", "Db": "3B",
		"Fm": "4A", "Ab": "4B", "Cm": "5A", "Eb": "5B", "Gm": "6A", "Bb": "6B", "Dm": "7A", "F": "7B",
		"Am": "8A", "C": "8B", "Em": "9A", "G": "9B", "Bm": "10A", "D": "10B", "F#m": "11A", "A": "11B",
		"C#m": "12A", "E": "12B", "A minor": "8A", "E♭ major": "5B",
	}
	for s, c := range want {
		k, err := ParseKey(s)
		if err != nil || k.Camelot().String() != c {
			t.Errorf("%s: %v, %v; want %s", s, k.Camelot(), err, c)
		}
		back, err := ParseKey(c)
		if err != nil || back != k {
			t.Errorf("%s back to %v, %v; want %v", c, back, err, k)
		}
	}
	am, _ := ParseKey("Am")
	if am.OpenKey() != "1m" || am.Relative().String() != "C" {
		t.Errorf("Am: open key %s, relative %s", am.OpenKey(), am.Relative())
	}
	if k, _ := ParseKey("12d"); k.String() != "F" {
		t.Errorf("12d = %v, want F", k)
	}
	for _, bad := range []string{"", "H", "13A", "Cx"} {
		if _, err := ParseKey(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestRelate(t *testing.T) {
	k := func(s string) Key { x, _ := ParseKey(s); return x }
	cases := []struct {
		a, b string
		r    Relation
	}{
		{"Am", "Am", SameKey}, {"Am", "Em", Adjacent}, {"Am", "Dm", Adjacent}, {"Am", "C", Relative},
		{"C", "Em", Diagonal}, {"Am", "F", Diagonal}, {"Am", "G", Clash},
		{"Am", "Bm", WholeTone}, {"Am", "A#m", Semitone}, {"Am", "G#m", Semitone}, {"Am", "C#m", Clash},
	}
	for _, c := range cases {
		if got := Relate(k(c.a), k(c.b)); got != c.r {
			t.Errorf("%s -> %s = %v, want %v", c.a, c.b, got, c.r)
		}
	}
}

func TestBestShiftAndSoundingKey(t *testing.T) {
	gsm, _ := ParseKey("G#m")
	am, _ := ParseKey("Am")
	s, ok := BestShift(am, gsm, 3, Relative)
	if !ok || s.Semitones != 1 || s.Relation != SameKey {
		t.Errorf("BestShift = %+v %v", s, ok)
	}
	// Better Off Alone (native G#m) on a deck with key -1 sounds in G minor.
	k, c := Sounding(gsm, -1, 1, true)
	if k.String() != "Gm" || c != 0 {
		t.Errorf("Sounding = %v %v", k, c)
	}
	k, c = Sounding(am, 0, 1.02, false)
	if k.String() != "Am" || math.Abs(c-34.3) > 0.1 {
		t.Errorf("2%% fast, no key lock = %v %+.1f cents", k, c)
	}
}

func TestTempo(t *testing.T) {
	if r := Ratio(1); math.Abs(r-1.059463) > 1e-6 {
		t.Error(r)
	}
	m := MatchTempo(70, 140)
	if m.Factor != 2 || m.Ratio != 1 {
		t.Errorf("70 vs 140: %+v", m)
	}
	m = MatchTempo(124, 128)
	if m.Factor != 1 || math.Abs(m.Percent()-3.2258) > 1e-3 || !m.Within(6) || m.Within(3) {
		t.Errorf("124 vs 128: %+v", m)
	}
	if d := Duration(4, 120); d != 2*time.Second {
		t.Error(d)
	}
	if b := Beats(time.Second, 150); b != 2.5 {
		t.Error(b)
	}
}

func TestGrid(t *testing.T) {
	g := Grid{Downbeat: 2}
	if g.Bar(2) != 1 || g.Bar(5.9) != 1 || g.Bar(6) != 2 || g.Bar(1) != 0 {
		t.Error("Bar")
	}
	if g.BeatInBar(7.5) != 1.5 || g.BarStart(3) != 10 {
		t.Error("BeatInBar/BarStart")
	}
	if n := g.Next(2, 16); n != 66 {
		t.Errorf("Next on the line = %v, want the following phrase 66", n)
	}
	if n := g.Next(40, 8); n != 66 {
		t.Errorf("Next(40, 8) = %v", n)
	}
	if s := g.Snap(5.4, 4); s != 6 {
		t.Errorf("Snap = %v", s)
	}
	if p := Phase(10.1, 20.95); math.Abs(p+0.15) > 1e-9 {
		t.Errorf("Phase = %v", p)
	}
	if p := Phase(0, 0.5); p != -0.5 {
		t.Errorf("half a beat = %v", p)
	}
	if s, p := Entry(384, 64, 2); s != 382 || p != 62 {
		t.Errorf("Entry = %v %v", s, p)
	}
}

func TestLevelsAndRamps(t *testing.T) {
	if math.Abs(DB(0.5)+6.0206) > 1e-4 || math.Abs(Gain(-6.0206)-0.5) > 1e-4 {
		t.Error("dB")
	}
	o, i := EqualPower(0.5)
	if math.Abs(o*o+i*i-1) > 1e-12 {
		t.Error("equal power")
	}
	if o, i := Cut(0.25); o != 1 || i != 0.5 {
		t.Error("cut")
	}
	if g := MatchLoudness(-14, -10, -0.5, -1); g != -0.5 {
		t.Errorf("peak-limited gain = %v", g)
	}
	r := Ramp(100, 8, 1, 0, 4, nil)
	if len(r) != 5 || r[0] != (Step{100, 1}) || r[4] != (Step{108, 0}) || r[2] != (Step{104, 0.5}) {
		t.Errorf("Ramp = %v", r)
	}
	r = Ramp(0, 4, 0, 1, 2, In(EqualPower))
	if math.Abs(r[1].Value-math.Sin(math.Pi/4)) > 1e-12 {
		t.Errorf("shaped = %v", r)
	}
}

func TestFindLoops(t *testing.T) {
	riff := Bar{1, 0.8, 0}
	vox := Bar{1, 0.8, 1}
	fill := Bar{0.2, 0.1, 0}
	bars := []Bar{fill, fill, riff, riff, riff, riff, riff, riff, vox, vox, vox, vox}
	got := FindLoops(bars, []int{2}, []int{2}, 1)
	if got[0].Bar != 2 && got[0].Bar != 4 || got[0].Repeat < 0.999 {
		t.Errorf("best loop = %+v", got[0])
	}
	for _, c := range got {
		if c.Bar == 8 && c.Score >= got[0].Score {
			t.Errorf("vocal loop ranked with the riff: %+v", c)
		}
	}
}
