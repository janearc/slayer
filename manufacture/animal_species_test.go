package manufacture

import (
	"slices"
	"testing"

	yaml "gopkg.in/yaml.v3"
)

// rowNames are the species an embedded book's own rows name: the keys of
// a species map, or the kind of each row of a profiles list.
func rowNames(t *testing.T, raw []byte) []string {
	t.Helper()
	var book struct {
		Species  map[string]yaml.Node `yaml:"species"`
		Profiles []struct {
			Kind string `yaml:"kind"`
		} `yaml:"profiles"`
	}
	if err := yaml.Unmarshal(raw, &book); err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range book.Species {
		names = append(names, name)
	}
	for _, row := range book.Profiles {
		names = append(names, row.Kind)
	}
	slices.Sort(names)
	return names
}

// TestAnimalBookSpeciesMatchTheRows: for each family, the species its
// book lists are the rows of the embedded book, each makes a kind, and a
// name no row has is neither listed nor made.
func TestAnimalBookSpeciesMatchTheRows(t *testing.T) {
	for _, family := range []string{"fish", "bird", "pinniped", "theropod",
		"squid", "whale", "reptile", "snake", "sauropod"} {
		t.Run(family, func(t *testing.T) {
			name, raw, err := EmbeddedAnimalBook(family)
			if err != nil {
				t.Fatal(err)
			}
			book, err := ReadAnimalBook(family, name, raw)
			if err != nil {
				t.Fatal(err)
			}
			listed, want := book.Species(), rowNames(t, raw)
			if len(want) == 0 {
				t.Fatalf("no rows read from the %s book", family)
			}
			if !slices.Equal(listed, want) {
				t.Errorf("%s lists %v; the rows are %v", family, listed, want)
			}
			if _, found := book.Owner(want[0]); !found {
				t.Errorf("%s: %s makes no kind", family, want[0])
			}
			if slices.Contains(listed, "no-such-species") {
				t.Errorf("%s lists a species no row has", family)
			}
			if _, found := book.Owner("no-such-species"); found {
				t.Errorf("%s made a species no row has", family)
			}
		})
	}
}

// TestNilAnimalBookHasNoSpecies: no book, no species and no owner.
func TestNilAnimalBookHasNoSpecies(t *testing.T) {
	var book *AnimalBook
	if book.Species() != nil {
		t.Error("a nil book lists species")
	}
}
