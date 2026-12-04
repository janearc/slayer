package seasonal

import (
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// speciesLine starts the line a row says its species on.
const speciesLine = "  species: "

// withoutSpecies removes the species key from block and inline profile rows.
func withoutSpecies(t *testing.T, book []byte) []byte {
	t.Helper()
	var document struct {
		Profiles []yaml.Node `yaml:"profiles"`
	}
	if err := yaml.Unmarshal(book, &document); err != nil {
		t.Fatal(err)
	}
	for i := range document.Profiles {
		row := &document.Profiles[i]
		for k := 0; k < len(row.Content); k += 2 {
			if row.Content[k].Value == "species" {
				row.Content = append(row.Content[:k], row.Content[k+2:]...)
				break
			}
		}
	}
	raw, err := yaml.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// authoredOnly is a profile without what a read of a book adds to it:
// the policy and the store of cells, which differ from one read to the
// next and are not what the book says.
func authoredOnly(profile Profile) Profile {
	profile.policy, profile.cells = nil, nil
	if profile.Roots != nil {
		roots := *profile.Roots
		roots.policy = nil
		profile.Roots = &roots
	}
	return profile
}

// Naming a row's species changes nothing else of the row: with every
// species line taken out of the book, each profile reads the same in
// every other field, so every plant is made as it was.
func TestASpeciesChangesNothingElseOfARow(t *testing.T) {
	book, err := Read("profiles.yaml", withoutSpecies(t, raw), testPolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(book.profiles) != len(plantProfiles) {
		t.Fatalf("%d rows without species, %d with", len(book.profiles),
			len(plantProfiles))
	}
	for name, profile := range plantProfiles {
		before, found := book.profiles[name]
		if !found {
			t.Fatalf("%s is not in the book without species", name)
		}
		if before.Species != "" {
			t.Fatalf("%s retains species %q after removing its key", name, before.Species)
		}
		profile.Species = ""
		if !reflect.DeepEqual(authoredOnly(profile), authoredOnly(before)) {
			t.Errorf("%s reads differently once it names its species", name)
		}
	}
}

// The rows whose kind is a binomial, and the valley oak, name it; the
// rows named for a genus, a habit or a name two species share do not.
func TestTheRowsThatNameTheirSpecies(t *testing.T) {
	want := map[string]string{
		"valley-oak":       "Quercus lobata",
		"kandelia-obovata": "Kandelia obovata",
		"quercus-ilex":     "Quercus ilex",
		"salix-alba":       "Salix alba",
		"alder":            "",
		"poplar":           "",
		"manzanita":        "",
		"chaparral-brush":  "",
		"joshua-tree":      "",
	}
	for name, species := range want {
		if got := plantProfiles[name].Species; got != species {
			t.Errorf("%s names species %q, want %q", name, got, species)
		}
	}
}

// the anti-test: a species is text, and a row that says one as a list or
// a map is refused, as any other ill-typed field is.
func TestASpeciesThatIsNotTextIsRefused(t *testing.T) {
	for _, said := range []string{"[Quercus, lobata]", "{genus: Quercus}"} {
		book := strings.Replace(string(raw), speciesLine+"Quercus lobata",
			speciesLine+said, 1)
		if _, err := Read("profiles.yaml", []byte(book), testPolicy); err == nil {
			t.Errorf("species: %s was taken", said)
		}
	}
}
