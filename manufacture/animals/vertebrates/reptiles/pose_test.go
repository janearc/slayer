package reptiles

import (
	"bytes"
	"strconv"
	"testing"
)

// pterosaurAnchor is the lines of the embedded book after which a test
// adds keys to the pterosaur row.
const pterosaurAnchor = "    phase: 0\n    fold: 0.5\n"

// withPterosaurKeys is the embedded book with the lines added to the
// pterosaur row.
func withPterosaurKeys(t *testing.T, lines string) []byte {
	t.Helper()
	_, raw := Embedded()
	changed := bytes.Replace(raw, []byte(pterosaurAnchor),
		[]byte("    phase: 0\n"+lines+"    fold: 0.5\n"), 1)
	if bytes.Equal(raw, changed) {
		t.Fatal("missing pterosaur row fixture")
	}
	return changed
}

// TestReadTakesStandingAndGapeForPterosaurs checks that the two keys reach
// the profile, and that a book without them leaves both at their zero.
func TestReadTakesStandingAndGapeForPterosaurs(t *testing.T) {
	book, err := Read("reptiles.yaml",
		withPterosaurKeys(t, "    standing: true\n    gape: 0.5\n"))
	if err != nil {
		t.Fatal(err)
	}
	row, _ := book.Get("hatzegopteryx")
	if !row.Standing || row.Gape != .5 {
		t.Fatalf("standing %v gape %v", row.Standing, row.Gape)
	}
	_, raw := Embedded()
	plain, err := Read("reptiles.yaml", raw)
	if err != nil {
		t.Fatal(err)
	}
	row, _ = plain.Get("hatzegopteryx")
	if row.Standing || row.Gape != 0 {
		t.Fatalf("the default book stands %v gapes %v", row.Standing, row.Gape)
	}
}

// TestReadRefusesAGapeOutOfRange is the anti-test: a negative gape, one
// past MaxGape, an infinite one, one that is not a number and a word
// are each refused, and the widest gape allowed is taken.
func TestReadRefusesAGapeOutOfRange(t *testing.T) {
	for _, gape := range []string{"-0.1", "1.5", ".inf", ".nan", "wide"} {
		_, err := Read("reptiles.yaml",
			withPterosaurKeys(t, "    gape: "+gape+"\n"))
		if err == nil {
			t.Errorf("gape %s accepted", gape)
		}
	}
	widest := "    gape: " + strconv.FormatFloat(MaxGape, 'g', -1, 64) + "\n"
	if _, err := Read("reptiles.yaml", withPterosaurKeys(t, widest)); err != nil {
		t.Errorf("the widest gape was refused: %v", err)
	}
}

// TestReadRefusesStandingAndGapeOffAPterosaur is the anti-test: the keys
// on a pliosaur are refused, and so is a bank on a standing pterosaur.
func TestReadRefusesStandingAndGapeOffAPterosaur(t *testing.T) {
	_, raw := Embedded()
	for _, line := range []string{"    standing: true\n", "    gape: 0.3\n"} {
		changed := bytes.Replace(raw, []byte("    phase: 0\n    scale: 3\n"),
			[]byte("    phase: 0\n"+line+"    scale: 3\n"), 1)
		if bytes.Equal(raw, changed) {
			t.Fatal("missing pliosaur row fixture")
		}
		if _, err := Read("reptiles.yaml", changed); err == nil {
			t.Errorf("%q accepted on a pliosaur", line)
		}
	}
	banked := withPterosaurKeys(t, "    standing: true\n    bank: 0.2\n")
	if _, err := Read("reptiles.yaml", banked); err == nil {
		t.Error("a bank on a standing pterosaur was accepted")
	}
}

// TestCheckStudyRefusesStandingOnAStudyThatCannotStand is the anti-test:
// a standing or gaping pterosaur is refused by the studies that draw no
// lofted animal, and accepted by the detailed ones.
func TestCheckStudyRefusesStandingOnAStudyThatCannotStand(t *testing.T) {
	for _, profile := range []Profile{
		{Scaffold: "pterosaur", Standing: true},
		{Scaffold: "pterosaur", Gape: .4},
	} {
		for _, study := range []string{"", "cage", "soaring"} {
			if got, err := profile.CheckStudy(study); err == nil {
				t.Errorf("%+v %q accepted as %q", profile.Gape, study, got)
			}
		}
		if _, err := profile.CheckStudy("detailed-plain"); err != nil {
			t.Errorf("a detailed study refused: %v", err)
		}
	}
}
