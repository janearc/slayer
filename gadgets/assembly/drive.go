package assembly

import (
	"fmt"
	"math"
	"time"

	"github.com/janearc/slayer/maths"
)

// Drive is an absolute scene-time clock. Hertz is signed and display rates
// are independent of the operating speed of the mechanism being depicted.
type Drive struct {
	Hertz    float64 `yaml:"hz"`
	PhaseDeg float64 `yaml:"phase-deg,omitempty"`
	EpochMS  int64   `yaml:"epoch-ms,omitempty"`
}

// Validate requires a finite nonzero drive rate and a valid time reference.
func (clock Drive) Validate() error {
	if !finiteDrive(clock.Hertz) || clock.Hertz == 0 || math.Abs(clock.Hertz) > 100_000 ||
		math.Abs(clock.PhaseDeg) > 1_000_000 || !finiteDrive(clock.PhaseDeg) || clock.EpochMS < -1_000_000_000 || clock.EpochMS > 1_000_000_000 {
		return fmt.Errorf("invalid drive rate, phase or epoch")
	}
	return nil
}

// finiteDrive excludes NaN and infinity from drive arithmetic.
func finiteDrive(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// angle converts elapsed drive time, ratio and phase into a repeating angle.
func (clock Drive) angle(t time.Duration, ratio, phase float64) float64 {
	turns := clock.Hertz * ratio * (t.Seconds() - float64(clock.EpochMS)/1000)
	return 2 * math.Pi * math.Remainder(turns+(clock.PhaseDeg*ratio+phase)/360, 1)
}

// Spin is a driven, local +Z rotary joint at the enclosing installation frame.
type Spin struct {
	Drive           Drive
	Ratio, PhaseDeg float64
}

// At returns the spin around the joint’s local Z axis at the sample time.
func (joint Spin) At(t time.Duration) maths.Subspace {
	return maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.ZAxis,
		joint.Drive.angle(t, joint.Ratio, joint.PhaseDeg)), 1)
}

// SliderCrank connects a crankpin to a wrist pin constrained to a cylinder
// axis. The installation frame is the intersection of the cylinder and crank
// axes in the rod's axial seat. The crank is local +Z; the bore lies in XY.
// Rod mode puts +Z along the line from crankpin to wrist pin.
type SliderCrank struct {
	Drive                              Drive
	ThrowM, LengthM, PhaseDeg, BoreDeg float64
	Rod                                bool
}

// Validate checks the drive, crank radius and rod length before solving the linkage.
func (joint SliderCrank) Validate() error {
	if err := joint.Drive.Validate(); err != nil {
		return err
	}
	if !finiteDrive(joint.ThrowM) || joint.ThrowM <= 0 ||
		!finiteDrive(joint.LengthM) || joint.LengthM <= joint.ThrowM ||
		!finiteDrive(joint.PhaseDeg) || !finiteDrive(joint.BoreDeg) {
		return fmt.Errorf("slider-crank needs finite angles and a rod longer than its positive throw")
	}
	return nil
}

// Pins solves the big and small pin locations of the slider crank.
func (joint SliderCrank) Pins(t time.Duration) (big, small maths.Vec) {
	sin, cos := math.Sincos(joint.Drive.angle(t, 1, joint.PhaseDeg))
	big = maths.V(-sin*joint.ThrowM, cos*joint.ThrowM, 0)
	sin, cos = math.Sincos(joint.BoreDeg * maths.Degree)
	axis := maths.V(-sin, cos, 0)
	along := big.Dot(axis)
	across := big.Dot(maths.ZAxis.Cross(axis))
	// Use a normalized offset to keep the radicand positive at extreme sizes.
	fraction := across / joint.LengthM
	return big, axis.Scale(along + joint.LengthM*math.Sqrt(1-fraction*fraction))
}

// At places the requested slider-crank part from the solved pins.
func (joint SliderCrank) At(t time.Duration) maths.Subspace {
	big, small := joint.Pins(t)
	origin, direction := small, small.Unit()
	if joint.Rod {
		origin, direction = big, small.Sub(big).Unit()
	}
	x := maths.ZAxis
	return maths.NewSubspace(origin, maths.Orientation{X: x, Y: direction.Cross(x), Z: direction}, 1)
}

// Pulse is a smooth return-to-seat translation along local +Z. WidthDeg
// spans the complete opening and return, centered on the requested phase.
type Pulse struct {
	Drive                              Drive
	Ratio, PhaseDeg, TravelM, WidthDeg float64
}

// Validate checks the drive and the allowed phase, ratio and stroke values.
func (joint Pulse) Validate() error {
	if err := joint.Drive.Validate(); err != nil {
		return err
	}
	if !finiteDrive(joint.Ratio) || joint.Ratio == 0 || math.Abs(joint.Ratio) > 100_000 ||
		!finiteDrive(joint.PhaseDeg) || math.Abs(joint.PhaseDeg) > 1_000_000 ||
		!finiteDrive(joint.TravelM) || joint.TravelM == 0 || math.Abs(joint.TravelM) > 1000 ||
		!(joint.WidthDeg > 0 && joint.WidthDeg <= 360) {
		return fmt.Errorf("invalid pulse ratio, phase, signed travel or width")
	}
	return nil
}

// At returns the pulse displacement at the requested time.
func (joint Pulse) At(at time.Duration) maths.Subspace {
	phase := joint.Drive.angle(at, joint.Ratio, joint.PhaseDeg)
	half := joint.WidthDeg * maths.Degree / 2
	lift := 0.0
	if math.Abs(phase) < half {
		lift = joint.TravelM * (1 + math.Cos(math.Pi*phase/half)) / 2
	}
	return maths.NewSubspace(maths.V(0, 0, lift), maths.Identity, 1)
}
