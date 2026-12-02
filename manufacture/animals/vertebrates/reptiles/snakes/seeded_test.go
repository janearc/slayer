package snakes

import "testing"

// seededProfile is the first species of the embedded book, for the seed
// tests.
func seededProfile(t *testing.T) Profile {
	t.Helper()
	file, raw := Embedded()
	book, err := Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := book.Profile(book.Species()[0])
	if err != nil {
		t.Fatal(err)
	}
	return profile
}

// TestSeededZeroKeepsTheProfile is the anti-test of the mixing: scene seed
// zero is no seed, and changes nothing.
func TestSeededZeroKeepsTheProfile(t *testing.T) {
	profile := seededProfile(t)
	got := profile.Seeded(0)
	if got.Pattern.Mottle.Seed != profile.Pattern.Mottle.Seed ||
		got.Pattern.Warp.Seed != profile.Pattern.Warp.Seed {
		t.Fatal("seed zero changed a pattern seed")
	}
}

// TestSeededMixesBothSeedsAndLeavesTheOriginal checks that a scene seed
// moves the mottle and the warp, the same seed moves them the same way,
// and the profile it was called on keeps its own seeds.
func TestSeededMixesBothSeedsAndLeavesTheOriginal(t *testing.T) {
	profile := seededProfile(t)
	mottle, warp := profile.Pattern.Mottle.Seed, profile.Pattern.Warp.Seed
	first, again, other := profile.Seeded(1), profile.Seeded(1), profile.Seeded(2)
	if first.Pattern.Mottle.Seed == mottle || first.Pattern.Warp.Seed == warp {
		t.Fatal("seed one left a pattern seed as it was")
	}
	if first.Pattern.Mottle.Seed != again.Pattern.Mottle.Seed ||
		first.Pattern.Warp.Seed != again.Pattern.Warp.Seed {
		t.Fatal("the same seed made two patterns")
	}
	if first.Pattern.Mottle.Seed == other.Pattern.Mottle.Seed {
		t.Fatal("two scene seeds made the same mottle")
	}
	if profile.Pattern.Mottle.Seed != mottle || profile.Pattern.Warp.Seed != warp {
		t.Fatal("Seeded changed the profile it was called on")
	}
}
