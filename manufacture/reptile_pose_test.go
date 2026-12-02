package manufacture

import (
	"bytes"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// pterosaurGroundName is the name of the material of the ground drawn
// under a standing pterosaur.
const pterosaurGroundName = "pterosaur-ground"

// hatzBookWith is the embedded reptile book with lines added to the
// pterosaur row, read.
func hatzBookWith(t *testing.T, lines string) (*ReptileProfiles, error) {
	t.Helper()
	file, raw := EmbeddedReptileBook()
	anchor := []byte("    phase: 0\n    fold: 0.5\n")
	if bytes.Count(raw, anchor) != 1 {
		t.Fatal("missing or repeated pterosaur row fixture")
	}
	changed := bytes.Replace(raw, anchor,
		[]byte("    phase: 0\n"+lines+"    fold: 0.5\n"), 1)
	return ReadReptileProfiles(file, changed)
}

// hatzParts is the detailed plain pterosaur a book makes, as scene things.
func hatzParts(t *testing.T, lines string) []thing.Thing {
	t.Helper()
	book, err := hatzBookWith(t, lines)
	if err != nil {
		t.Fatal(err)
	}
	row, err := book.NewHatzegopteryx("detailed-plain")
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	parts, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	return parts
}

// animalSpan is the width of the animal, without its ground, across the
// wings.
func animalSpan(parts []thing.Thing) float64 {
	low, high := 0.0, 0.0
	for _, part := range parts {
		if part.Material != nil && part.Material.Name == pterosaurGroundName {
			continue
		}
		box := part.Shape.Bounds()
		low, high = min(low, box.Min.Z), max(high, box.Max.Z)
	}
	return high - low
}

// hasGround reports whether any part is the ground of a standing animal.
func hasGround(parts []thing.Thing) bool {
	for _, part := range parts {
		if part.Material != nil && part.Material.Name == pterosaurGroundName {
			return true
		}
	}
	return false
}

// TestReptileRegistryStandingPterosaurFoldsItsWings checks that a profile
// that says standing reaches the made animal: it stands on ground with
// its wings folded, narrower than the flying animal of the same book.
func TestReptileRegistryStandingPterosaurFoldsItsWings(t *testing.T) {
	standing := hatzParts(t, "    standing: true\n")
	flying := hatzParts(t, "")
	if !hasGround(standing) || hasGround(flying) {
		t.Fatalf("ground: standing %v, flying %v",
			hasGround(standing), hasGround(flying))
	}
	if animalSpan(standing) >= animalSpan(flying) {
		t.Fatalf("standing span %v is not under flying span %v",
			animalSpan(standing), animalSpan(flying))
	}
}

// TestReptileRegistryGapeMovesOnlyTheJaw checks that a gape reaches the
// made animal and moves some of its parts, not all of them.
func TestReptileRegistryGapeMovesOnlyTheJaw(t *testing.T) {
	shut := hatzParts(t, "    standing: true\n")
	open := hatzParts(t, "    standing: true\n    gape: 0.6\n")
	if len(shut) != len(open) {
		t.Fatalf("%d parts shut, %d open", len(shut), len(open))
	}
	moved := 0
	for index := range shut {
		if shut[index].Shape.Bounds() != open[index].Shape.Bounds() {
			moved++
		}
	}
	if moved == 0 || moved >= len(shut)/2 {
		t.Fatalf("a gape moved %d of %d parts", moved, len(shut))
	}
}

// TestReptileRegistryRefusesWhatCannotStandOrGape is the anti-test: a
// gape out of range, and standing asked of a study that does not stand,
// are refused where the book is read or the kind is chosen.
func TestReptileRegistryRefusesWhatCannotStandOrGape(t *testing.T) {
	for _, gape := range []string{"-0.2", "2", ".nan"} {
		if _, err := hatzBookWith(t, "    gape: "+gape+"\n"); err == nil {
			t.Errorf("gape %s accepted", gape)
		}
	}
	book, err := hatzBookWith(t, "    standing: true\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, study := range []string{"", "composite", "cage", "density", "soaring"} {
		if _, err := book.NewHatzegopteryx(study); err == nil {
			t.Errorf("study %q accepted a standing pterosaur", study)
		}
	}
	if _, err := book.NewHatzegopteryx("detailed-silver"); err != nil {
		t.Errorf("a detailed study refused a standing pterosaur: %v", err)
	}
}
