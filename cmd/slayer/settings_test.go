package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/janearc/slayer/door"
)

func TestSlayerSettingsRespectEnvironment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte("shelf /configured/shelf\ncache /configured/cache\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", path)
	t.Setenv("SLAYER_SHELF", "/explicit/shelf")
	t.Setenv("SLAYER_CACHE", "to-be-unset")
	if err := os.Unsetenv("SLAYER_CACHE"); err != nil {
		t.Fatal(err)
	}
	if err := applySettings(); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("SLAYER_SHELF"); got != "/explicit/shelf" {
		t.Fatal(got)
	}
	if got := os.Getenv("SLAYER_CACHE"); got != "/configured/cache" {
		t.Fatal(got)
	}
}

func TestSettingsResolveDataAndSetsFromConfigAndReportOrigins(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(configPath, []byte("data /configured/data\nsets github.com/owner/sets@v1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", configPath)
	t.Setenv("SLAYER_DATA", "restore-after-test")
	t.Setenv("SLAYER_SETS", "restore-after-test")
	for _, key := range []string{"SLAYER_DATA", "SLAYER_SETS"} {
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	sources, err := resolveSettings()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SLAYER_DATA") != "/configured/data" ||
		os.Getenv("SLAYER_SETS") != "github.com/owner/sets@v1" ||
		sources["SLAYER_DATA"] != door.SourceConfig || sources["SLAYER_SETS"] != door.SourceConfig {
		t.Fatalf("configuration sources: %v", sources)
	}
}

// TestSettingsSetTheQueueForAzazel: slayer turns the queue key into
// SLAYER_QUEUE by the same list azazel reads.
func TestSettingsSetTheQueueForAzazel(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(configPath, []byte("queue /configured/queue\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", configPath)
	t.Setenv("SLAYER_QUEUE", "restore-after-test")
	if err := os.Unsetenv("SLAYER_QUEUE"); err != nil {
		t.Fatal(err)
	}
	sources, err := resolveSettings()
	if err != nil || os.Getenv("SLAYER_QUEUE") != "/configured/queue" ||
		sources["SLAYER_QUEUE"] != door.SourceConfig {
		t.Fatalf("queue %q, sources %v, %v", os.Getenv("SLAYER_QUEUE"), sources, err)
	}
}

func TestSettingsNeverReplaceExplicitEmptyEnvironment(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(configPath, []byte("data /configured/data\nsets /configured/sets\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", configPath)
	t.Setenv("SLAYER_DATA", "/environment/data")
	t.Setenv("SLAYER_SETS", "")
	sources, err := resolveSettings()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SLAYER_DATA") != "/environment/data" || os.Getenv("SLAYER_SETS") != "" ||
		sources["SLAYER_DATA"] != "" || sources["SLAYER_SETS"] != "" {
		t.Fatalf("environment sources: %v", sources)
	}
}
