package primates

import (
	"github.com/janearc/slayer/bioforms/ocular"
	"github.com/janearc/slayer/maths/noise"
)

// IrisGaze is the pair of eyes of an iris study: both of one colour. The
// right eye keeps the palette and takes its own seed, only as the source of
// its own procedural marks.
func IrisGaze(colour ocular.Colour, seed uint64) (Gaze, error) {
	spec := ocular.Human(ocular.HumanIris{Colour: colour, Seed: seed})
	left, err := ocular.NewSurface(spec)
	if err != nil {
		return Gaze{}, err
	}
	spec.Seed = noise.Mix(seed + noise.Golden)
	right, err := ocular.NewSurface(spec)
	if err != nil {
		return Gaze{}, err
	}
	return Gaze{
		Left:  EyeAim{Appearance: left},
		Right: EyeAim{Appearance: right},
	}, nil
}
