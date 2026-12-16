package main

import (
	"os"
	"testing"

	"github.com/SamMorrowDrums/vdjscript-go"
)

func TestVerbsPageIsCurrent(t *testing.T) {
	c, err := vdjscript.Default()
	if err != nil {
		t.Fatal(err)
	}
	for verb := range wrappers {
		if _, ok := c.Lookup(verb); !ok {
			t.Errorf("wrapper for unknown verb %q", verb)
		}
	}
	want, err := os.ReadFile("../../VERBS.md")
	if err != nil || string(want) != Render(c) {
		t.Fatal("VERBS.md is stale; run go generate")
	}
}
