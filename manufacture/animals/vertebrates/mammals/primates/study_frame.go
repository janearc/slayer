package primates

import (
	"github.com/janearc/slayer/bioforms/hair"
	"github.com/janearc/slayer/scene/thing"
)

// eyeRadii are the radii, in metres, of the narrow diffuse response of the
// opaque eye exterior. Picked.
var eyeRadii = [3]float64{.00115, .00086, .00066}

// eyeShare is the share of the eye's light that is the narrow response.
const eyeShare = .32 // picked: with the radii, narrower than skin

// narrowEyeResponse gives each eye's material a narrower diffuse response
// than skin has, leaving the material it was given as it was. Surface
// reflections and the iris reflectance keep their ordinary per-hit
// evaluation.
func narrowEyeResponse(eyes *[2]thing.Thing) error {
	response, err := thing.NewSubsurface(thing.SubsurfaceProfile{
		Radius: eyeRadii, Share: eyeShare,
	})
	if err != nil {
		return err
	}
	for index := range eyes {
		material := *eyes[index].Material
		material.Subsurface = response
		eyes[index].Material = &material
	}
	return nil
}

// Frame is a posed adult as things: the skin, the two eyes looking where
// the gaze says, and the fibres of a groom when there is one. The pose is
// kept with them.
func Frame(pose *HumanPose, gaze Gaze, groom *hair.Groom) (Made, error) {
	skin, err := pose.Surface(nil)
	if err != nil {
		return Made{}, err
	}
	eyes, err := pose.Eyes(gaze)
	if err != nil {
		return Made{}, err
	}
	if err := narrowEyeResponse(&eyes); err != nil {
		return Made{}, err
	}
	parts := []thing.Thing{skin, eyes[0], eyes[1]}
	if groom == nil {
		return Made{Things: parts, Pose: pose}, nil
	}
	fibres, err := groom.At(pose.Points())
	if err != nil {
		return Made{}, err
	}
	return Made{Things: append(parts, fibres...), Pose: pose}, nil
}
