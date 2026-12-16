package vdjscript

import (
	_ "embed"
	"sync"
)

//go:embed verbs.csv
var defaultVerbs string

//go:embed sections.csv
var defaultSections string

var loadDefault = sync.OnceValues(func() (*Catalogue, error) {
	return ParseCatalogue(defaultVerbs, defaultSections)
})

// Default returns the bundled reference names, aliases, and sections.
// It contains no installation-specific evidence or settings.
func Default() (*Catalogue, error) { return loadDefault() }
