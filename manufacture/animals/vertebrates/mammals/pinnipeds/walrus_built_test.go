package pinnipeds

import (
	"testing"

	"github.com/janearc/slayer/manufacture/geometry"
)

// builtWalrus is the default book's walrus at rest in a representation.
func builtWalrus(t *testing.T, representation string) *Walrus {
	t.Helper()
	profile, found := Default().Get("walrus")
	if !found {
		t.Fatal("the default book has no walrus")
	}
	walrus, err := NewWalrus(profile, "", representation)
	if err != nil {
		t.Fatal(err)
	}
	return walrus
}

// TestBuiltBoxHoldsEveryPart checks that the same number of things come
// out as from Build and that the box holds each part's box where it stands.
func TestBuiltBoxHoldsEveryPart(t *testing.T) {
	walrus := builtWalrus(t, "skin")
	made, err := walrus.Built()
	if err != nil {
		t.Fatal(err)
	}
	parts, err := walrus.Build()
	if err != nil {
		t.Fatal(err)
	}
	if len(made.Parts) != len(parts) || len(parts) == 0 {
		t.Fatalf("%d parts built, %d from Build", len(made.Parts), len(parts))
	}
	for index, part := range made.Parts {
		held := geometry.Transformed(part.Shape.Bounds(), part.At(0))
		if geometry.Enclosing(made.Bounds, held) != made.Bounds {
			t.Fatalf("part %d lies outside the box", index)
		}
	}
}

// TestBuiltServesEveryRepresentation is the anti-test of the empty case:
// the skeleton and the volumes make parts, so neither is refused as empty.
func TestBuiltServesEveryRepresentation(t *testing.T) {
	for _, representation := range []string{"bones", "volumes"} {
		made, err := builtWalrus(t, representation).Built()
		if err != nil || len(made.Parts) == 0 {
			t.Errorf("%s: %d parts, %v", representation, len(made.Parts), err)
		}
	}
}
