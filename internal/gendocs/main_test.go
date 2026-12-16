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

func TestConstantsAreCurrent(t *testing.T) {
	c, err := vdjscript.Default()
	if err != nil {
		t.Fatal(err)
	}
	src, err := Constants(c)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../verbs_gen.go")
	if err != nil || string(got) != string(src) {
		t.Fatal("verbs_gen.go is stale; run go generate")
	}
}
