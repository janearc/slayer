package snakes

import "github.com/janearc/slayer/maths/noise"

// Seeded is the profile with its two pattern seeds, the mottle and the
// warp, mixed with a scene seed, so that one species makes a different
// skin pattern from each seed. Seed zero leaves the profile as it is. The
// profile is copied; the one it is called on is not changed.
func (profile Profile) Seeded(number uint64) Profile {
	if number == 0 {
		return profile
	}
	profile.Pattern.Mottle.Seed = noise.Mix(profile.Pattern.Mottle.Seed ^ number)
	profile.Pattern.Warp.Seed = noise.Mix(profile.Pattern.Warp.Seed ^ number)
	return profile
}

// BuildSeeded is the animal built from a profile and a scene seed: the
// result of Build on the profile Seeded gives.
func BuildSeeded(profile Profile, number uint64) (Result, error) {
	return Build(profile.Seeded(number))
}
