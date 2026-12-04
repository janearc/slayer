package set

import (
	"strings"
	"testing"
)

// TestSpeciesOwnersNamesTheFamilyPackage: a species the embedded books
// make is owned by its family's package, and a name no book has is not
// there.
func TestSpeciesOwnersNamesTheFamilyPackage(t *testing.T) {
	owners := SpeciesOwners()
	for species, suffix := range map[string]string{
		"orca":            "/mammals/whales",
		"harbor-seal":     "/mammals/pinnipeds",
		"humboldt-squid":  "/molluscs/squid",
		"allosaurus":      "/dinosaurs/theropods",
		"pacific-sardine": "/vertebrates/fishes",
	} {
		if got := owners[species]; !strings.HasSuffix(got, suffix) {
			t.Errorf("%s: owner %q, want a path ending %q", species, got,
				suffix)
		}
	}
	if owner, there := owners["no-such-species"]; there {
		t.Errorf("a species no book has is owned by %q", owner)
	}
}

func TestSpeciesOwnersReturnsIndependentMaps(t *testing.T) {
	first, second := SpeciesOwners(), SpeciesOwners()
	orca := second["orca"]
	first["orca"] = "changed"
	if got := second["orca"]; got != orca {
		t.Fatalf("changing one map changed another: %q, want %q", got, orca)
	}
	delete(second, "orca")
	if got := SpeciesOwners()["orca"]; got != orca || got == "" {
		t.Fatalf("changing a result changed the index: %q, want %q", got, orca)
	}
}
