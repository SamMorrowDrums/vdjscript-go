package vdjscript

import (
	_ "embed"
	"sync"
)

//go:embed verbs.csv
var defaultVerbs string

//go:embed sections.csv
var defaultSections string

//go:embed impacts.csv
var defaultImpacts string

var loadDefault = sync.OnceValues(func() (*Catalogue, error) {
	c, err := ParseCatalogue(defaultVerbs, defaultSections)
	if err != nil {
		return nil, err
	}
	return c, c.SetImpacts(defaultImpacts)
})

// Default returns the bundled catalogue: every documented verb with its
// aliases, section, Impact and live-probe Status. Recorded readings that
// could identify an installation are redacted.
func Default() (*Catalogue, error) { return loadDefault() }
