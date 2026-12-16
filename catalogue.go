package vdjscript

import (
	"encoding/csv"
	"fmt"
	"strings"
	"unicode"
)

// Status is what live probing over Network Control found for a verb.
type Status string

const (
	// Verified means at least one form was run live and did what it should;
	// Evidence names the forms (other forms of the same verb may fail).
	Verified Status = "verified"
	// Fails means every probed form failed or had no effect.
	Fails Status = "fails"
	// NotProbed means the verb has not been run live. Global, browser,
	// recording and broadcast verbs are mostly in this group.
	NotProbed Status = "not probed"
)

// Impact says what a verb can change, so programs can decide what is safe
// to run: for example, never send AudienceImpact verbs from a test.
type Impact string

const (
	ReadImpact      Impact = "read"      // queries state only
	ScriptImpact    Impact = "script"    // script logic, variables and timing
	DeckImpact      Impact = "deck"      // one deck; heard only if that deck is audible
	AudienceImpact  Impact = "audience"  // master output, crossfader, sampler, automix
	MonitorImpact   Impact = "monitor"   // headphones, booth and prelisten
	LibraryImpact   Impact = "library"   // persists to tracks, playlists or the database (cues, saved loops, BPM)
	SettingsImpact  Impact = "settings"  // application configuration
	InterfaceImpact Impact = "interface" // browser, skin, windows and views
	HardwareImpact  Impact = "hardware"  // controllers and timecode; no effect without a device
	SystemImpact    Impact = "system"    // microphones, recording, broadcast, audio devices, the app itself
)

// Verb is a documented command, not a grant to run it. Evidence describes
// specific observed forms and is not an approval for live use.
type Verb struct {
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases,omitempty"`
	Section     string   `json:"section"`
	Description string   `json:"description,omitempty"`
	Impact      Impact   `json:"impact,omitempty"`
	Status      Status   `json:"status"`
	Evidence    string   `json:"evidence"`
}

func statusOf(evidence string) Status {
	e := strings.ToLower(evidence)
	switch {
	case strings.HasPrefix(e, "not probed"):
		return NotProbed
	case strings.Contains(e, "live ok") || strings.HasPrefix(e, "verified") || strings.HasPrefix(e, "returns true"):
		return Verified
	case strings.Contains(e, "live fail"):
		return Fails
	}
	return NotProbed
}

// SetImpacts assigns an Impact to verbs from a "verb,impact" CSV.
func (c *Catalogue) SetImpacts(impactCSV string) error {
	rows, err := inventoryRows(impactCSV, "verb,impact")
	if err != nil {
		return fmt.Errorf("vdjscript: impacts: %w", err)
	}
	for _, r := range rows {
		i, ok := c.byName[r[0]]
		if !ok {
			return fmt.Errorf("vdjscript: impact for unknown verb %q", r[0])
		}
		c.verbs[i].Impact = Impact(r[1])
	}
	return nil
}

// Coverage counts verbs by Status.
func (c *Catalogue) Coverage() map[Status]int {
	out := map[Status]int{}
	for _, v := range c.verbs {
		out[v.Status]++
	}
	return out
}

type Catalogue struct {
	verbs  []Verb
	byName map[string]int
}

// Verbs returns all canonical commands, including unverified ones.
func (c *Catalogue) Verbs() []Verb {
	result := make([]Verb, len(c.verbs))
	for i, v := range c.verbs {
		result[i] = v.clone()
	}
	return result
}

// Lookup resolves the canonical name or any official alias.
func (c *Catalogue) Lookup(name string) (Verb, bool) {
	i, ok := c.byName[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return Verb{}, false
	}
	return c.verbs[i].clone(), true
}

func (v Verb) clone() Verb {
	v.Aliases = append([]string(nil), v.Aliases...)
	return v
}

// Command constructs one documented command without executing it. Each
// Argument is a single script token. The catalogue cannot validate a verb's
// argument semantics, effect scope, or suitability for a live set.
func (c *Catalogue) Command(name string, args ...Argument) (string, error) {
	v, ok := c.Lookup(name)
	if !ok {
		return "", fmt.Errorf("vdjscript: unknown documented verb %q", name)
	}
	parts := make([]string, 1, len(args)+1)
	parts[0] = v.Name
	for _, arg := range args {
		if arg.script == "" {
			return "", fmt.Errorf("vdjscript: empty argument for %s", v.Name)
		}
		parts = append(parts, arg.script)
	}
	return strings.Join(parts, " "), nil
}

// DeckCommand prefixes one command with an explicit deck. This does not
// make global verbs deck-local.
func (c *Catalogue) DeckCommand(deck int, name string, args ...Argument) (string, error) {
	if deck < 1 {
		return "", fmt.Errorf("vdjscript: invalid deck %d", deck)
	}
	command, err := c.Command(name, args...)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("deck %d %s", deck, command), nil
}

type Argument struct{ script string }

// Token makes an unquoted word, number, or number with a unit such as +4,
// 33%, or 1000ms. It cannot contain script operators or whitespace.
func Token(s string) (Argument, error) {
	if s == "" || strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_+-.%") != "" {
		return Argument{}, fmt.Errorf("vdjscript: invalid command token %q", s)
	}
	return Argument{script: s}, nil
}

// Text makes one quoted literal argument, such as a plugin name.
func Text(s string) (Argument, error) {
	if strings.ContainsAny(s, "\"`\\") || strings.ContainsFunc(s, unicode.IsControl) {
		return Argument{}, fmt.Errorf("vdjscript: unsupported text argument")
	}
	return Argument{script: `"` + s + `"`}, nil
}

// ParseCatalogue loads a verb inventory and its section boundaries in
// reference order. It does not depend on a particular application or host.
func ParseCatalogue(verbCSV, sectionCSV string) (*Catalogue, error) {
	boundaries, err := inventoryRows(sectionCSV, "section,first_verb")
	if err != nil {
		return nil, fmt.Errorf("vdjscript: sections: %w", err)
	}
	rows, err := inventoryRows(verbCSV, "verb,network_control_status,official_description")
	if err != nil {
		return nil, fmt.Errorf("vdjscript: verbs: %w", err)
	}
	if len(rows) == 0 || len(boundaries) == 0 {
		return nil, fmt.Errorf("vdjscript: missing catalogue entries or section boundaries")
	}
	c := &Catalogue{byName: make(map[string]int)}
	next, section := 0, ""
	for _, row := range rows {
		name, aliases, hasAliases := strings.Cut(row[0], " (or ")
		var aliasList []string
		if hasAliases {
			text, ok := strings.CutSuffix(aliases, ")")
			if !ok {
				return nil, fmt.Errorf("vdjscript: invalid aliases in %q", row[0])
			}
			aliasList = strings.Split(text, " or ")
		}
		if next < len(boundaries) && name == boundaries[next][1] {
			section = boundaries[next][0]
			next++
		}
		if section == "" || strings.TrimSpace(row[1]) == "" {
			return nil, fmt.Errorf("vdjscript: missing section or evidence for %q", name)
		}
		for _, key := range append([]string{name}, aliasList...) {
			if key == "" || strings.Trim(key, "abcdefghijklmnopqrstuvwxyz0123456789_") != "" {
				return nil, fmt.Errorf("vdjscript: invalid verb name or alias %q", key)
			}
			if _, exists := c.byName[key]; exists {
				return nil, fmt.Errorf("vdjscript: duplicate verb name or alias %q", key)
			}
			c.byName[key] = len(c.verbs)
		}
		c.verbs = append(c.verbs, Verb{Name: name, Aliases: aliasList, Section: section, Description: row[2], Status: statusOf(row[1]), Evidence: row[1]})
	}
	if next != len(boundaries) {
		return nil, fmt.Errorf("vdjscript: missing or out-of-order section boundary %q", boundaries[next][1])
	}
	return c, nil
}

func inventoryRows(s, header string) ([][]string, error) {
	reader := csv.NewReader(strings.NewReader(s))
	reader.FieldsPerRecord = strings.Count(header, ",") + 1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != header {
		return nil, fmt.Errorf("expected inventory header %s", header)
	}
	return rows[1:], nil
}
