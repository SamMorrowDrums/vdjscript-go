// Package vdjscript controls VirtualDJ through its Network Control plugin
// with typed, composable, read-back-verified actions.
//
// Build actions from a Deck (Deck(1).Play(), Deck(2).SetStem(Bass, 0)) or
// the global mixer (SetCrossfader). Send them with NetworkControl.Do, which
// sends them as one script in one round trip, or NetworkControl.Apply,
// which also confirms each one by read-back. Read state with State, Mixer,
// HotCue, EffectLayout and QueryMany, each one round trip.
//
// Units are consistent: sliders are fractions from 0 to 1 (0.5 is
// centre), tempo is a percentage of the record's own tempo, times are
// time.Duration, and beats are grid beats (negative before beat 0).
//
// VirtualDJ handles one request at a time, about 16-24 ms each on
// loopback, so batch reads and chain actions rather than issuing parallel
// requests. The vdjtest package provides an in-memory stand-in for tests,
// and cmd/vdjvalidate checks every control against a live installation.
package vdjscript

//go:generate go run ./internal/gendocs
