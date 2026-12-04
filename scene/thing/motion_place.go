package thing

import (
	"time"

	"github.com/janearc/slayer/maths"
)

// PlaceMotion carries local motion at the same time through an enclosing
// placement. A nil local motion has identity placement.
func PlaceMotion(local Motion, place maths.Subspace) Motion {
	return WithinMotion(local, Still(place))
}

// WithinMotion places local motion inside a parent motion, sampling them
// at the same elapsed time. A nil motion has identity placement.
func WithinMotion(local, parent Motion) Motion {
	if local == nil {
		local = Still(maths.Local())
	}
	if parent == nil {
		return local
	}
	inner, innerStill := local.(still)
	outer, outerStill := parent.(still)
	if innerStill && outerStill {
		return Still(maths.Subspace(inner).Within(maths.Subspace(outer)))
	}
	return placedMotion{local: local, parent: parent}
}

// FixedFrame returns the frame of a time-independent placement.
func FixedFrame(motion Motion) (maths.Subspace, bool) {
	if motion == nil {
		return maths.Local(), true
	}
	placement, fixed := motion.(still)
	return maths.Subspace(placement), fixed
}

type placedMotion struct {
	local, parent Motion
}

// At composes the local and parent motions at the same scene time.
func (motion placedMotion) At(at time.Duration) maths.Subspace {
	return motion.local.At(at).Within(motion.parent.At(at))
}
