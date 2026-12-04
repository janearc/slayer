package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompanionSetsUsesSlayerSettings(t *testing.T) {
	directory := t.TempDir()
	config := filepath.Join(directory, "config")
	library := filepath.Join(directory, "slayer-sets")
	if err := os.WriteFile(config, []byte("sets "+library+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", config)
	t.Setenv("SLAYER_SETS", "")
	if got, err := companionSets(); err != nil || got != "" {
		t.Fatalf("empty setting override = %q, %v", got, err)
	}
	if err := os.Unsetenv("SLAYER_SETS"); err != nil {
		t.Fatal(err)
	}
	if got, err := companionSets(); err != nil || got != library {
		t.Fatalf("configured library = %q, %v", got, err)
	}
}
