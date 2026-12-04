package set_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/janearc/slayer/set"
)

func TestImprovSummitScenesReadConiferProfiles(t *testing.T) {
	for _, fixture := range []struct {
		name     string
		external bool
	}{
		{"../improv/cloudsea/cloudsea.yaml", false},
		{"searching/studies/summit-interior.yaml", true},
		{"searching/studies/summit-reference.yaml", true},
	} {
		t.Run(filepath.Base(filepath.Dir(fixture.name))+"/"+filepath.Base(fixture.name), func(t *testing.T) {
			name := fixture.name
			if fixture.external {
				name = movedSet(t, name)
			}
			raw, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			scene, has, err := set.ReadImported(name, raw)
			if err != nil || !has {
				t.Fatalf("profile snapshot: %v", err)
			}
			for id, species := range map[string]string{"redwoods": "coast-redwood", "sequoias": "giant-sequoia"} {
				recipe, ok := scene.Recipe(id)
				if !ok || !recipe.IsPlant() || recipe.PlantFamily() != "conifer" || recipe.PlantSpecies() != species {
					t.Fatalf("%s did not retain the %s profile", id, species)
				}
				if _, err := recipe.Construction(); err != nil {
					t.Fatalf("%s: %v", id, err)
				}
			}
			sources, err := scene.ProfileSources()
			wantExternal := 1
			if fixture.external {
				wantExternal = 0
				if _, ok := scene.BuiltinProfileSources()["plant:conifer"]; !ok {
					t.Fatal("the companion set did not pin the built-in conifer book")
				}
				requireScenePins(t, filepath.Join(filepath.Dir(name), "..", "sources.yaml"),
					"usgs-kilauea-2019-dem", "svs-moon-kit-color")
			}
			if err != nil || len(sources) != wantExternal {
				t.Fatalf("shared conifer book: %v, %v", sources, err)
			}
		})
	}
}
