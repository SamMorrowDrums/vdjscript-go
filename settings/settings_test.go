package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = `<?xml version="1.0" encoding="UTF-8"?>
<settings>
	<audioConfig current="config 1">
		<setup name="config 1">
			<audio soundcard="default" />
		</setup>
	</audioConfig>
	<automation>
		<autoBPMMatch modified="yes">smart</autoBPMMatch>
		<keyMatching>standard</keyMatching>
		<smartLoop>yes</smartLoop>
		<recordFile />
	</automation>
	<controls>
		<pitchRange modified="yes">26.0</pitchRange>
		<loopDefault>4</loopDefault>
		<secretToken modified="yes">s3cr3t</secretToken>
	</controls>
</settings>
`

func TestSetRewritesOnlyTheOptionAndMarksItModified(t *testing.T) {
	f, err := Parse([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Set(KeyMatching, "fuzzy & <full>"); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(fixture, "<keyMatching>standard</keyMatching>",
		`<keyMatching modified="yes">fuzzy &amp; &lt;full&gt;</keyMatching>`, 1)
	if got := string(f.Bytes()); got != want {
		t.Fatalf("document:\n%s", got)
	}
	if o, _ := f.Get(KeyMatching); o.Value != "fuzzy & <full>" || !o.Modified || o.Category != "automation" {
		t.Fatalf("option %+v", o)
	}
}

func TestSelfClosingOptionsAndTypedValues(t *testing.T) {
	f, _ := Parse([]byte(fixture))
	if err := f.Set(RecordFile, "/tmp/a.mp3"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(f.Bytes()), `<recordFile modified="yes">/tmp/a.mp3</recordFile>`) {
		t.Fatalf("self-closing option not expanded:\n%s", f.Bytes())
	}
	if err := f.SetFloat(PitchRange, 8); err != nil {
		t.Fatal(err)
	}
	if err := f.SetFloat(LoopDefault, 8); err != nil {
		t.Fatal(err)
	}
	if err := f.SetBool(SmartLoop, false); err != nil {
		t.Fatal(err)
	}
	pr, _ := f.Get(PitchRange)
	ld, _ := f.Get(LoopDefault)
	on, _ := f.Bool(SmartLoop)
	if pr.Value != "8.0" || ld.Value != "8" || on {
		t.Fatalf("pitchRange %q loopDefault %q smartLoop %v", pr.Value, ld.Value, on)
	}
	if err := f.SetBool(KeyMatching, true); err == nil {
		t.Fatal("SetBool accepted a text option")
	}
}

func TestNestedBlocksAndUnknownOptionsAreNotEditable(t *testing.T) {
	f, _ := Parse([]byte(fixture))
	if _, ok := f.Get("setup"); ok {
		t.Fatal("nested audio setup exposed as an option")
	}
	if err := f.Set("noSuchOption", "x"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("Set unknown = %v", err)
	}
	if len(f.Entries()) != 7 {
		t.Fatalf("%d options", len(f.Entries()))
	}
}

func TestErrorsNeverIncludeValues(t *testing.T) {
	f, _ := Parse([]byte(fixture))
	_, err := f.Float("secretToken")
	if err == nil || strings.Contains(err.Error(), "s3cr3t") {
		t.Fatalf("error %v", err)
	}
}

func TestSaveBacksUpAndRefusesAFileChangedOnDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.xml")
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.SetBool(SmartLoop, false); err != nil {
		t.Fatal(err)
	}
	if err := f.Save(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path + ".bak"); string(b) != fixture {
		t.Fatal("backup does not hold the previous file")
	}
	g, _ := Open(path)
	if v, _ := g.Bool(SmartLoop); v {
		t.Fatal("saved value not on disk")
	}
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil { // VirtualDJ rewrote it
		t.Fatal(err)
	}
	_ = f.SetBool(SmartLoop, true)
	if err := f.Save(); !errors.Is(err, ErrChanged) {
		t.Fatalf("Save over a changed file = %v", err)
	}
}

func TestParsesARealInstallation(t *testing.T) {
	path, err := DefaultPath()
	if err != nil {
		t.Skip("no VirtualDJ installation")
	}
	f, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range f.Entries() {
		if err := f.Set(o.Name, o.Value); err != nil {
			t.Fatalf("round trip %q: %v", o.Name, err)
		}
	}
	if _, ok := f.Get(KeyMatching); !ok {
		t.Fatal("keyMatching missing")
	}
}
