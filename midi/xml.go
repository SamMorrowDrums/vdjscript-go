package midi

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"

	vdjscript "github.com/SamMorrowDrums/vdjscript-go"
)

// Device is the device name the definition and mapping share.
const Device = "VDJSCRIPTGO"

// DefaultPortName is the MIDI port Open uses by default: macOS's IAC
// Driver bus as it comes, "Bus 1".
const DefaultPortName = "IAC Driver Bus 1"

// DefaultDriverName is the MIDI device the checked-in definition matches.
// VirtualDJ matches a definition's driver name against the device ("IAC
// Driver"), not the port ("IAC Driver Bus 1"): on VirtualDJ 2026 only the
// definition naming "IAC Driver" attached. Keep a single IAC bus online,
// since every bus of the device matches.
const DefaultDriverName = "IAC Driver"

func attr(b *bytes.Buffer, k, v string) {
	b.WriteString(" " + k + `="`)
	_ = xml.EscapeText(b, []byte(v))
	b.WriteString(`"`)
}

func hex(n byte) string { return fmt.Sprintf("0x%02X", n) }

// Definition returns the VirtualDJ device definition for the controls,
// matching the MIDI device named driver (such as DefaultDriverName) in
// both directions.
func Definition(driver string, cs []Control) ([]byte, error) {
	if err := Validate(cs); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n<device")
	for _, kv := range [][2]string{
		{"name", Device}, {"author", "vdjscript-go"}, {"description", "vdjscript-go virtual controller"},
		{"version", "800"}, {"type", "MIDI"}, {"decks", fmt.Sprint(Decks)},
		{"drivername", driver}, {"drivernameout", driver},
		{"macdrivername", driver}, {"macdrivernameout", driver},
	} {
		attr(&b, kv[0], kv[1])
	}
	b.WriteString(">\n")
	for _, c := range cs {
		b.WriteString("  <")
		switch c.Kind {
		case Slider:
			b.WriteString("slider")
			attr(&b, "cc", hex(c.Number+32))
			attr(&b, "ccmsb", hex(c.Number))
			attr(&b, "ghost", "false")
		case Button:
			b.WriteString("button")
			attr(&b, "note", hex(c.Number))
		case LED:
			b.WriteString("led")
			attr(&b, "note", hex(c.Number))
		case Bar:
			b.WriteString("bar")
			attr(&b, "cc", hex(c.Number))
		case Jog:
			b.WriteString("jog")
			attr(&b, "cc", hex(c.Number))
			attr(&b, "zero", "0x40")
			attr(&b, "full", fmt.Sprint(JogFull))
		}
		attr(&b, "channel", fmt.Sprint(c.Channel))
		attr(&b, "name", c.Name)
		b.WriteString(" />\n")
	}
	b.WriteString("</device>\n")
	return b.Bytes(), nil
}

// NetworkControlRestart switches the Network Control master effect off and
// on again. After a VirtualDJ restart the effect can report active while
// its HTTP server is not listening; cycling it starts the server.
const NetworkControlRestart = "deck master effect_active 'Network Control' off & deck master effect_active 'Network Control' on"

// OnInit is the script the mapping runs when VirtualDJ attaches the
// controller (the mapper's ONINIT key). By default it restarts Network
// Control so HTTP comes back with MIDI. Set it to "" before generating
// files to map no ONINIT. Send RestartNetworkControl to do the same later
// over MIDI alone.
var OnInit = NetworkControlRestart

// Mapping returns the VirtualDJ mapping that gives each control its
// Action, plus OnInit.
func Mapping(cs []Control) ([]byte, error) {
	if err := Validate(cs); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n<mapper")
	attr(&b, "device", Device)
	attr(&b, "version", "800")
	b.WriteString(">\n")
	if OnInit != "" {
		b.WriteString("  <map")
		attr(&b, "value", "ONINIT")
		attr(&b, "action", OnInit)
		b.WriteString(" />\n")
	}
	for _, c := range cs {
		b.WriteString("  <map")
		attr(&b, "value", c.Name)
		attr(&b, "action", c.Action)
		b.WriteString(" />\n")
	}
	b.WriteString("</mapper>\n")
	return b.Bytes(), nil
}

// File names WriteFiles uses, relative to VirtualDJ's home folder.
var (
	DefinitionFile = filepath.Join("Devices", "vdjscript-go.xml")
	MappingFile    = filepath.Join("Mappers", Device+" - vdjscript-go.xml")
)

// WriteFiles writes the definition and mapping for the controls under
// dir, in Devices/ and Mappers/ as VirtualDJ expects. VirtualDJ reads
// them only when it starts.
func WriteFiles(dir, driver string, cs []Control) error {
	def, err := Definition(driver, cs)
	if err != nil {
		return err
	}
	mapping, err := Mapping(cs)
	if err != nil {
		return err
	}
	for name, data := range map[string][]byte{DefinitionFile: def, MappingFile: mapping} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Home returns VirtualDJ's home folder: ~/Library/Application
// Support/VirtualDJ on macOS when it exists, otherwise
// ~/Documents/VirtualDJ.
func Home() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	mac := filepath.Join(h, "Library", "Application Support", "VirtualDJ")
	if fi, err := os.Stat(mac); err == nil && fi.IsDir() {
		return mac, nil
	}
	return filepath.Join(h, "Documents", "VirtualDJ"), nil
}

// Install writes the default layout's files into VirtualDJ's home folder.
// Restart VirtualDJ to load them.
func Install(driver string) (dir string, err error) {
	dir, err = Home()
	if err != nil {
		return "", err
	}
	return dir, WriteFiles(dir, driver, Layout())
}

// RestartNetworkControl is NetworkControlRestart as an Action. A Port
// carries it, so it revives HTTP when only MIDI still works:
//
//	err := p.Send([]vdjscript.Action{midi.RestartNetworkControl})
var RestartNetworkControl = vdjscript.Script(NetworkControlRestart)
