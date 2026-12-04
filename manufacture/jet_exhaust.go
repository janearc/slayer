package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/medium"
	"github.com/janearc/slayer/scene/thing"
)

// displayExhaust places two optical fields at one outlet. The aspect and
// reach describe the picture in that outlet's frame, with +Y aft.
func displayExhaust(at maths.Subspace, width, height, reach, phase float64) []thing.Volume {
	halo := medium.Afterburner{RadiusX: width, RadiusZ: height, Length: reach, Phase: phase}
	core := halo
	core.Core, core.Cells, core.Length = true, 5, .83*reach
	faint := thing.NewVolume(halo, &thing.Material{
		Name: "exhaust halo", Glow: maths.RGB(2.4, .50, .16),
	})
	bright := thing.NewVolume(core, &thing.Material{
		Name: "shock cells", Glow: maths.RGB(4.1, 2.6, 4.6),
	})
	faint.Motion, bright.Motion = thing.Still(at), thing.Still(at)
	return []thing.Volume{faint, bright}
}

// displayNozzle gives the emitter the same local origin and axis as the
// outlet geometry. These extents are visual parameters.
func (p jetProfile) displayNozzle() (at maths.Subspace, width, height float64) {
	frame := p.hierarchy(nil).Frame
	if p.name == "f119" {
		return gadgetAt(0, .992*p.length, 0).Within(frame), .53 * p.radius, .38 * p.radius
	}
	throat := .67 * p.radius
	if p.name == "yj93" {
		throat = .72 * p.radius
	}
	return gadgetAt(0, p.length, 0).Within(frame), throat * .87, throat * .87
}

// exhaustForDisplay adds the exhaust field at the display nozzle’s position and dimensions.
func (row jetDisplay) exhaustForDisplay(made *good) {
	at, width, height := row.profile.displayNozzle()
	made.volumes = displayExhaust(at, width, height, 14*math.Max(width, height), 0)
}

// displayFlame keeps the stock exhaust cue in the same frame as the nozzle.
func (size j58Sizes) displayFlame(frame maths.Subspace, phase float64) []thing.Volume {
	at := gadgetAt(0, size.Length, 0).Within(frame)
	radius := size.Nozzle.Exit
	return displayExhaust(at, radius, radius, 15*radius, phase)
}
