//go:build darwin && cgo

package midi

import (
	"errors"
	"fmt"
	"testing"
)

func TestOpenExistingDoesNotCreateAMissingBus(t *testing.T) {
	name := fmt.Sprintf("vdjscript-go test absent bus %s", t.TempDir())
	p, err := OpenExisting(name)
	if p != nil {
		t.Cleanup(func() { _ = p.Close() })
	}
	if !errors.Is(err, ErrPortUnavailable) {
		t.Fatalf("OpenExisting on a missing bus = %v, want ErrPortUnavailable", err)
	}
}
