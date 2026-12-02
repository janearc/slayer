package manufacture

import "testing"

// FoliageOf says the binomial and the leaf habit a seasonal profile
// gives: the valley oak is Quercus lobata and drops its leaves, the holm
// oak is Quercus ilex and keeps them, and the alder names no species.
func TestFoliageOfSaysTheProfilesSpeciesAndHabit(t *testing.T) {
	for _, tc := range []struct {
		kind string
		want Foliage
	}{
		{"valley-oak", Foliage{Species: "Quercus lobata", Deciduous: true}},
		{"quercus-ilex", Foliage{Species: "Quercus ilex"}},
		{"alder", Foliage{Deciduous: true}},
	} {
		row, err := defaultPlantProfiles.NewPlant(tc.kind)
		if err != nil {
			t.Fatal(err)
		}
		if got := FoliageOf(row); got != tc.want {
			t.Errorf("%s: foliage %+v, want %+v", tc.kind, got, tc.want)
		}
	}
}

// the anti-test: a kind with no seasons has no foliage to say, and
// WithSeason still refuses it.
func TestAKindWithNoSeasonsHasNoFoliage(t *testing.T) {
	name, raw, err := EmbeddedPlantBook("conifer")
	if err != nil {
		t.Fatal(err)
	}
	book, err := ReadPlantBook("conifer", name, raw)
	if err != nil {
		t.Fatal(err)
	}
	row, err := book.New(PlantOptions{Species: "coast-redwood"})
	if err != nil {
		t.Fatal(err)
	}
	if got := FoliageOf(row); got != (Foliage{}) {
		t.Errorf("a coast redwood has foliage %+v", got)
	}
	if _, err := WithSeason(row, "winter"); err == nil {
		t.Error("a coast redwood took a season")
	}
}
