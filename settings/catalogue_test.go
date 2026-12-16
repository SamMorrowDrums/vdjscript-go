package settings

import (
	_ "embed"
	"encoding/csv"
	"errors"
	"regexp"
	"strings"
	"testing"
)

//go:embed options.csv
var optionsCSV string

func TestOptionsCSVCoversNames(t *testing.T) {
	recs, err := csv.NewReader(strings.NewReader(optionsCSV)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(recs[0], ","); got != "name,category,kind,choices,unit,live" {
		t.Fatalf("header = %s", got)
	}
	rows := recs[1:]
	if len(rows) != len(Categories) {
		t.Fatalf("options.csv has %d rows, Categories has %d", len(rows), len(Categories))
	}
	opts := Options()
	for i, r := range rows {
		name := Name(r[0])
		if cat, ok := Categories[name]; !ok || cat != r[1] {
			t.Errorf("%s: category %q, Categories has %q", name, r[1], cat)
		}
		o, ok := Lookup(name)
		if !ok || opts[i].Name != name || string(o.Kind) != r[2] || strings.Join(o.Choices, "|") != r[3] || o.Unit != r[4] || o.Live != (r[5] == "yes") {
			t.Errorf("%s: catalogue %+v does not match options.csv %v", name, o, r)
		}
	}
}

func TestChoiceOptionsHaveChoices(t *testing.T) {
	for _, o := range Options() {
		if o.Kind == KindChoice && len(o.Choices) < 2 {
			t.Errorf("%s: %d choices", o.Name, len(o.Choices))
		}
		if o.Kind != KindChoice && len(o.Choices) > 0 {
			t.Errorf("%s: kind %s has choices", o.Name, o.Kind)
		}
	}
}

func TestSecretsAreSecret(t *testing.T) {
	sensitive := regexp.MustCompile(`(?i)password|username|^(internet|xiami)login$|accesscode|refreshcode|token|^guid|sprftk|videokey`)
	for _, o := range Options() {
		if sensitive.MatchString(string(o.Name)) && o.Kind != KindSecret {
			t.Errorf("%s looks sensitive but is kind %s", o.Name, o.Kind)
		}
	}
	for _, n := range []Name{InternetProxyPassword, TidalAccessCode2, TidalRefreshCode, SoundcloudAccessCode2, DeezerAccessCode, BroadcastVideoKey, Guid, Sprftk} {
		if o, _ := Lookup(n); o.Kind != KindSecret {
			t.Errorf("%s is kind %s", n, o.Kind)
		}
	}
}

func TestLookupReturnsCopy(t *testing.T) {
	o, _ := Lookup(StemsRealtimeSeparation)
	o.Choices[0] = "changed"
	if o, _ := Lookup(StemsRealtimeSeparation); o.Choices[0] != string(StemsRealtimeSeparationAlways) {
		t.Fatal("Lookup shares Choices with the catalogue")
	}
	if _, ok := Lookup("notAnOption"); ok {
		t.Fatal("Lookup found an unknown name")
	}
}

func TestChoice(t *testing.T) {
	for _, tc := range []struct {
		name  Name
		value string
		ok    bool
	}{
		{AutoKey, "yes", true},
		{AutoKey, "no", true},
		{AutoKey, "true", false},
		{AutoBPMMatch, string(AutoBPMMatchSmart), true},
		{AutoBPMMatch, "yes", false},
		{StemsRealtimeSeparation, "Reduced quality", true},
		{StemsRealtimeSeparation, "reduced quality", false},
		{GlobalQuantize, string(GlobalQuantizeQuarterBeat), true},
		{PitchRange, "12.0", true},
		{PitchRange, "wide", false},
		{StemsBleedMuteVocal, "0.5", true},
		{AutoGain, string(AutoGainAutoPlusRemember), true},
		{TidalAccessCode2, "anything", true},
	} {
		err := Choice(tc.name, tc.value)
		if (err == nil) != tc.ok {
			t.Errorf("Choice(%s, %q) = %v", tc.name, tc.value, err)
		}
		if err != nil && strings.Contains(err.Error(), tc.value) {
			t.Errorf("Choice(%s) error leaks the value: %v", tc.name, err)
		}
	}
	if err := Choice("notAnOption", "x"); !errors.Is(err, ErrUnknown) {
		t.Errorf("unknown name: %v", err)
	}
}
