package vdjscript

import "testing"

const (
	verbFixture    = "verb,network_control_status,official_description\ngoto,verified,Seek\nplay (or start),not probed,Start playback\n"
	sectionFixture = "section,first_verb\nTransport,goto\n"
)

func TestCatalogueBuildsSingleCommands(t *testing.T) {
	c, err := ParseCatalogue(verbFixture, sectionFixture)
	if err != nil {
		t.Fatal(err)
	}
	verb, ok := c.Lookup("START")
	if !ok || verb.Name != "play" || verb.Evidence != "not probed" {
		t.Fatalf("unexpected alias lookup: %+v", verb)
	}
	verb.Aliases[0] = "changed"
	if got, _ := c.Lookup("start"); got.Aliases[0] != "start" {
		t.Fatal("lookup exposed mutable catalogue data")
	}
	arg, err := Token("1000ms")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := c.DeckCommand(3, "goto", arg); err != nil || got != "deck 3 goto 1000ms" {
		t.Fatalf("deck command = %q, %v", got, err)
	}
	if _, err := c.Command("unknown"); err == nil {
		t.Fatal("accepted unknown command")
	}
	if _, err := Token("1 & play"); err == nil {
		t.Fatal("accepted script operator in a token")
	}
	if _, err := Text(`a" & play`); err == nil {
		t.Fatal("accepted a quotation escape in a text argument")
	}
}

func TestCatalogueRejectsMissingBoundary(t *testing.T) {
	if _, err := ParseCatalogue(verbFixture, sectionFixture+"Loop,loop\n"); err == nil {
		t.Fatal("accepted a missing section boundary")
	}
}

func TestDefaultContainsTheWholeReferenceSnapshot(t *testing.T) {
	c, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(c.Verbs()); got != 925 {
		t.Fatalf("got %d verbs, want 925", got)
	}
	alias, ok := c.Lookup("hotcue")
	if !ok || alias.Name != "hot_cue" || alias.Section != "Cues" {
		t.Fatalf("unexpected hotcue alias: %+v", alias)
	}
}
