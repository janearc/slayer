package assembly

import (
	"time"

	"github.com/janearc/slayer/maths"
)

type PosedPart struct {
	MeshID string
	Pose   maths.Subspace
}

type SolvedPose struct {
	Time  time.Duration
	Parts []PosedPart
	Fit   FitReport
}

type MountAndBounds struct {
	Mounts     map[string]maths.Subspace
	Bounds     maths.Box
	BoundKnown bool
}

// Provider returns local mechanism geometry references and poses.
type Provider interface {
	MountsAndBounds(t0, t1 time.Duration) (MountAndBounds, error)
	PoseAt(t time.Duration) (SolvedPose, error)
}
