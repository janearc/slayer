package slayerconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeModelCompanionOverridesOnlyNativeKeys(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "config")
	native := filepath.Join(dir, NativeModelFile)
	t.Setenv("SLAYER_CONFIG", main)
	if err := os.WriteFile(main, []byte("sets /path/to/sets\nrash-layout-model main-layout\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(native, []byte("rash-planner-mode auto\nrash-planner-model native-planner\n"), 0600); err != nil {
		t.Fatal(err)
	}
	settings, found, err := Read()
	if err != nil || !found || settings.RashPlannerMode != "" {
		t.Fatalf("ordinary settings consumed a native companion: %+v, %v", settings, err)
	}
	settings, err = ReadNative(settings)
	if err != nil || settings.RashPlannerMode != "auto" || settings.RashPlannerModel != "native-planner" ||
		settings.RashLayoutModel != "main-layout" || settings.Sets != "/path/to/sets" {
		t.Fatalf("bad native companion overlay: %+v, %v", settings, err)
	}
	if err := os.WriteFile(native, []byte("sets /bad/path\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadNative(settings); err == nil || !strings.Contains(err.Error(), "sets") {
		t.Fatalf("native companion accepted a nonnative key: %v", err)
	}
}
