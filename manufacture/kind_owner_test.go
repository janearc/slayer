package manufacture

import (
	"strings"
	"testing"
)

// TestKindOwnerOfAKindWithNoFamily checks that a kind of manufacture's own
// says manufacture, which is the package that declares its row.
func TestKindOwnerOfAKindWithNoFamily(t *testing.T) {
	got, ok := KindOwner("log")
	if !ok || got != packagePath[kind]() {
		t.Fatalf("log: owner %q, %v", got, ok)
	}
}

// TestZeroKindHasNoOwner is the anti-test of the owner of a kind: a kind
// with no row names no package.
func TestZeroKindHasNoOwner(t *testing.T) {
	if got := (Kind{}).Owner(); got != "" {
		t.Fatalf("zero kind owner %q", got)
	}
}

// TestKindOwnerRefusesWhatIsNotInTheTable is the anti-test: a name the table
// does not hold has no owner, and is not given manufacture's by default.
func TestKindOwnerRefusesWhatIsNotInTheTable(t *testing.T) {
	if got, ok := KindOwner("no-such-kind"); ok || got != "" {
		t.Fatalf("no-such-kind: owner %q, %v", got, ok)
	}
}

// ownedByManufacture is whether an animal or human kind answers with
// manufacture's own package path, which is the answer of a row that names
// no owner. An animal kind is built by its family's package, and a human
// kind, whose names begin adult, by the primates package.
func ownedByManufacture(name string, how maker) bool {
	built := familyOf(how) == "animal" || strings.HasPrefix(name, "adult-")
	return built && ownerOf(how) == packagePath[kind]()
}

// unownedAnimal is a row that names no owner, as a new family row would be
// before it was given one.
type unownedAnimal struct{}

// made makes nothing; the row is only asked whose it is.
func (unownedAnimal) made(seed) (good, error) { return good{}, nil }

// TestEveryKindHasAnOwner checks that the table never answers with an empty
// path, which an unnamed maker type would give, and that no animal or human
// kind answers with manufacture's own.
func TestEveryKindHasAnOwner(t *testing.T) {
	rows, owners := table(), KindOwners()
	if len(owners) != len(rows) {
		t.Fatalf("%d owners for %d kinds", len(owners), len(rows))
	}
	for name, how := range rows {
		got := owners[name]
		if got == "" || got != ownerOf(how) {
			t.Errorf("%s: owner %q, want %q", name, got, ownerOf(how))
		}
		if ownedByManufacture(name, how) {
			t.Errorf("%s is built by a family package, not %s", name, got)
		}
	}
}

func TestKindOwnersReturnsAnIndependentMap(t *testing.T) {
	owners := KindOwners()
	owners["log"] = "changed"
	single, ok := KindOwner("log")
	if got := KindOwners()["log"]; !ok || got != single {
		t.Fatalf("log: owner %q, want %q", got, single)
	}
}

// TestAnAnimalWithNoOwnerAnswersManufacture is the anti-test of the check
// above: a human row with no owner is caught, and a kind of manufacture's
// own, which is rightly its own, is not.
func TestAnAnimalWithNoOwnerAnswersManufacture(t *testing.T) {
	if !ownedByManufacture("adult-torso-study", unownedAnimal{}) {
		t.Error("an adult kind with no owner was let through")
	}
	if ownedByManufacture("log", table()["log"]) {
		t.Error("a kind with no family was called an animal")
	}
}
