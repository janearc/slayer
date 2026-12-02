package pterosaurs

import (
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// Banked is the lofted pterosaur at the profile's wingbeat phase, with the
// profile's bank applied about the animal's forward axis, before a scene
// places or turns it. It is a fixed pose, not flight physics. Plain and
// silver choose the membrane, as they do on Lofted. The profile's standing
// and gape set the same fields of Lofted. A profile with no bank gives the
// animal as Lofted builds it.
func Banked(profile reptiles.Profile, plain, silver bool) ([]thing.Thing, error) {
	kind := Lofted{Standing: profile.Standing, Gape: profile.Gape,
		Plain: plain, Silver: silver}
	things, err := kind.Build(profile.Phase)
	if err != nil || profile.Bank == 0 {
		return things, err
	}
	bank := maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, profile.Bank), 1)
	for i := range things {
		things[i].Motion = thing.Still(things[i].At(0).Within(bank))
	}
	return things, nil
}
