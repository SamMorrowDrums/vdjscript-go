// Package vdjtest is an in-memory stand-in for the VirtualDJ Network
// Control plugin, for testing code that uses vdjscript without VirtualDJ.
//
// It models the deck, mixer, loop, cue, stem and effect state that the
// vdjscript actions read and write, including VirtualDJ's quirks: a signed
// goto is relative, an unsigned beatjump does not move, booleans read
// "yes"/"no" from a query but "on"/"off" inside get_text, and errors
// inside get_text read as empty text. Unknown verbs fail with the same
// error code VirtualDJ uses.
package vdjtest

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
)

// Server is a fake Network Control endpoint. Use URL and Token with
// vdjscript.NewNetworkControl.
type Server struct {
	URL, Token string

	srv      *httptest.Server
	mu       sync.Mutex
	vals     map[string]string // "deck N expr" or global "expr" -> value
	executed []string
	queries  int
}

const unsupported = "error:-2147467259"

// NewServer starts a fake with four empty, paused decks at neutral mixer
// settings. Close it when done.
func NewServer() *Server {
	s := &Server{Token: "vdjtest", vals: map[string]string{"crossfader": "0.5", "master_volume": "1", "get_vu_meter": "0"}}
	for d := 1; d <= 4; d++ {
		p := fmt.Sprintf("deck %d ", d)
		for k, v := range map[string]string{
			"loaded": "no", "play": "no", "get_bpm": "0", "get_pitch_value": "100", "get_key_modifier": "0",
			"key_lock": "yes", "get_beatpos": "0", "get_time 'elapsed' 1000": "0", "get_time 'remain' 1000": "0",
			"get_time 'total' 1000": "0", "volume": "1", "gain": "0.5", "filter": "0.5", "masterdeck": "no", "sync": "no",
			"loop": "no", "get_loop": "4", "eq_low": "0.5", "eq_mid": "0.5", "eq_high": "0.5",
			"get_filepath": "", "get_title": "", "get_artist": "", "get_key": "",
		} {
			s.vals[p+k] = v
		}
		for _, st := range []string{"Vocal", "Instru", "Bass", "Kick", "HiHat"} {
			s.vals[p+"stem '"+st+"'"] = "0.5"
			s.vals[p+"mute_stem '"+st+"'"] = "no"
			s.vals[p+"get_level '"+st+"'"] = "0"
		}
		for i := 1; i <= 3; i++ {
			s.vals[fmt.Sprintf("%sget_effect_name %d", p, i)] = "None"
			s.vals[fmt.Sprintf("%seffect_active %d", p, i)] = "no"
		}
		for i := 1; i <= 99; i++ {
			s.vals[fmt.Sprintf("%shas_cue %d", p, i)] = "no"
		}
	}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	s.URL = s.srv.URL
	return s
}

// Close shuts the server down.
func (s *Server) Close() { s.srv.Close() }

// Set stores a value read back by a query, such as Set("deck 1 get_bpm", "128").
func (s *Server) Set(expr, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.vals[expr] = value
}

// Get returns the value a query for expr would read.
func (s *Server) Get(expr string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.vals[expr]
}

// Queries returns how many /query requests have been served, so tests can
// assert round trips.
func (s *Server) Queries() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queries
}

// Executed returns every script sent to /execute, in order.
func (s *Server) Executed() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.executed...)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer "+s.Token {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	script := r.PostFormValue("script")
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.URL.Path {
	case "/query":
		s.queries++
		fmt.Fprint(w, s.query(script))
	case "/execute":
		s.executed = append(s.executed, script)
		for _, a := range strings.Split(script, " & ") {
			if !s.exec(strings.TrimSpace(a)) {
				fmt.Fprint(w, unsupported)
				return
			}
		}
		fmt.Fprint(w, "true")
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) query(q string) string {
	if body, ok := strings.CutPrefix(q, `get_text "`); ok {
		body = strings.TrimSuffix(body, `"`)
		var out strings.Builder
		parts := strings.Split(body, "`")
		for i, p := range parts {
			if i%2 == 0 {
				out.WriteString(p)
				continue
			}
			v, ok := s.vals[p]
			if !ok {
				continue
			}
			switch v {
			case "yes":
				v = "on"
			case "no":
				v = "off"
			}
			out.WriteString(v)
		}
		return out.String()
	}
	if strings.Contains(q, "cue_pos") && strings.HasSuffix(q, "mseconly") {
		if _, ok := s.vals[q]; !ok {
			return "error:1"
		}
	}
	if v, ok := s.vals[q]; ok {
		return v
	}
	return unsupported
}

func pct(a string) (string, bool) {
	f, err := strconv.ParseFloat(strings.TrimSuffix(a, "%"), 64)
	if err != nil || !strings.HasSuffix(a, "%") {
		return "", false
	}
	return strconv.FormatFloat(float64(int(f+0.5))/100, 'f', -1, 64), true
}

func yes(on string) (string, bool) {
	switch on {
	case "on":
		return "yes", true
	case "off":
		return "no", true
	}
	return "", false
}

func (s *Server) num(k string) float64 {
	f, _ := strconv.ParseFloat(s.vals[k], 64)
	return f
}

func fmtf(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func (s *Server) exec(a string) bool {
	p := ""
	if rest, ok := strings.CutPrefix(a, "deck "); ok {
		n, tail, ok := strings.Cut(rest, " ")
		if !ok {
			return false
		}
		p, a = "deck "+n+" ", tail
	}
	verb, arg, _ := strings.Cut(a, " ")
	switch verb {
	case "crossfader", "master_volume", "volume", "gain", "filter", "eq_low", "eq_mid", "eq_high":
		v, ok := pct(arg)
		if ok {
			s.vals[p+verb] = v
		}
		return ok
	case "play":
		s.vals[p+"play"] = "yes"
	case "pause":
		s.vals[p+"play"] = "no"
	case "stem", "mute_stem":
		name, val, ok := strings.Cut(arg, " ")
		if !ok {
			return false
		}
		var v string
		if verb == "stem" {
			v, ok = pct(val)
		} else {
			v, ok = yes(val)
		}
		if ok {
			s.vals[p+verb+" "+name] = v
		}
		return ok
	case "pitch":
		f, err := strconv.ParseFloat(strings.TrimSuffix(arg, "%"), 64)
		if err != nil {
			return false
		}
		s.vals[p+"get_pitch_value"] = fmtf(f)
	case "key":
		if _, err := strconv.Atoi(arg); err != nil {
			return false
		}
		s.vals[p+"get_key_modifier"] = arg
	case "key_lock", "masterdeck", "sync":
		v, ok := yes(arg)
		if ok {
			s.vals[p+verb] = v
		}
		return ok
	case "goto":
		f, err := strconv.ParseFloat(arg, 64)
		if err != nil {
			return false
		}
		if strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "+") {
			f += s.num(p + "get_beatpos") // signed goto is relative
		}
		s.vals[p+"get_beatpos"] = fmtf(f)
	case "beatjump":
		f, err := strconv.ParseFloat(arg, 64)
		if err != nil {
			return false
		}
		if strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "+") {
			s.vals[p+"get_beatpos"] = fmtf(s.num(p+"get_beatpos") + f)
		}
	case "loop":
		f, err := strconv.ParseFloat(arg, 64)
		if err != nil {
			return false
		}
		s.vals[p+"loop"], s.vals[p+"get_loop"] = "yes", fmtf(f)
	case "loop_exit":
		s.vals[p+"loop"] = "no"
	case "reloop":
		s.vals[p+"loop"] = "yes"
	case "loop_half":
		s.vals[p+"get_loop"] = fmtf(s.num(p+"get_loop") / 2)
	case "loop_double":
		s.vals[p+"get_loop"] = fmtf(s.num(p+"get_loop") * 2)
	case "set_cue":
		slot, at, ok := strings.Cut(arg, " ")
		m, err := strconv.ParseFloat(strings.TrimSuffix(at, "ms"), 64)
		if !ok || err != nil || !strings.HasSuffix(at, "ms") {
			return false
		}
		s.vals[p+"cue_pos "+slot+" mseconly"], s.vals[p+"has_cue "+slot] = fmtf(m), "yes"
	case "cue_name":
		slot, name, ok := strings.Cut(arg, " ")
		if !ok {
			return false
		}
		s.vals[p+"cue_name "+slot] = strings.Trim(name, `'"`)
	case "delete_cue":
		delete(s.vals, p+"cue_pos "+arg+" mseconly")
		s.vals[p+"has_cue "+arg] = "no"
	case "goto_cue":
		at, ok := s.vals[p+"cue_pos "+arg+" mseconly"]
		if !ok {
			return false
		}
		s.vals[p+"get_time 'elapsed' 1000"] = at
	case "effect_select":
		slot, name, ok := strings.Cut(arg, " ")
		if !ok {
			return false
		}
		s.vals[p+"get_effect_name "+slot] = strings.Trim(name, `'"`)
	case "effect_active":
		slot, on, ok := strings.Cut(arg, " ")
		v, ok2 := yes(on)
		if !ok || !ok2 {
			return false
		}
		s.vals[p+"effect_active "+slot] = v
	case "effect_slider":
		f := strings.Fields(arg)
		if len(f) != 3 {
			return false
		}
		v, ok := pct(f[2])
		if ok {
			s.vals[p+"effect_slider "+f[0]+" "+f[1]] = v
		}
		return ok
	case "effect_disable_all":
		for i := 1; i <= 3; i++ {
			s.vals[fmt.Sprintf("%seffect_active %d", p, i)] = "no"
		}
	case "load":
		path := strings.Trim(arg, `"`)
		s.vals[p+"loaded"], s.vals[p+"get_filepath"] = "yes", path
	case "nudge", "scratch", "backspin", "slicer":
	default:
		return false
	}
	return true
}
