package main

import (
	"testing"

	"github.com/janearc/slayer/azazel/internal/queue"
)

// TestTheConfigSetsTheWorkersCPUCeiling: azazel-cpu-jobs, as
// SLAYER_AZAZEL_CPU_JOBS, is taken as the worker's ceiling.
func TestTheConfigSetsTheWorkersCPUCeiling(t *testing.T) {
	for _, value := range []string{"", "1", "24", "64"} {
		t.Setenv("SLAYER_AZAZEL_CPU_JOBS", value)
		if _, err := withCPUCeiling(queue.At("/q")); err != nil {
			t.Fatalf("%q refused: %v", value, err)
		}
	}
}

// anti-test of TestTheConfigSetsTheWorkersCPUCeiling: a ceiling that is
// not a whole number from 1 to 64 is refused.
func TestABadCPUCeilingIsRefused(t *testing.T) {
	for _, value := range []string{"0", "-3", "65", "many"} {
		t.Setenv("SLAYER_AZAZEL_CPU_JOBS", value)
		if _, err := withCPUCeiling(queue.At("/q")); err == nil {
			t.Fatalf("%q accepted", value)
		}
	}
}
