// Package assembly verifies solved mechanisms in their local frame.
package assembly

import (
	"math"

	"github.com/janearc/slayer/maths"
)

type CylinderRole uint8

const (
	Pin CylinderRole = iota + 1
	Bore
)

// Cylinder occupies an interval along the attachment's positive Z axis.
type Cylinder struct {
	Role    CylinderRole
	RadiusM float64
	SpanM   [2]float64
}

type Attachment struct {
	Frame    maths.Subspace
	Cylinder *Cylinder
}

type FrameTolerance struct {
	MaxPosErrM  float64
	MaxAngleRad float64
}

type Tolerance struct {
	FrameTolerance
	RadiusTolM float64
	SpanTolM   float64
}

type FitStatus string

const (
	FitOK        FitStatus = "OK"
	FitViolation FitStatus = "Violation"
)

type FitComparison struct {
	Quantity string
	Unit     string
	Measured float64
	Limit    float64
	Minimum  bool
}

type FitIssue struct {
	Name        string
	Status      FitStatus
	Comparisons []FitComparison
	Message     string
}

type FitReport struct {
	Issues []FitIssue
}

// HasViolation reports whether the fit includes a failed comparison.
func (r FitReport) HasViolation() bool {
	return r.FirstViolation() != ""
}

// FirstViolation returns the failing check and reason for a staging error.
func (r FitReport) FirstViolation() string {
	for _, issue := range r.Issues {
		if issue.Status == FitViolation {
			return issue.Name + ": " + issue.Message
		}
	}
	return ""
}

// compare records one measured fit quantity and its allowed limit.
func (i *FitIssue) compare(quantity, unit string, measured, limit float64, minimum bool) {
	i.Comparisons = append(i.Comparisons, FitComparison{quantity, unit, measured, limit, minimum})
	if (minimum && measured < limit) || (!minimum && measured > limit) {
		i.Status = FitViolation
		if i.Message == "" {
			i.Message = quantity + " outside tolerance"
		}
	}
}

// valid checks the attachment frame and optional cylinder geometry.
func (a Attachment) valid() bool {
	c := a.Cylinder
	return Rigid(a.Frame) && (c == nil ||
		((c.Role == Pin || c.Role == Bore) && finite(c.RadiusM, c.SpanM[0], c.SpanM[1]) &&
			c.RadiusM > 0 && c.SpanM[1] > c.SpanM[0]))
}

// valid requires finite nonnegative positional and angular tolerances.
func (t FrameTolerance) valid() bool {
	return finite(t.MaxPosErrM, t.MaxAngleRad) && t.MaxPosErrM >= 0 &&
		t.MaxAngleRad >= 0 && t.MaxAngleRad < math.Pi/2
}

// Rigid accepts finite right-handed unit frames with the normal Subspace
// zero-value convention.
func Rigid(f maths.Subspace) bool {
	const epsilon = 1e-8
	if (f.Scale != 0 && f.Scale != 1) || !finite(f.Origin.X, f.Origin.Y, f.Origin.Z) {
		return false
	}
	x := f.Orientation.Out(maths.XAxis)
	y := f.Orientation.Out(maths.YAxis)
	z := f.Orientation.Out(maths.ZAxis)
	return math.Abs(x.Len()-1) < epsilon && math.Abs(y.Len()-1) < epsilon &&
		math.Abs(z.Len()-1) < epsilon && math.Abs(x.Dot(y)) < epsilon &&
		math.Abs(y.Dot(z)) < epsilon && math.Abs(z.Dot(x)) < epsilon &&
		x.Cross(y).Sub(z).Len() < epsilon
}

// finite reports whether all supplied fit quantities are finite.
func finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// axisAngle computes the angle between attachment axes using cross and dot products.
func axisAngle(a, b maths.Vec) float64 {
	return math.Atan2(a.Cross(b).Len(), a.Dot(b))
}

// rotationAngle measures the relative rotation between two frames.
func rotationAngle(a, b maths.Orientation) float64 {
	x := a.In(b.Out(maths.XAxis))
	y := a.In(b.Out(maths.YAxis))
	z := a.In(b.Out(maths.ZAxis))
	sin := maths.V(y.Z-z.Y, z.X-x.Z, x.Y-y.X).Len() / 2
	cos := (x.X + y.Y + z.Z - 1) / 2
	return math.Atan2(sin, cos)
}

// cylinderFit checks radial clearance, axial alignment and engagement for a pin and bore.
func cylinderFit(i *FitIssue, pin, bore Attachment, t FrameTolerance, engagement float64) {
	pinAxis, boreAxis := pin.Frame.Orientation.Out(maths.ZAxis), bore.Frame.Orientation.Out(maths.ZAxis)
	i.compare("axis-angle", "rad", axisAngle(pinAxis, boreAxis), t.MaxAngleRad, false)
	if i.Status == FitViolation {
		return
	}
	// Evaluate both pin endpoints in the bore frame. The transverse norm
	// along the pin segment is bounded above by its larger endpoint value.
	a := bore.Frame.In(pin.Frame.Out(maths.V(0, 0, pin.Cylinder.SpanM[0])))
	b := bore.Frame.In(pin.Frame.Out(maths.V(0, 0, pin.Cylinder.SpanM[1])))
	offset := max(math.Hypot(a.X, a.Y), math.Hypot(b.X, b.Y))
	span := bore.Cylinder.SpanM
	overlap := max(0, min(b.Z, span[1])-max(a.Z, span[0]))
	i.compare("transverse-offset", "m", offset, t.MaxPosErrM, false)
	i.compare("radial-clearance", "m", bore.Cylinder.RadiusM-pin.Cylinder.RadiusM-offset, 0, true)
	i.compare("axial-engagement", "m", overlap, engagement, true)
}
