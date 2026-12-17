package vdjscript_test

import (
	"context"
	"testing"

	"github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/vdjtest"
)

func TestSetLoopDirectionWritesAndVerifiesLoopBackMode(t *testing.T) {
	s := vdjtest.NewServer()
	defer s.Close()
	s.Set("setting 'loopBackMode'", "yes")
	c, err := vdjscript.NewNetworkControl(s.URL, s.Token)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Apply(context.Background(), vdjscript.SetLoopDirection(vdjscript.LoopForward)); err != nil {
		t.Fatal(err)
	}
	if got := s.Get("setting 'loopBackMode'"); got != "no" {
		t.Fatalf("loopBackMode = %q, want no", got)
	}
	if err := vdjscript.SetLoopDirection("backwards").Err(); err == nil {
		t.Fatal("unknown direction accepted")
	}
}
