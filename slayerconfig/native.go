package slayerconfig

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/janearc/puzzlemouth/config"
)

// NativeModelFile names the optional native-only companion alongside the
// effective config. Older releases can still read the main config alone.
const NativeModelFile = "native-models"

type nativeModelSettings struct {
	PlannerMode     string `config:"rash-planner-mode,1" help:"native planner mode auto, always or off"`
	PlannerEndpoint string `config:"rash-planner-endpoint,1" help:"loopback native planner endpoint"`
	PlannerModel    string `config:"rash-planner-model,1" help:"native planner model ID"`
	LayoutEndpoint  string `config:"rash-layout-endpoint,1" help:"loopback local placement endpoint"`
	LayoutModel     string `config:"rash-layout-model,1" help:"local placement model ID"`
}

// ReadNative overlays the native model companion on already-read settings.
// Keys omitted in the companion keep their value from the main file.
func ReadNative(settings Settings) (Settings, error) {
	main, err := Path()
	if err != nil {
		return settings, err
	}
	name := filepath.Join(filepath.Dir(main), NativeModelFile)
	raw, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	schema, err := config.NewSchema[nativeModelSettings]()
	if err != nil {
		return settings, err
	}
	values := nativeModelSettings{
		PlannerMode: settings.RashPlannerMode, PlannerEndpoint: settings.RashPlannerEndpoint,
		PlannerModel: settings.RashPlannerModel, LayoutEndpoint: settings.RashLayoutEndpoint,
		LayoutModel: settings.RashLayoutModel,
	}
	if err := schema.Read(name, raw, &values); err != nil {
		return settings, err
	}
	settings.RashPlannerMode, settings.RashPlannerEndpoint = values.PlannerMode, values.PlannerEndpoint
	settings.RashPlannerModel, settings.RashLayoutEndpoint = values.PlannerModel, values.LayoutEndpoint
	settings.RashLayoutModel = values.LayoutModel
	return settings, nil
}
