package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestClockAtRefitsBeforeDistantSend(t *testing.T) {
	for _, tc := range []struct {
		name string
		jump float64
	}{
		{name: "slow continuous fit"},
		{name: "actual jump", jump: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			var samples, sends atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/execute" {
					sends.Add(1)
					fmt.Fprint(w, "true")
					return
				}
				switch r.FormValue("script") {
				case "deck 1 get_bpm":
					fmt.Fprint(w, "120")
				case "deck 1 get_beatpos":
					samples.Add(1)
					time.Sleep(12 * time.Millisecond)
					beat := tc.jump + 2*time.Since(start).Seconds()
					time.Sleep(12 * time.Millisecond)
					fmt.Fprint(w, beat)
				default:
					t.Errorf("unexpected query %q", r.FormValue("script"))
				}
			}))
			defer s.Close()
			c, err := NewNetworkControl(s.URL, "")
			if err != nil {
				t.Fatal(err)
			}
			k := c.Clock(1)
			k.t0, k.b = start, 2
			k.fitted = time.Now().Add(-refitEvery + 50*time.Millisecond)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_, err = k.At(ctx, k.Beat()+2, Deck(1).Pause())
			if samples.Load() != 7 {
				t.Fatalf("refit took %d samples, want 7", samples.Load())
			}
			if tc.jump != 0 {
				if !errors.Is(err, ErrJumped) || sends.Load() != 0 {
					t.Fatalf("actual jump: err %v, sends %d", err, sends.Load())
				}
			} else if err != nil || sends.Load() != 1 {
				t.Fatalf("continuous fit: err %v, sends %d", err, sends.Load())
			}
		})
	}
}
