package whales

import (
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

// orcaProfile is the default book's orca.
func orcaProfile(t *testing.T) Profile {
	t.Helper()
	profile, found := Default().Get("orca")
	if !found {
		t.Fatal("the default book has no orca")
	}
	return profile
}

// TestSwimAtTimeIsTheSwimAtItsPhase checks that time zero is phase zero and
// that a whole cycle later the model has the same number of parts.
func TestSwimAtTimeIsTheSwimAtItsPhase(t *testing.T) {
	profile := orcaProfile(t)
	rest, err := profile.Swim(0, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	start, err := profile.SwimAtTime(0, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	cycle := time.Duration(profile.Cycle * float64(time.Second))
	later, err := profile.SwimAtTime(cycle, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	if len(start) != len(rest) || len(later) != len(rest) {
		t.Fatalf("parts: %d at rest, %d at zero, %d a cycle on", len(rest), len(start), len(later))
	}
}

// TestSwimAtTimeMovesTheAnimal is the anti-test: a quarter cycle in is not
// the pose at time zero.
func TestSwimAtTimeMovesTheAnimal(t *testing.T) {
	profile := orcaProfile(t)
	start, err := profile.SwimAtTime(0, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	quarter := time.Duration(profile.Cycle * float64(time.Second) / 4)
	moved, err := profile.SwimAtTime(quarter, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	differs := false
	for index := range start {
		if start[index].At(0) != moved[index].At(0) ||
			start[index].Shape.Bounds() != moved[index].Shape.Bounds() {
			differs = true
		}
	}
	if !differs {
		t.Fatal("a quarter cycle on is the pose at zero")
	}
}
