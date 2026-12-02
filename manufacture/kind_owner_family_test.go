package manufacture

import (
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture/animals/vertebrates/mammals/primates"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles/crocodylians"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles/pliosaurs"
)

// TestKindOwnerNamesTheFamilyPackage checks that every adult human kind
// says the primates package built it, and that the answer is the package's
// own import path.
func TestKindOwnerNamesTheFamilyPackage(t *testing.T) {
	want := packagePath[primates.Human]()
	if !strings.HasSuffix(want, "/mammals/primates") {
		t.Fatalf("primates path %q", want)
	}
	seen := 0
	for _, name := range KindNames() {
		if !strings.HasPrefix(name, "adult-human-") && !strings.HasPrefix(name, "adult-chest-") {
			continue
		}
		seen++
		if got, ok := KindOwner(name); !ok || got != want {
			t.Errorf("%s: owner %q, %v; want %q", name, got, ok, want)
		}
	}
	if seen == 0 {
		t.Fatal("the table has no adult human kind")
	}
}

// TestPackageOfFuncIsTheDeclaringPackage checks the owner of the packages
// that offer functions and no types.
func TestPackageOfFuncIsTheDeclaringPackage(t *testing.T) {
	if got := packageOfFunc(pliosaurs.NewComposite); !strings.HasSuffix(got, "/reptiles/pliosaurs") {
		t.Errorf("pliosaurs: %q", got)
	}
	if got := packageOfFunc(crocodylians.NewCrocodylian); !strings.HasSuffix(got, "/reptiles/crocodylians") {
		t.Errorf("crocodylians: %q", got)
	}
}

// TestAnimalKindsNameTheirFamily checks that a kind made from an animal
// book says the package of its family, species by species.
func TestAnimalKindsNameTheirFamily(t *testing.T) {
	must := func(row Kind, err error) Kind {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	orca := must(defaultWhaleProfiles.NewOrca("", ""))
	squid := must(defaultSquidProfiles.NewSquidKind("humboldt-squid", 0))
	pliosaur := must(defaultReptileProfiles.NewPliosaur(""))
	croc := must(defaultReptileProfiles.NewPurussaurus())
	hatz := must(defaultReptileProfiles.NewHatzegopteryx(""))
	seal := must(defaultPinnipedProfiles.NewHarborSeal())
	for _, test := range []struct {
		name   string
		row    Kind
		suffix string
	}{
		{"orca", orca, "/mammals/whales"},
		{"humboldt-squid", squid, "/molluscs/squid"},
		{"pliosaur", pliosaur, "/reptiles/pliosaurs"},
		{"purussaurus", croc, "/reptiles/crocodylians"},
		{"hatzegopteryx", hatz, "/reptiles/pterosaurs"},
		{"harbor-seal", seal, "/mammals/pinnipeds"},
	} {
		if got := test.row.Owner(); !strings.HasSuffix(got, test.suffix) {
			t.Errorf("%s: owner %q, want a path ending %q", test.name, got, test.suffix)
		}
	}
}

// TestTorsoMakerOwnerIsPrimates checks that the adult torso's row says the
// primates package built it, both by its maker and through its kind.
func TestTorsoMakerOwnerIsPrimates(t *testing.T) {
	want := packagePath[primates.Human]()
	if got := (torsoMaker{}).owner(); got != want || !strings.HasSuffix(got, "/mammals/primates") {
		t.Errorf("torso maker owner %q, want %q", got, want)
	}
	row, err := AdultTorso(primates.Adult())
	if err != nil {
		t.Fatal(err)
	}
	if got := row.Owner(); got != want {
		t.Errorf("adult torso kind owner %q, want %q", got, want)
	}
}

// TestTorsoMakerOwnerIsNotManufacture is the anti-test of the torso's
// owner: the answer is not the package that only declares the row.
func TestTorsoMakerOwnerIsNotManufacture(t *testing.T) {
	if got := (torsoMaker{}).owner(); got == packagePath[kind]() {
		t.Errorf("torso maker owner %q is manufacture's own", got)
	}
}

// TestTheOwnerGuardCoversTheAnimalsOutsideTheTable checks that the makers
// that are animals but have no registered name are in the animal family,
// so that the guard on the owner of an animal sees them, and that each
// names its own family's package.
func TestTheOwnerGuardCoversTheAnimalsOutsideTheTable(t *testing.T) {
	for _, how := range []maker{squidKind{}, theropodKind{}, coralMaker{}, torsoMaker{}} {
		if got := familyOf(how); got != "animal" {
			t.Errorf("%T is of the family %q, want animal", how, got)
		}
		if ownedByManufacture("study", how) {
			t.Errorf("%T answers with manufacture's own package", how)
		}
	}
}

// TestAMakerOutsideTheAnimalFamilyIsNotGuarded is the anti-test of the check
// above: a row with no family, and a name that does not begin adult, is not
// called an animal, so that it is the family list that puts a maker under
// the guard.
func TestAMakerOutsideTheAnimalFamilyIsNotGuarded(t *testing.T) {
	if got := familyOf(unownedAnimal{}); got != "other" {
		t.Errorf("a maker nobody knows has the family %q", got)
	}
	if ownedByManufacture("coral", unownedAnimal{}) {
		t.Error("a maker outside the animal family was guarded")
	}
}
