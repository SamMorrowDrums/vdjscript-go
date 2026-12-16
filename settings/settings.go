// Package settings reads and edits VirtualDJ's settings.xml offline, while
// VirtualDJ is closed.
//
// Settings shape live performance: key matching, auto BPM match, quantize,
// pitch range, what resets on load. VirtualDJ rewrites settings.xml when it
// exits, so edits made while it runs are lost; change a running instance
// through Network Control (vdjscript.NetworkControl.SetSetting) instead.
//
// Edits are byte-preserving: only the changed option's text (and its
// modified marker) is rewritten, so unknown options, comments and layout
// survive. Values can include account tokens; this package never puts
// option values in error messages.
//
// The catalogue describes every known Name: Lookup and Options report its
// Kind, the exact strings VirtualDJ writes for a choice (with a typed
// constant per value, such as StemsRealtimeSeparationOnDemand), a unit, and
// whether it is Live, i.e. changes playback or mixing during a set. Choice
// validates a value before it is written. The catalogue is generated from
// options.csv and summaries.csv.
package settings

//go:generate go run ./internal/gen

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Name is an option's element name, such as KeyMatching ("keyMatching").
type Name string

// Entry is one setting as stored in a file: an element directly inside a
// category. See Option for what the catalogue knows about each name.
type Entry struct {
	Category string
	Name     Name
	Value    string
	// Modified is VirtualDJ's marker for a value changed from its default.
	Modified bool
}

type span struct {
	opt                  Entry
	start, open, closeAt int // tag start, end of start tag, start of end tag
	selfClosing          bool
}

// File is a parsed settings.xml.
type File struct {
	path     string
	original []byte
	data     []byte
	options  []span
	index    map[Name]int
}

// ErrUnknown is returned for an option the file does not contain.
var ErrUnknown = errors.New("settings: unknown option")

// ErrChanged is returned by Save when the file on disk changed after Open,
// for example because VirtualDJ was running and rewrote it.
var ErrChanged = errors.New("settings: file changed on disk since it was opened")

// DefaultPath returns the first existing settings.xml in VirtualDJ's usual
// home folders for this OS.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	var dirs []string
	switch runtime.GOOS {
	case "darwin":
		dirs = []string{filepath.Join(home, "Library", "Application Support", "VirtualDJ"), filepath.Join(home, "Documents", "VirtualDJ")}
	case "windows":
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			dirs = append(dirs, filepath.Join(local, "VirtualDJ"))
		}
		dirs = append(dirs, filepath.Join(home, "AppData", "Local", "VirtualDJ"), filepath.Join(home, "Documents", "VirtualDJ"))
	default:
		dirs = []string{filepath.Join(home, "Documents", "VirtualDJ")}
	}
	for _, d := range dirs {
		p := filepath.Join(d, "settings.xml")
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("settings: no settings.xml in %s", strings.Join(dirs, ", "))
}

// Open reads and parses a settings file.
func Open(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := Parse(data)
	if err != nil {
		return nil, err
	}
	f.path = path
	return f, nil
}

// Parse parses settings.xml content. The data is copied.
func Parse(data []byte) (*File, error) {
	f := &File{original: bytes.Clone(data), data: bytes.Clone(data)}
	if err := f.reindex(); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *File) reindex() error {
	dec := xml.NewDecoder(bytes.NewReader(f.data))
	var stack []string
	var cur *span
	nested := map[int]bool{}
	f.options, f.index = nil, map[Name]int{}
	for {
		off := int(dec.InputOffset())
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("settings: invalid XML near byte %d: %w", off, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			stack = append(stack, t.Name.Local)
			switch len(stack) {
			case 1:
				if t.Name.Local != "settings" {
					return errors.New("settings: root element is not <settings>")
				}
			case 3:
				s := span{opt: Entry{Category: stack[1], Name: Name(t.Name.Local)}, start: off, open: int(dec.InputOffset())}
				for _, a := range t.Attr {
					if a.Name.Local == "modified" && a.Value == "yes" {
						s.opt.Modified = true
					}
				}
				s.selfClosing = bytes.HasSuffix(bytes.TrimRight(f.data[off:s.open], " \t\r\n"), []byte("/>"))
				f.options = append(f.options, s)
				cur = &f.options[len(f.options)-1]
			case 4:
				nested[len(f.options)-1] = true
			}
		case xml.CharData:
			if len(stack) == 3 && cur != nil {
				cur.opt.Value += string(t)
			}
		case xml.EndElement:
			if len(stack) == 3 && cur != nil {
				if cur.selfClosing {
					cur.closeAt = cur.open
				} else {
					cur.closeAt = off
				}
				cur = nil
			}
			stack = stack[:len(stack)-1]
		}
	}
	kept := f.options[:0]
	for i, s := range f.options {
		if nested[i] {
			continue // structured blocks such as audio setups are not simple options
		}
		if _, dup := f.index[s.opt.Name]; dup {
			return fmt.Errorf("settings: option %q appears twice", s.opt.Name)
		}
		f.index[s.opt.Name] = len(kept)
		kept = append(kept, s)
	}
	f.options = kept
	return nil
}

// Entries lists every simple option in file order.
func (f *File) Entries() []Entry {
	out := make([]Entry, len(f.options))
	for i, s := range f.options {
		out[i] = s.opt
	}
	return out
}

// Get returns an option.
func (f *File) Get(name Name) (Entry, bool) {
	i, ok := f.index[name]
	if !ok {
		return Entry{}, false
	}
	return f.options[i].opt, true
}

// Bool reads a yes/no option.
func (f *File) Bool(name Name) (bool, error) {
	o, ok := f.Get(name)
	if !ok {
		return false, fmt.Errorf("%w %q", ErrUnknown, name)
	}
	switch o.Value {
	case "yes":
		return true, nil
	case "no":
		return false, nil
	}
	return false, fmt.Errorf("settings: %q is not a yes/no option", name)
}

// Float reads a numeric option.
func (f *File) Float(name Name) (float64, error) {
	o, ok := f.Get(name)
	if !ok {
		return 0, fmt.Errorf("%w %q", ErrUnknown, name)
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(o.Value), 64)
	if err != nil {
		return 0, fmt.Errorf("settings: %q is not numeric", name)
	}
	return v, nil
}

// SetBool writes a yes/no option.
func (f *File) SetBool(name Name, v bool) error {
	if _, err := f.Bool(name); err != nil {
		return err
	}
	if v {
		return f.Set(name, "yes")
	}
	return f.Set(name, "no")
}

// SetFloat writes a numeric option, keeping the decimals the file uses.
func (f *File) SetFloat(name Name, v float64) error {
	if _, err := f.Float(name); err != nil {
		return err
	}
	o, _ := f.Get(name)
	prec := -1
	if _, frac, ok := strings.Cut(strings.TrimSpace(o.Value), "."); ok {
		prec = len(frac)
	} else if v == float64(int64(v)) {
		prec = 0
	}
	return f.Set(name, strconv.FormatFloat(v, 'f', prec, 64))
}

// Set writes an option's text and marks it modified. It does not add
// options the file lacks: VirtualDJ writes every option it knows about.
func (f *File) Set(name Name, value string) error {
	i, ok := f.index[name]
	if !ok {
		return fmt.Errorf("%w %q", ErrUnknown, name)
	}
	if strings.ContainsFunc(value, func(r rune) bool { return r < 0x20 && r != '\t' }) {
		return fmt.Errorf("settings: value for %q contains control characters", name)
	}
	s := f.options[i]
	var esc bytes.Buffer
	_ = xml.EscapeText(&esc, []byte(value))
	tag := strings.TrimSuffix(strings.TrimRight(string(f.data[s.start:s.open]), " \t\r\n"), ">")
	if s.selfClosing {
		tag = strings.TrimRight(strings.TrimSuffix(tag, "/"), " ")
	}
	if !s.opt.Modified {
		tag += ` modified="yes"`
	}
	var b bytes.Buffer
	b.Write(f.data[:s.start])
	b.WriteString(tag + ">")
	b.Write(esc.Bytes())
	if s.selfClosing {
		b.WriteString("</" + string(name) + ">")
		b.Write(f.data[s.open:])
	} else {
		b.Write(f.data[s.closeAt:])
	}
	prev := f.data
	f.data = b.Bytes()
	if err := f.reindex(); err != nil {
		f.data = prev
		_ = f.reindex()
		return err
	}
	if got, _ := f.Get(name); got.Value != value {
		f.data = prev
		_ = f.reindex()
		return fmt.Errorf("settings: %q did not read back after editing", name)
	}
	return nil
}

// Bytes returns the edited document.
func (f *File) Bytes() []byte { return bytes.Clone(f.data) }

// Save atomically replaces the file it was opened from, after copying the
// previous content to settings.xml.bak. It fails with ErrChanged if the
// file changed on disk since Open. Close VirtualDJ first.
func (f *File) Save() error {
	if f.path == "" {
		return errors.New("settings: Save needs a File from Open; use Bytes")
	}
	disk, err := os.ReadFile(f.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(disk, f.original) {
		return ErrChanged
	}
	info, err := os.Stat(f.path)
	if err != nil {
		return err
	}
	if err := writeAtomic(f.path+".bak", disk, info.Mode().Perm()); err != nil {
		return fmt.Errorf("settings: backup: %w", err)
	}
	if err := writeAtomic(f.path, f.data, info.Mode().Perm()); err != nil {
		return err
	}
	f.original = bytes.Clone(f.data)
	return nil
}

func writeAtomic(path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".settings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), perm)
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
