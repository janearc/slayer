package pterosaurs

import (
	"testing"

	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles"
)

// TestBankedWithoutABankIsTheLoftedAnimal checks that no bank leaves every
// part where Lofted put it.
func TestBankedWithoutABankIsTheLoftedAnimal(t *testing.T) {
	profile := reptiles.Profile{Scaffold: "pterosaur"}
	plain, err := (Lofted{Plain: true}).Build(profile.Phase)
	if err != nil {
		t.Fatal(err)
	}
	banked, err := Banked(profile, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(banked) != len(plain) {
		t.Fatalf("%d parts banked, %d unbanked", len(banked), len(plain))
	}
	for i := range plain {
		if banked[i].At(0) != plain[i].At(0) {
			t.Fatalf("part %d moved with no bank", i)
		}
	}
}

// TestBankedTurnsEveryPart is the anti-test of the one above: a bank moves
// the parts that stand away from the forward axis.
func TestBankedTurnsEveryPart(t *testing.T) {
	flat, err := Banked(reptiles.Profile{Scaffold: "pterosaur"}, true, false)
	if err != nil {
		t.Fatal(err)
	}
	tilted, err := Banked(reptiles.Profile{Scaffold: "pterosaur", Bank: .3}, true, false)
	if err != nil {
		t.Fatal(err)
	}
	moved := 0
	for i := range flat {
		if tilted[i].At(0) != flat[i].At(0) {
			moved++
		}
	}
	if moved == 0 {
		t.Fatal("a bank of .3 radians moved no part")
	}
}
