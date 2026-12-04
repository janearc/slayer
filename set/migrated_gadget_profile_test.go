package set

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture"
)

func portableGadgetScene(recipe string) []byte {
	return []byte(fmt.Sprintf(`$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: portable gadget display
  setting: space
  light: none
  film: {width: 8, height: 8, rays: 1}
  cameras:
    gallery: {location: {at: [0, -20, 2]}, orientation: {look_at: [0, 0, 2]}}
  recipes:
    display: %s
  set:
    things:
      specimen: {recipe: display, seed: 1, complexity: quick, east: 0, north: 0}
  world: {unit: 1}
`, recipe))
}

func TestGadgetRecipeReadsPackagedAssemblyAndLibrary(t *testing.T) {
	scene, imported, err := ReadImported(filepath.Join(t.TempDir(), "display.yaml"),
		portableGadgetScene("{gadget-assembly: {file: '@builtin/propulsion/ge-lm2500.yaml', component: cutaway}}"))
	if err != nil || !imported {
		t.Fatalf("packaged assembly was not read: imported=%t, err=%v", imported, err)
	}
	sources, err := scene.ProfileSources()
	if err != nil || len(sources) != 0 {
		t.Fatalf("embedded assembly reported disk sidecars: %v, %v", sources, err)
	}
	builtin := scene.BuiltinProfileSources()
	for _, path := range []string{"propulsion/ge-lm2500.yaml", "propulsion/libraries/power-unit-hardware.yaml"} {
		data, err := fs.ReadFile(manufacture.GadgetAssemblyAssets(), path)
		if err != nil {
			t.Fatal(err)
		}
		if builtin[path] != sha256.Sum256(data) {
			t.Errorf("missing or incorrect digest for %s", path)
		}
	}
}

func TestGadgetRecipeRefusesUnknownAndNoncanonicalPackagedPaths(t *testing.T) {
	for _, file := range []string{"propulsion/no-such-assembly.yaml", "propulsion/libraries/../ge-lm2500.yaml"} {
		recipe := fmt.Sprintf("{gadget-assembly: {file: '@builtin/%s'}}", file)
		_, err := Read(filepath.Join(t.TempDir(), "display.yaml"), portableGadgetScene(recipe))
		if err == nil || !strings.Contains(err.Error(), "@builtin/"+file) {
			t.Errorf("%s: want a packaged-profile error, got %v", file, err)
		}
	}
}

func TestEngineRecipeReadsPackagedWideV12(t *testing.T) {
	scene, imported, err := ReadImported(filepath.Join(t.TempDir(), "display.yaml"),
		portableGadgetScene("{engine: {file: '@builtin/wide-v12.yaml', component: assembled-engine}}"))
	if err != nil || !imported {
		t.Fatalf("packaged Wide V12 was not read: imported=%t, err=%v", imported, err)
	}
	data, err := os.ReadFile("../manufacture/wide-v12.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if scene.BuiltinProfileSources()["wide-v12.yaml"] != sha256.Sum256(data) {
		t.Fatal("missing or incorrect Wide V12 digest")
	}
}

func TestMigratedGadgetStudySetsReadFromCompanion(t *testing.T) {
	for _, relative := range []string{"vehicles/power-gallery.yaml", "gadgets/propulsion/napier-deltic.yaml",
		"gadgets/propulsion/ge-lm2500.yaml", "gadgets/planetary-gearbox.yaml", "gadgets/wide-v12.yaml"} {
		t.Run(relative, func(t *testing.T) {
			file := movedSet(t, relative)
			raw, err := os.ReadFile(file)
			if os.IsNotExist(err) {
				t.Skipf("companion checkout lacks %s", file)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Read(file, raw); err != nil {
				t.Fatal(err)
			}
		})
	}
}
