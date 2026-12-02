package primates

import (
	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// ChestStudy is the bare skin of an adult whose chest is the one thing
// that differs from the reference: its form, or its pigment.
type ChestStudy struct{ Spec HumanSpec }

// pose is the study's adult at rest, from a scene seed.
func (study ChestStudy) pose(seed uint64) (*HumanPose, error) {
	spec := study.Spec.WithSkinMottleSeed(seed).WithSkinDiffusion(AdultSkinDiffusion())
	human, err := NewHuman(spec)
	if err != nil {
		return nil, err
	}
	return human.Pose(skeleton.Pose{})
}

// Extent is the box that holds the posed skin.
func (study ChestStudy) Extent(seed uint64) (maths.Box, error) {
	pose, err := study.pose(seed)
	if err != nil {
		return maths.Box{}, err
	}
	points := pose.Points()
	return geometry.GrowBox(maths.Box{Min: points[0], Max: points[0]}, points[1:]), nil
}

// Skin is the study's skin, as one thing.
func (study ChestStudy) Skin(seed uint64) ([]thing.Thing, error) {
	pose, err := study.pose(seed)
	if err != nil {
		return nil, err
	}
	skin, err := pose.Surface(nil)
	if err != nil {
		return nil, err
	}
	return []thing.Thing{skin}, nil
}
