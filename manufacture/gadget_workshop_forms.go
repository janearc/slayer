package manufacture

import "fmt"

type workshopShape struct {
	workshopStock
	WorkshopPart
	r, b, h float64
}

// component builds the requested workshop component from the authored dimensions and stock.
func (stock workshopStock) component(part WorkshopPart) ([]mechanismNode, error) {
	shape := workshopShape{stock, part, part.Size[0] / 2, part.Bore / 2, part.Size[2]}
	if shape.b == 0 {
		shape.b = shape.r * .22
	}
	var nodes []mechanismNode
	switch part.Kind {
	case "shaft":
		nodes = []mechanismNode{shape.cylinder("shaft", 0, 0, shape.r, shape.h)}
	case "gear":
		nodes = []mechanismNode{shape.toothedWheel()}
	case "bearing":
		nodes = shape.bearing()
	case "collar":
		nodes = []mechanismNode{shape.round("collar", 0, shape.r, shape.b, shape.h, part.Finish)}
	case "flywheel":
		nodes = shape.flywheel()
	case "wheel":
		nodes = shape.transportWheel()
	case "drum":
		nodes = shape.spool(.74, .14)
	case "pulley":
		shape.ring = shape.pulley
		nodes = shape.spool(.86, .23)
	case "crank":
		nodes = shape.crank()
	case "base":
		nodes = []mechanismNode{shape.block("base", 0, part.Size, part.Finish)}
	default:
		return nil, fmt.Errorf("unknown workshop solid %q", part.Kind)
	}
	return nodes, nil
}

// toothedWheel scales the stock gear to the requested toothed-wheel dimensions.
func (shape workshopShape) toothedWheel() mechanismNode {
	solid := shape.gear
	if shape.Teeth != 0 {
		solid.Teeth = shape.Teeth
	}
	// Native addendum is .8 times the module. The requested radius is the tip.
	solid.Radius = shape.r / (1 + 1.6/float64(solid.Teeth))
	solid.Bore, solid.Length, solid.Finish = shape.b, shape.h, shape.Finish
	return mechanismNode{ID: "teeth-and-web", Solid: &solid}
}

// round describes a cylindrical component with an optional bore.
func (shape workshopShape) round(id string, z, radius, bore, length float64, finish string) mechanismNode {
	solid := shape.ring
	solid.Radius, solid.Bore, solid.Length, solid.Finish = radius, bore, length, finish
	return mechanismNode{ID: id, At: [3]float64{0, 0, z}, Solid: &solid}
}

// cylinder places a solid cylinder at the requested workshop offset.
func (shape workshopShape) cylinder(id string, x, z, radius, length float64) mechanismNode {
	solid := shape.shaft
	solid.Radius, solid.Length, solid.Finish = radius, length, shape.Finish
	return mechanismNode{ID: id, At: [3]float64{x, 0, z}, Solid: &solid}
}

// block places a rectangular workshop part with its selected finish.
func (shape workshopShape) block(id string, x float64, size [3]float64, finish string) mechanismNode {
	solid := shape.box
	solid.Size, solid.Finish = size, finish
	return mechanismNode{ID: id, At: [3]float64{x, 0, 0}, Solid: &solid}
}

// flywheel builds the rim, hub and connecting sections of a flywheel.
func (shape workshopShape) flywheel() []mechanismNode {
	hub := max(.30*shape.r, 1.15*shape.b)
	rim := shape.round("rim", 0, shape.r, .80*shape.r, shape.h, shape.Finish)
	center := shape.round("hub", 0, hub, shape.b, shape.h, "brass")
	spoke := shape.block("spoke", (hub+.83*shape.r)/2,
		[3]float64{.85*shape.r - hub, .14 * shape.r, .55 * shape.h}, shape.Finish)
	spoke.Repeat = &mechanismRepeat{Count: 6, TurnDeg: 60}
	return []mechanismNode{rim, center, spoke}
}

// transportWheel builds the workshop transport wheel and its hub.
func (shape workshopShape) transportWheel() []mechanismNode {
	return []mechanismNode{
		shape.round("tread", 0, shape.r, .76*shape.r, shape.h, "dark"),
		shape.round("wheel-center", 0, .78*shape.r, shape.b, .72*shape.h, shape.Finish),
	}
}

// spool assembles a barrel with flanges using the supplied proportions.
func (shape workshopShape) spool(barrelRatio, flangeRatio float64) []mechanismNode {
	rim := shape.h * flangeRatio
	return []mechanismNode{
		shape.round("barrel", 0, barrelRatio*shape.r, shape.b, shape.h-2*rim, shape.Finish),
		shape.round("rear-flange", (rim-shape.h)/2, shape.r, shape.b, rim, shape.Finish),
		shape.round("front-flange", (shape.h-rim)/2, shape.r, shape.b, rim, shape.Finish),
	}
}

// bearing builds the bearing races around the specified shaft opening.
func (shape workshopShape) bearing() []mechanismNode {
	inner := max(.47*shape.r, 1.15*shape.b)
	const outer = .80
	rollers := shape.cylinder("roller", (inner+outer*shape.r)/2, 0, (outer*shape.r-inner)*.51, shape.h*.66)
	rollers.Solid.Finish = "steel"
	rollers.Repeat = &mechanismRepeat{Count: 8, TurnDeg: 45}
	return []mechanismNode{
		shape.round("outer-race", 0, shape.r, outer*shape.r, shape.h, shape.Finish),
		shape.round("inner-race", 0, inner, shape.b, shape.h, "brass"), rollers,
	}
}

// crank lays out the crank arms, journals and offset pin.
func (shape workshopShape) crank() []mechanismNode {
	return []mechanismNode{
		shape.cylinder("main-journal", 0, -.18*shape.h, .28*shape.r, .64*shape.h),
		shape.block("web", .24*shape.r, [3]float64{.88 * shape.r, .48 * shape.r, .24 * shape.h}, shape.Finish),
		shape.cylinder("offset-pin", .55*shape.r, .19*shape.h, .19*shape.r, .62*shape.h),
	}
}
