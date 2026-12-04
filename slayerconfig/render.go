package slayerconfig

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/janearc/puzzlemouth/config"
)

// RenderPreferencesFile names the optional companion read by Slash when
// it submits a CPU render.
const RenderPreferencesFile = "render-preferences"

// RenderPreferences holds per-job rendering preferences. Missing fields
// leave the worker's defaults available.
type RenderPreferences struct {
	CPUWorkers string `config:"render-cpu-workers,1" help:"CPU render workers per job, 1 through 1024"`
}

// ReadRenderPreferences reads only the rendering companion so older
// Slayer releases can continue to share the main config.
func ReadRenderPreferences() (RenderPreferences, error) {
	var preferences RenderPreferences
	main, err := Path()
	if err != nil {
		return preferences, err
	}
	name := filepath.Join(filepath.Dir(main), RenderPreferencesFile)
	raw, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return preferences, nil
	}
	if err != nil {
		return preferences, err
	}
	schema, err := config.NewSchema[RenderPreferences]()
	if err != nil {
		return preferences, err
	}
	err = schema.Read(name, raw, &preferences)
	return preferences, err
}
