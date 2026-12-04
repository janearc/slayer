package assembly

import (
	"fmt"
	"math"
	"time"

	"github.com/janearc/slayer/maths"
)

// RadialLinkage solves a master rod or an articulated rod and its piston.
// The master big end follows the crankpin. Link rods pivot on the master
// head, indexed from the master rod centreline to each cylinder's azimuth.
type RadialLinkage struct {
	Master        SliderCrank
	BoreDeg       float64
	RodM          float64
	ArticulationM float64
	Rod           bool
}

// Validate checks the master linkage and the dimensions of the articulated rod.
func (joint RadialLinkage) Validate() error {
	if err := joint.Master.Validate(); err != nil {
		return err
	}
	if !finiteDrive(joint.BoreDeg) || !finiteDrive(joint.RodM) || !finiteDrive(joint.ArticulationM) ||
		joint.ArticulationM < 0 || joint.RodM <= joint.Master.ThrowM+joint.ArticulationM {
		return fmt.Errorf("radial linkage needs a rod longer than the combined throw and articulation radius")
	}
	if joint.ArticulationM == 0 && (joint.BoreDeg != joint.Master.BoreDeg || joint.RodM != joint.Master.LengthM) {
		return fmt.Errorf("the master rod must match its own bore angle and length")
	}
	return nil
}

// Pins solves a radial cylinder’s pin locations from the master crank linkage.
func (joint RadialLinkage) Pins(at time.Duration) (big, small maths.Vec) {
	crank, masterWrist := joint.Master.Pins(at)
	if joint.ArticulationM == 0 {
		return crank, masterWrist
	}
	masterAxis := masterWrist.Sub(crank).Unit()
	station := (joint.BoreDeg - joint.Master.BoreDeg) * maths.Degree
	pivot := maths.Rotation(maths.ZAxis, station).Out(masterAxis).Scale(joint.ArticulationM)
	big = crank.Add(pivot)
	sin, cos := math.Sincos(joint.BoreDeg * maths.Degree)
	bore := maths.V(-sin, cos, 0)
	across := big.Dot(maths.ZAxis.Cross(bore)) / joint.RodM
	small = bore.Scale(big.Dot(bore) + joint.RodM*math.Sqrt(1-across*across))
	return big, small
}

// At places the selected radial linkage part at the requested time.
func (joint RadialLinkage) At(at time.Duration) maths.Subspace {
	big, small := joint.Pins(at)
	origin, axis := small, small.Unit()
	if joint.Rod {
		origin, axis = big, small.Sub(big).Unit()
	}
	return maths.NewSubspace(origin, maths.Orientation{X: maths.ZAxis, Y: axis.Cross(maths.ZAxis), Z: axis}, 1)
}
