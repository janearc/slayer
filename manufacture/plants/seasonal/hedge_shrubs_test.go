package seasonal

import (
	"fmt"
	"testing"
)

// the numbers a hedge's shrub is held to
const (
	// thickestHedgeStem is the most, metres, a hedge shrub's stem may be
	// in radius at its foot, at the profile's largest scale. Picked: "a
	// centimetre or so" across at the base, and a half more for a big one.
	thickestHedgeStem = 0.0075
	// leafiestShortfall is the fewest leaves a metre of a hedge shrub's
	// leafy shoot may carry. Picked: well over the first fuchsia's 727,
	// which drew as sparse.
	leafiestShortfall = 1500
	// leavesAPair is how many leaves a pair holds. Defined.
	leavesAPair = 2
)

// hedgeShrubs are the profiles planted as hedges and clumps.
var hedgeShrubs = []string{"fuchsia-magellanica", "rosa-rugosa"}

// hedgeFault is why a profile cannot stand in a hedge, or nil: stems
// thicker at the foot than thickestHedgeStem, or fewer leaves a metre of
// shoot than leafiestShortfall.
func hedgeFault(profile Profile) error {
	foot := profile.Scale.Maximum * profile.Slenderness
	if foot > thickestHedgeStem {
		return fmt.Errorf("%s's stems are %g m in radius at the foot, past "+
			"%g", profile.Kind, foot, thickestHedgeStem)
	}
	leaves := float64(profile.TwigCount*profile.LeafPairs*leavesAPair) /
		profile.CellSpacing
	if leaves < leafiestShortfall {
		return fmt.Errorf("%s carries %g leaves a metre of shoot, under %d",
			profile.Kind, leaves, leafiestShortfall)
	}
	return nil
}

// TestHedgeShrubsAreThinStemmedAndLeafy holds the hedge shrubs to thin
// stems at the foot and dense leaves along their shoots.
func TestHedgeShrubsAreThinStemmedAndLeafy(t *testing.T) {
	for _, name := range hedgeShrubs {
		profile, found := plantProfiles[name]
		if !found {
			t.Fatalf("the book has no %s", name)
		}
		if err := hedgeFault(profile); err != nil {
			t.Error(err)
		}
	}
}

// TestTheFirstFuchsiaIsRefusedAsAHedge gives the check the first fuchsia's
// numbers, stems eight centimetres across at its most scale and 727
// leaves a metre: it is refused.
func TestTheFirstFuchsiaIsRefusedAsAHedge(t *testing.T) {
	profile := plantProfiles["fuchsia-magellanica"]
	profile.Slenderness, profile.TwigCount = 0.016, 8
	profile.LeafPairs, profile.CellSpacing = 10, 0.22
	if hedgeFault(profile) == nil {
		t.Fatal("the first fuchsia's stems and leaves passed as a hedge's")
	}
}
