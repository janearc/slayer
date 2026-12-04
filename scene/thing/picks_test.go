package thing

import (
	"fmt"
	"strings"
	"testing"
)

// TestBrokenPicksIdentifyTheAuthoringFault checks that bad embedded
// material settings fail with a useful startup diagnostic.
func TestBrokenPicksIdentifyTheAuthoringFault(t *testing.T) {
	const missing = "missing-test-pick"
	for _, check := range []struct {
		name, diagnostic string
		load             func()
	}{
		{"broken file", "picks.yaml", func() { readPicks([]byte("[")) }},
		{"absent name", missing, func() { pick(missing) }},
	} {
		t.Run(check.name, func(t *testing.T) {
			defer func() {
				got := recover()
				if !strings.Contains(fmt.Sprint(got), check.diagnostic) {
					t.Errorf("panic = %v, want diagnostic containing %q", got, check.diagnostic)
				}
			}()
			check.load()
		})
	}
}
