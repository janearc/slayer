package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/janearc/slayer/door"
	"github.com/janearc/slayer/slayerconfig"
)

// applySettings turns the settings file into SLAYER_* variables, as
// resolveSettings does, and keeps only whether that worked.
func applySettings() error {
	_, err := resolveSettings()
	return err
}

// resolveSettings reads the settings file and turns its path keys into
// SLAYER_* variables. An explicit environment value, including an empty
// value, always wins over the file.
func resolveSettings() (map[string]door.SettingSource, error) {
	exported, err := slayerconfig.Export()
	if err != nil {
		return nil, err
	}
	sources := make(map[string]door.SettingSource)
	for _, name := range exported {
		sources[name] = door.SourceConfig
	}
	return sources, nil
}

// validateConfiguredPaths preserves the path refusals for existing commands.
// The diagnostics report their own setting results in order.
func validateConfiguredPaths(sources map[string]door.SettingSource) error {
	for _, key := range []string{"SLAYER_SHELF", "SLAYER_CACHE", "SLAYER_RENDERS"} {
		if sources[key] == door.SourceConfig && !filepath.IsAbs(os.Getenv(key)) {
			return fmt.Errorf("%s must be an absolute path", key)
		}
	}
	return nil
}
