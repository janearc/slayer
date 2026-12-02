package primates

import (
	"time"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
)

// The times of the studio reach, from the start of the clip.
const (
	reachArrives = 1400 * time.Millisecond // defined: the arm is out
	reachHoldsTo = 2 * time.Second         // defined: the arm leaves
	reachEnds    = 3200 * time.Millisecond // defined: the arm is home
)

// ReachExtent is the box that holds the reach clip: the arm at its widest
// swing, and the studio's short groom.
func ReachExtent() maths.Box {
	return maths.Box{Min: maths.V(-.66, -.07, -.40), Max: maths.V(.66, 1.80, .40)}
}

// ReachClip is the neutral adult performing the studio reach, from a scene
// seed: it reaches, holds, and returns to neutral, with smooth timing. The
// pelvis and leg joints hold their rest turns. It gives the things at a
// time into the clip.
func ReachClip(seed uint64) (func(time.Duration) (Made, error), error) {
	study := Study{}
	body, err := study.body(seed)
	if err != nil {
		return nil, err
	}
	reach := ReachPose()
	clip, err := body.RestSkeleton().NewPoseClip([]skeleton.PoseKey{
		{At: 0},
		{At: reachArrives, Pose: reach},
		{At: reachHoldsTo, Pose: reach},
		{At: reachEnds},
	})
	if err != nil {
		return nil, err
	}
	animation, err := body.WithClip(clip.WithSmoothTiming())
	if err != nil {
		return nil, err
	}
	groom, err := study.groom(body, seed)
	if err != nil {
		return nil, err
	}
	return func(at time.Duration) (Made, error) {
		pose, err := animation.At(at)
		if err != nil {
			return Made{}, err
		}
		return Frame(pose, Gaze{}, groom)
	}, nil
}
