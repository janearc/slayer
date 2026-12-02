package primates

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// AdultProportions adjusts dimensions of the authored adult reference.
// Each field is a ratio. Zero uses 1, the reference dimension.
type AdultProportions struct {
	ShoulderBreadth, HipBreadth, CranialBreadth float64
	ArmDrop, ArmGirth, LegGirth                 float64
	NasalBreadth, NasalProjection               float64
	MandibularBreadth                           float64
}

// proportionRange is the range an adult proportion's ratio may take.
type proportionRange struct {
	name      string
	low, high float64
}

// proportionRanges is the range of each ratio of AdultProportions, in
// the order resolved checks them.
var proportionRanges = [...]proportionRange{
	{"shoulder breadth", .91, 1.10},
	{"hip breadth", .94, 1.12},
	{"cranial breadth", .93, 1.10},
	{"arm drop", .88, 1.12},
	{"arm girth", .88, 1.16},
	{"leg girth", .90, 1.13},
	{"nasal breadth", .88, 1.15},
	{"nasal projection", .83, 1.16},
	{"mandibular breadth", .90, 1.12},
}

// ProportionRange is the range the ratio called name may take, under
// the names resolved uses, such as "shoulder breadth". It says whether
// the name is one of them.
func ProportionRange(name string) (low, high float64, found bool) {
	for _, entry := range proportionRanges {
		if entry.name == name {
			return entry.low, entry.high, true
		}
	}
	return 0, 0, false
}

// ratioFields is each field of proportions, under the name the range
// table gives it, so the table and the fields are paired by name and not
// by position.
func ratioFields(proportions *AdultProportions) map[string]*float64 {
	return map[string]*float64{
		"shoulder breadth":   &proportions.ShoulderBreadth,
		"hip breadth":        &proportions.HipBreadth,
		"cranial breadth":    &proportions.CranialBreadth,
		"arm drop":           &proportions.ArmDrop,
		"arm girth":          &proportions.ArmGirth,
		"leg girth":          &proportions.LegGirth,
		"nasal breadth":      &proportions.NasalBreadth,
		"nasal projection":   &proportions.NasalProjection,
		"mandibular breadth": &proportions.MandibularBreadth,
	}
}

// resolved is the proportions with each zero ratio made 1, or the first
// ratio of the table that is out of its range, named.
func (proportions AdultProportions) resolved() (AdultProportions, error) {
	ratios := ratioFields(&proportions)
	for _, measure := range proportionRanges {
		ratio := ratios[measure.name]
		if *ratio == 0 {
			*ratio = 1
		}
		if !between(*ratio, measure.low, measure.high) {
			return AdultProportions{}, fmt.Errorf(
				"adult human: %s must be within %.2f–%.2f", measure.name, measure.low, measure.high)
		}
	}
	return proportions, nil
}

type humanPart uint8

const (
	corePart humanPart = iota
	armPart
	legPart
)

// proportionSite ties a vertex to the authored branch that grew it.
// At branch boundaries the existing trunk and pelvic skin stay shared.
type proportionSite struct {
	part       humanPart
	attachment float64
	side       float64
}

// baseHeight is the height of the authored height y once the leg length
// is applied: legs scale below the pelvis, trunk above, eased between.
func (spec HumanSpec) baseHeight(y float64) float64 {
	pelvis := pelvisY * spec.LegLength
	// The two linear scales meet at the authored pelvis height. Ease
	// the different tangents across the adjacent soft tissue.
	if y <= .725 {
		return y * spec.LegLength
	}
	trunk := pelvis + (y-pelvisY)*(humanHeight-pelvis)/(humanHeight-pelvisY)
	if y >= .875 {
		return trunk
	}
	return mix(y*spec.LegLength, trunk, maths.Smooth(.725, .875, y))
}

// point is the proportioned place of a point that belongs to no one
// branch of the body.
func (spec HumanSpec) point(point maths.Vec) maths.Vec {
	return spec.measure(point, proportionSite{})
}

// measure is the proportioned place of a point grown by the branch the
// site names: the face, core, arm or leg rule is applied to it.
func (spec HumanSpec) measure(point maths.Vec, site proportionSite) maths.Vec {
	if point.Y >= 1.470 && point.Y < 1.573 {
		point = spec.Proportions.face(point)
	}
	shaped := maths.V(spec.coreX(point), spec.baseHeight(point.Y), point.Z)
	if site.attachment > 0 {
		side := humanSides[0]
		if site.side < 0 {
			side = humanSides[1]
		}
		switch site.part {
		case armPart:
			shaped = mixPoint(shaped, spec.armPoint(side, point, shaped), site.attachment)
		case legPart:
			shaped = mixPoint(shaped, spec.legPoint(side, point, shaped), site.attachment)
		}
	}
	return maths.V(shaped.X*spec.Torso.Width, shaped.Y, shaped.Z*spec.Torso.Depth).
		Scale(spec.Stature / humanHeight)
}

// face is the point moved by the cranial, nasal and mandibular ratios.
func (proportions AdultProportions) face(point maths.Vec) maths.Vec {
	x, y, z := math.Abs(point.X), point.Y, point.Z
	// Keep the nasal controls below the globes and give the nasal sidewalls
	// and vestibules the same field, independent of their mesh topology.
	nose := maths.Smooth(1.532, 1.547, y) * (1 - maths.Smooth(1.564, 1.573, y))
	nose *= maths.Smooth(.065, .081, z) * (1 - maths.Smooth(.021, .041, x))
	jaw := maths.Smooth(1.470, 1.511, y) * (1 - maths.Smooth(1.542, 1.561, y))
	jaw *= maths.Smooth(-.046, -.008, z) * maths.Smooth(.022, .050, x)
	point.X *= 1 + (proportions.NasalBreadth-1)*nose + (proportions.MandibularBreadth-1)*jaw
	point.Z += (z - .080) * (proportions.NasalProjection - 1) * nose
	return point
}

// coreX is the sideways place of a trunk or head point after the
// shoulder, hip and cranial breadth ratios widen it about its own level.
func (spec HumanSpec) coreX(point maths.Vec) float64 {
	proportions := spec.Proportions
	shoulderY := humanSides[0].shoulder().Y
	hipY := humanSides[0].hip().Y
	shoulder := (proportions.ShoulderBreadth - 1) * bell((point.Y-shoulderY)/.057) *
		(1 - maths.Smooth(1.414, 1.455, point.Y))
	pelvis := (proportions.HipBreadth - 1) * bell((point.Y-hipY)/.079)
	vault := (proportions.CranialBreadth - 1) * maths.Smooth(1.586, 1.643, point.Y)
	return point.X * (1 + shoulder + pelvis + vault)
}

// armPoint is the place of an arm point at rest: moved by shoulder
// breadth, arm drop and leg length, and thickened by arm girth.
func (spec HumanSpec) armPoint(side humanSide, rest, core maths.Vec) maths.Vec {
	shoulder, elbow, wrist := side.shoulder(), side.elbow(), side.wrist()
	share := 1 - maths.Smooth(1.122, 1.253, rest.Y)
	offset := shoulder.X * (spec.Proportions.ShoulderBreadth - 1)
	point := maths.V(mix(core.X, rest.X+offset, share), core.Y, core.Z)
	if spec.LegLength != 1 || spec.Proportions.ArmDrop != 1 {
		drop := (shoulder.Y - math.Max(wrist.Y, rest.Y)) * spec.Proportions.ArmDrop
		hand := math.Min(0, rest.Y-wrist.Y)
		height := spec.baseHeight(shoulder.Y) - drop + hand
		point.Y = mix(core.Y, height, share)
	}
	centre := limbAxisAt(rest.Y, shoulder, elbow, wrist)
	girth := (spec.Proportions.ArmGirth - 1) *
		maths.Smooth(.819, .884, rest.Y) * (1 - maths.Smooth(1.196, 1.253, rest.Y))
	point.X += (rest.X - centre.X) * girth
	point.Z += (rest.Z - centre.Z) * girth
	return point
}

// legPoint is the place of a leg point at rest: moved by hip breadth
// and thickened by leg girth, less so near the perineal bridge.
func (spec HumanSpec) legPoint(side humanSide, rest, core maths.Vec) maths.Vec {
	hip, knee, ankle := side.hip(), side.knee(), side.ankle()
	departure := 1 - maths.Smooth(.664, pelvisY, rest.Y)
	travel := maths.Smooth(.138, .710, rest.Y)
	lateral := hip.X * (spec.Proportions.HipBreadth - 1) * travel
	point := maths.V(mix(core.X, rest.X+lateral, departure), core.Y, core.Z)
	girth := (spec.Proportions.LegGirth - 1) *
		maths.Smooth(.088, .163, rest.Y) * (1 - maths.Smooth(.685, .789, rest.Y))
	centre := limbAxisAt(rest.Y, hip, knee, ankle)
	// Medial tissue gains less transverse width near the perineal bridge.
	medial := maths.Smooth(.005, .034, math.Abs(rest.X))
	point.X += (rest.X - centre.X) * girth * medial
	point.Z += (rest.Z - centre.Z) * girth
	return point
}

// limbAxisAt is the point of the limb's bent axis at height y: along
// high to hinge above the hinge, hinge to low below it, held at the ends.
func limbAxisAt(y float64, high, hinge, low maths.Vec) maths.Vec {
	first, last := high, hinge
	if y < hinge.Y {
		first, last = hinge, low
	}
	share := (y - first.Y) / (last.Y - first.Y)
	return mixPoint(first, last, math.Max(0, math.Min(1, share)))
}
