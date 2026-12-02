package set

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// coveringGadgets are the propulsion sets the tests read, one for each thing
// they check: two engines on the engine hardware library (l28e, whose drive
// the digest test changes, and vr38dett-nismo, whose library the freeze test
// changes), a turbine on the power unit library (j58), a radial engine on
// the radial library (shvetsov) and a ship's plant (mutsu). The other
// profiles are in manufacture/propulsion, where manufacture's tests read them.
var coveringGadgets = []string{"nissan-l28e", "nissan-vr38dett-nismo",
	"j58-power-unit", "shvetsov-ash-73tk-power-unit", "mutsu"}

// TestGadgetSetCopiesAreTheCoveringOnes checks that the folder holds the
// covering sets and no other, so that it does not grow a copy of every
// profile again.
func TestGadgetSetCopiesAreTheCoveringOnes(t *testing.T) {
	held, same := holdsOnlyTheCoveringSets(t, "testdata/propulsion")
	if !same {
		t.Fatalf("testdata/propulsion holds %v, want %v", held,
			slices.Sorted(slices.Values(coveringGadgets)))
	}
}

// holdsOnlyTheCoveringSets lists the sets a folder holds, by name and in
// order, and says whether they are the covering sets and no others.
func holdsOnlyTheCoveringSets(t *testing.T, directory string) ([]string, bool) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	var held []string
	for _, entry := range entries {
		held = append(held, strings.TrimSuffix(entry.Name(), ".yaml"))
	}
	slices.Sort(held)
	return held, slices.Equal(held, slices.Sorted(slices.Values(coveringGadgets)))
}

// TestGadgetSetCopiesRefuseAnExtraOrAMissingSet is the anti-test of the
// check above: a folder with a copy more than the covering sets, or one
// fewer, is not the covering sets.
func TestGadgetSetCopiesRefuseAnExtraOrAMissingSet(t *testing.T) {
	folder := t.TempDir()
	for _, name := range coveringGadgets {
		if err := os.WriteFile(filepath.Join(folder, name+".yaml"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, same := holdsOnlyTheCoveringSets(t, folder); !same {
		t.Fatal("a folder of exactly the covering sets was refused")
	}
	extra := filepath.Join(folder, "toyota-2jz-ge.yaml")
	if err := os.WriteFile(extra, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, same := holdsOnlyTheCoveringSets(t, folder); same {
		t.Error("a folder with an extra set was let through")
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(folder, "mutsu.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, same := holdsOnlyTheCoveringSets(t, folder); same {
		t.Error("a folder missing a covering set was let through")
	}
}

// TestGadgetMechanismProfilesAndSetsPassTheirSchemas reads each covering
// set and its profile: the profile passes the schema and the set resolves
// its three recipes.
func TestGadgetMechanismProfilesAndSetsPassTheirSchemas(t *testing.T) {
	const directory = "testdata/propulsion"
	const profileDirectory = "../manufacture/propulsion"
	const schemaFile = "../gadgets/assembly/gadget-assembly.schema.json"
	raw, err := os.ReadFile(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemaFile, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range coveringGadgets {
		study := filepath.Join(directory, name+".yaml")
		t.Run(filepath.Base(study), func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(profileDirectory, filepath.Base(study)))
			if err != nil {
				t.Fatal(err)
			}
			var candidate any
			if err := yaml.Unmarshal(raw, &candidate); err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(candidate); err != nil {
				t.Fatal(err)
			}
			scene, err := os.ReadFile(study)
			if err != nil {
				t.Fatal(err)
			}
			made, err := Read(study, scene)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"assembled", "cutaway", "exploded"} {
				row, ok := made.Recipe(name)
				if !ok || row.Kind() != manufacture.GadgetAssemblyKind || row.Digest() == "" {
					t.Fatal("unresolved recipe", name)
				}
			}
		})
	}
}

func TestGadgetMechanismProfileChangesSetDigest(t *testing.T) {
	const file = "testdata/propulsion/nissan-l28e.yaml"
	scene, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../manufacture/propulsion/nissan-l28e.yaml")
	if err != nil {
		t.Fatal(err)
	}
	digest := func(data []byte) string {
		t.Helper()
		read, err := ReadWithProfileAssets(file, scene, func(name string) (string, []byte, error) {
			if filepath.Base(name) == "nissan-l28e.yaml" {
				return "../manufacture/propulsion/nissan-l28e.yaml", data, nil
			}
			library := filepath.Join("../manufacture/propulsion/libraries", filepath.Base(name))
			raw, err := os.ReadFile(library)
			return library, raw, err
		})
		if err != nil {
			t.Fatal(err)
		}
		row, _ := read.Recipe("assembled")
		return row.Digest()
	}
	changed := []byte(strings.Replace(string(raw), "crank: {hz: 1}", "crank: {hz: 2}", 1))
	if digest(raw) == digest(changed) {
		t.Fatal("changed drive did not invalidate the recipe")
	}
}

func TestGadgetMechanismLibrariesChangeDigestAndFreezeTheirBytes(t *testing.T) {
	const scene = "testdata/propulsion/nissan-vr38dett-nismo.yaml"
	const profile = "../manufacture/propulsion/nissan-vr38dett-nismo.yaml"
	const library = "../manufacture/propulsion/libraries/engine-hardware.yaml"
	load := func(path string) []byte {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	source, mechanism, book := load(scene), load(profile), load(library)
	digest := func(contents []byte) string {
		t.Helper()
		read, err := ReadWithProfileAssets(scene, source, func(name string) (string, []byte, error) {
			if strings.HasSuffix(name, "/engine-hardware.yaml") {
				return library, contents, nil
			}
			if strings.HasSuffix(name, "/nissan-vr38dett-nismo.yaml") {
				return profile, mechanism, nil
			}
			t.Fatalf("unexpected dependency path %q", name)
			return "", nil, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		resources, err := read.ProfileSources()
		if err != nil || len(resources) != 2 || resources[library] != sha256.Sum256(contents) {
			t.Fatalf("library not frozen: %v %v", resources, err)
		}
		recipe, _ := read.Recipe("injector")
		return recipe.Digest()
	}
	updated := bytes.Replace(book, []byte("travel-m: 0.0011"), []byte("travel-m: 0.0012"), 1)
	if digest(book) == digest(updated) {
		t.Fatal("changed library did not invalidate the recipe")
	}
	if _, detected, err := ReadImported(scene, source); !detected || err != nil {
		t.Fatalf("assembly dependencies were not detected: %t %v", detected, err)
	}
}

func TestGadgetMechanismLibrariesAndPlanetaryExamplePassSchema(t *testing.T) {
	const schemaFile = "../gadgets/assembly/gadget-assembly.schema.json"
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(schemaFile + "#/$defs/library")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"engine-hardware.yaml", "opposed-diesel-hardware.yaml", "planetary.yaml", "power-unit-hardware.yaml", "radial-hardware.yaml"} {
		raw, err := os.ReadFile("../manufacture/propulsion/libraries/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var candidate any
		if err := yaml.Unmarshal(raw, &candidate); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(candidate); err != nil {
			t.Fatal(err)
		}
	}
	const path = "testdata/planetary-gearbox.yaml"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path, raw); err != nil {
		t.Fatal(err)
	}
}
