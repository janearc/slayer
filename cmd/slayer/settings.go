package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/janearc/slayer/door"
	"github.com/janearc/slayer/slayerconfig"
)

func applySettings() error {
	_, err := resolveSettings()
	return err
}

// resolveSettings reads the settings file and turns its path keys into
// SLAYER_* variables. An explicit environment value, including an empty
// value, always wins over the file.
func resolveSettings() (map[string]door.SettingSource, error) {
	settings, found, err := slayerconfig.Read()
	if err != nil || !found {
		return nil, err
	}
	sources := make(map[string]door.SettingSource)
	for _, item := range []struct {
		key, value string
	}{
		{"SLAYER_SHELF", settings.Shelf}, {"SLAYER_CACHE", settings.Cache},
		{"SLAYER_RENDERS", settings.Renders}, {"SLAYER_TEAM", settings.Team},
		{"SLAYER_DATA", settings.Data}, {"SLAYER_SETS", settings.Sets},
	} {
		if item.value == "" {
			continue
		}
		if _, set := os.LookupEnv(item.key); set {
			continue
		}
		if err := os.Setenv(item.key, item.value); err != nil {
			return nil, err
		}
		sources[item.key] = door.SourceConfig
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
