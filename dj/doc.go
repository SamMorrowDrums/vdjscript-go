// Package dj is the arithmetic a program needs to decide and time DJ moves:
// keys and the Camelot wheel, tempo and pitch, beat phase, bars and
// phrases, crossfade and gain laws, loudness matching, beat-synced ramps
// and loop candidates.
//
// Everything here is a pure function with no VirtualDJ connection, so it
// serves any DJ software. Where a rule is a DJ convention rather than a
// mathematical identity it says so, with its source. Positions are in
// beats: a continuous number that grows by one per beat, as VirtualDJ's
// get_beatpos reports.
package dj
