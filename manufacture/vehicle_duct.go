package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

// A duct section describes two rounded rectangles in a raked plane. Stations
// define a display surface and can change the section shape or move its centre.
type vehicleDuctSection struct {
	z, x, y, halfWidth, halfHeight, corner, wall, slope float64
}

type vehicleDuctLoft struct{ sections []vehicleDuctSection }

// readVehicleDuct checks the authored duct sections and computes their local bounds.
func readVehicleDuct(rows [][]float64) (vehicleDuctLoft, maths.Box, error) {
	if len(rows) < 2 || len(rows) > 48 {
		return vehicleDuctLoft{}, maths.Box{}, fmt.Errorf("duct loft requires 2–48 sections")
	}
	var loft vehicleDuctLoft
	var bounds maths.Box
	for index, row := range rows {
		if len(row) != 8 || !vehicleValues(row, 10000) || math.Abs(row[7]) > 50 ||
			!vehicleDims(row[6], row[5]-row[6], min(row[3], row[4])-row[5]) {
			return vehicleDuctLoft{}, maths.Box{}, fmt.Errorf("invalid duct section %d", index+1)
		}
		current := vehicleDuctSection{row[0], row[1], row[2], row[3], row[4], row[5], row[6], math.Tan(row[7] * maths.Degree)}
		extent := math.Abs(current.halfHeight * current.slope)
		box := maths.NewBox(
			maths.V(current.x-current.halfWidth, current.y-current.halfHeight, current.z-extent),
			maths.V(current.x+current.halfWidth, current.y+current.halfHeight, current.z+extent))
		if index == 0 {
			bounds = box
		} else {
			last := loft.sections[index-1]
			if current.z <= last.z || !last.precedes(current) {
				return vehicleDuctLoft{}, maths.Box{}, fmt.Errorf("duct section %d crosses the preceding station", index+1)
			}
			bounds = enclosing(bounds, box)
		}
		loft.sections = append(loft.sections, current)
	}
	return loft, bounds, nil
}

// precedes puts the facing ring on the far side of each of the two planes.
// The extreme separation occurs at a vertical edge of either section.
func (before vehicleDuctSection) precedes(after vehicleDuctSection) bool {
	deltaSlope := math.Abs(after.slope - before.slope)
	frontGap := after.z - before.z - (after.y-before.y)*before.slope
	backGap := after.z - before.z - (after.y-before.y)*after.slope
	return frontGap > after.halfHeight*deltaSlope && backGap > before.halfHeight*deltaSlope
}

// ring samples the rounded section at the requested inset.
func (section vehicleDuctSection) ring(inset float64) []maths.Vec {
	const quarterSteps = 4
	var ring []maths.Vec
	for quadrant, sign := range [][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} {
		for index := 0; index <= quarterSteps; index++ {
			angle := (float64(quadrant) + float64(index)/quarterSteps) * math.Pi / 2
			sine, cosine := math.Sincos(angle)
			dx := sign[0]*(section.halfWidth-section.corner) + (section.corner-inset)*cosine
			dy := sign[1]*(section.halfHeight-section.corner) + (section.corner-inset)*sine
			ring = append(ring, maths.V(section.x+dx, section.y+dy, section.z+dy*section.slope))
		}
	}
	return ring
}

// skin closes the walls at their rims while leaving an opening at each end.
func (loft vehicleDuctLoft) skin(cut) surface {
	var skin surface
	prior := loft.sections[0]
	outer, inner := prior.ring(0), prior.ring(prior.wall)
	for i := range outer {
		next := (i + 1) % len(outer)
		skin = geometry.Quad(skin, outer[next], outer[i], inner[i], inner[next])
	}
	for _, row := range loft.sections[1:] {
		newOuter, newInner := row.ring(0), row.ring(row.wall)
		for i := range outer {
			next := (i + 1) % len(outer)
			skin = geometry.Quad(skin, outer[i], outer[next], newOuter[next], newOuter[i])
			skin = geometry.Quad(skin, inner[next], inner[i], newInner[i], newInner[next])
		}
		outer, inner = newOuter, newInner
	}
	for i := range outer {
		next := (i + 1) % len(outer)
		skin = geometry.Quad(skin, outer[i], outer[next], inner[next], inner[i])
	}
	return outwardMechanismSkin(skin)
}

// mirrored returns an independent duct loft reflected across its local centreline.
func (loft vehicleDuctLoft) mirrored() vehicleDuctLoft {
	reflected := vehicleDuctLoft{sections: append([]vehicleDuctSection(nil), loft.sections...)}
	for i := range reflected.sections {
		reflected.sections[i].x *= -1
	}
	return reflected
}
