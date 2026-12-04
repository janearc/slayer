package medium

import (
	"math"
	"time"

	"github.com/janearc/slayer/maths"
)

// Afterburner is a one-sided display plume along local +Y. Its repeating
// bright cells and diffuse skirt are authored optics for the picture.
type Afterburner struct {
	Length, RadiusX, RadiusZ float64
	Cells                    int
	Core                     bool
	Phase                    float64
	seconds                  float64
}

// Bounds encloses the plume along local positive Y.
func (plume Afterburner) Bounds() maths.Box {
	return maths.Box{
		Min: maths.V(-2.08*plume.RadiusX, 0, -2.08*plume.RadiusZ),
		Max: maths.V(2.08*plume.RadiusX, plume.Length, 2.08*plume.RadiusZ),
	}
}

// Density evaluates the plume’s radial falloff and time-varying core inside its axial span.
func (plume Afterburner) Density(point maths.Vec) float64 {
	if plume.Length <= 0 || plume.RadiusX <= 0 || plume.RadiusZ <= 0 || point.Y < 0 || point.Y >= plume.Length {
		return 0
	}
	u := point.Y / plume.Length
	// Broadening and decay soften the far end. The halo breaks up gently
	// while the bright cells stay anchored to the nozzle.
	across := math.Hypot(point.X/plume.RadiusX, point.Z/plume.RadiusZ)
	size := math.Sqrt(plume.RadiusX * plume.RadiusZ)
	decay := (1 - u) * (1 - u) * math.Exp(-1.9*u)
	drift := .13 * math.Sin(14*u-2*math.Pi*plume.seconds+plume.Phase)
	width := .83 + .56*u
	strength := .92 * (1 + u*drift)
	if plume.Core {
		cell := u * float64(max(1, plume.Cells))
		cycle := cell - math.Floor(cell)
		diamond := 1 - 2*math.Abs(cycle-.5)
		width *= .12 + .75*diamond
		strength = 2.1 * (diamond + .10) * (1 + drift)
	}
	if across >= 1.48*width {
		return 0
	}
	// The cutoff slopes continuously to zero.
	edge := 1 - math.Pow(across/(1.48*width), 4)
	return strength * decay * math.Exp(-3*math.Pow(across/width, 2)) * edge / size
}

// Tick copies the plume with the requested scene time in seconds.
func (plume Afterburner) Tick(at time.Duration) Medium {
	plume.seconds = at.Seconds()
	return plume
}
