package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestGeneratedFilesAreCurrent(t *testing.T) {
	options, err := os.ReadFile("../../options.csv")
	if err != nil {
		t.Fatal(err)
	}
	summaries, err := os.ReadFile("../../summaries.csv")
	if err != nil {
		t.Fatal(err)
	}
	names, opts, err := Generate(options, summaries)
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string][]byte{"names.go": names, "options_gen.go": opts} {
		got, err := os.ReadFile("../../" + file)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("settings/%s is stale; run go generate in settings", file)
		}
	}
}

func TestParseRejects(t *testing.T) {
	const head = "name,category,kind,choices,unit,live\n"
	for name, tc := range map[string]struct{ options, summaries string }{
		"bad kind":         {head + "a,c,number,,,no\n", "name,summary\na,x\n"},
		"one choice":       {head + "a,c,choice,x,,no\n", "name,summary\na,x\n"},
		"choices on bool":  {head + "a,c,bool,yes|no,,no\n", "name,summary\na,x\n"},
		"bad live":         {head + "a,c,bool,,,maybe\n", "name,summary\na,x\n"},
		"no summary":       {head + "a,c,bool,,,no\n", "name,summary\n"},
		"extra summary":    {head + "a,c,bool,,,no\n", "name,summary\na,x\nb,y\n"},
		"long summary":     {head + "a,c,bool,,,no\n", "name,summary\na," + strings.Repeat("w ", 13) + "\n"},
		"duplicate":        {head + "a,c,bool,,,no\na,c,bool,,,no\n", "name,summary\na,x\n"},
		"bad header":       {"name,kind\n", "name,summary\n"},
		"value collision":  {head + "a,c,choice,x y|x-y,,no\n", "name,summary\na,x\n"},
		"name not ident":   {head + "a-b,c,bool,,,no\n", "name,summary\na-b,x\n"},
		"empty value name": {head + "a,c,choice,x|!,,no\n", "name,summary\na,x\n"},
	} {
		if _, _, err := Generate([]byte(tc.options), []byte(tc.summaries)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
