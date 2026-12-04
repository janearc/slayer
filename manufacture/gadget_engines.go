package manufacture

import (
	"maps"
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

const (
	gadgetCasting slot = iota
	gadgetCover
	gadgetHardware
	gadgetExhaust
	gadgetBlack
	gadgetFin
	gadgetBlade
	gadgetTip
)

// These are static display specimens. Dimensions in metres, part profiles,
// mounting feet and finishes are authored to distinguish the engine families.
type engineGadget struct {
	halfWidth, height, front, rear float64
	build                          func(*gadgetAssembly)
}

// gadgetEngineRows registers the checked embedded engine displays.
func gadgetEngineRows() map[string]maker {
	if wideV12Error != nil {
		panic(wideV12Error)
	}
	wide, err := VEngineDisplay(wideV12Spec)
	if err != nil {
		panic(err)
	}
	full, _, err := VEngineComponent(wideV12Spec, assembledEngine, "", 0)
	if err != nil {
		panic(err)
	}
	rows := map[string]maker{
		WideV12Kind: wide.how,
		full.name:   full.how,
	}
	for name, row := range mechanicalEngineRows {
		rows[name] = row
	}
	for name, row := range propulsionBook() {
		rows[name] = row
	}
	maps.Copy(rows, wideV12ComponentRows)
	return rows
}

// extent returns the authored envelope of the engine display.
func (row engineGadget) extent(_ seed) (maths.Box, error) {
	return maths.Box{
		Min: maths.V(-row.halfWidth, 0, row.front),
		Max: maths.V(row.halfWidth, row.height, row.rear),
	}, nil
}

// made builds the engine display at the default detail.
func (row engineGadget) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt assembles the engine display with the requested mesh detail.
func (row engineGadget) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	display := gadgetAssembly{instrumentAssembly: instrumentAssembly{
		fine:   cut{around: int(spacecraftValue("sides-" + detail))},
		object: good{dressed: gadgetFinishes()},
	}}
	row.build(&display)
	bounds, _ := row.extent(from)
	made, err := display.finish(bounds)
	if err != nil {
		return good{}, err
	}
	return *made, nil
}

// Finishes are picked RGB display reflectances and glosses.
func gadgetFinishes() looks {
	return looks{
		gadgetCasting:  {Name: "gadget cast housing", Colour: maths.RGB(.37, .39, .41), Gloss: .17},
		gadgetCover:    {Name: "gadget painted cover", Colour: maths.RGB(.07, .09, .11), Gloss: .32},
		gadgetHardware: {Name: "gadget bright hardware", Colour: maths.RGB(.62, .65, .68), Gloss: .53},
		gadgetExhaust:  {Name: "gadget exhaust", Colour: maths.RGB(.25, .125, .073), Gloss: .20},
		gadgetBlack:    {Name: "gadget dark fittings", Colour: maths.RGB(.042, .047, .045), Gloss: .13},
		gadgetFin:      {Name: "gadget cooling fins", Colour: maths.RGB(.22, .25, .27), Gloss: .23},
		gadgetBlade:    {Name: "gadget rotor blade", Colour: maths.RGB(.095, .105, .11), Gloss: .31},
		gadgetTip:      {Name: "gadget blade tip", Colour: maths.RGB(.88, .57, .07), Gloss: .22},
	}
}

type gadgetAssembly struct{ instrumentAssembly }

// tint replaces one assembly finish’s linear-light colour.
func (a *gadgetAssembly) tint(role slot, colour maths.Light) {
	a.object.dressed[role].Colour = colour
}

// turned adds a turned radial profile using the requested local frame.
func (a *gadgetAssembly) turned(frame maths.Subspace, role slot, profile ...[2]float64) {
	a.add(roundProfile{turnedProfile{points: profile}}, frame, role)
}

// axial turns a radius/station profile about the fore-aft axis, forward at -z.
func (a *gadgetAssembly) axial(height float64, role slot, profile ...[2]float64) {
	frame := maths.NewSubspace(maths.V(0, height, 0), maths.Rotation(maths.XAxis, math.Pi/2), 1)
	a.turned(frame, role, profile...)
}

// A chamfered casing is lofted between the end sections of a low prism.
type gadgetCasing struct{ width, height, depth, bevel float64 }

// skin builds the casing faces and bevels from the authored dimensions.
func (shape gadgetCasing) skin(cut) surface {
	x, z := shape.width/2, shape.depth/2
	// Keep the inset end ring's straight edges positive on thin parts.
	clip := min(shape.bevel, .32*shape.width, .32*shape.depth, .45*shape.height)
	ring := func(y, inset float64) []maths.Vec {
		w, d := x-inset, z-inset
		return []maths.Vec{
			maths.V(-w+clip, y, -d), maths.V(w-clip, y, -d),
			maths.V(w, y, -d+clip), maths.V(w, y, d-clip),
			maths.V(w-clip, y, d), maths.V(-w+clip, y, d),
			maths.V(-w, y, d-clip), maths.V(-w, y, -d+clip),
		}
	}
	return geometry.Loft[face]([][]maths.Vec{
		ring(0, clip/2), ring(clip/2, 0),
		ring(shape.height-clip/2, 0), ring(shape.height, clip/2),
	})
}

// casing adds a bevelled casing at the supplied placement.
func (a *gadgetAssembly) casing(pose maths.Subspace, material slot, width, height, depth, bevel float64) {
	a.add(gadgetCasing{width, height, depth, bevel}, pose, material)
}

// gadgetAt gives a point an identity-oriented assembly frame.
func gadgetAt(x, y, z float64) maths.Subspace {
	return maths.NewSubspace(maths.V(x, y, z), maths.Identity, 1)
}

// feet gives a loose specimen two low display rails and a grounded origin.
func (a *gadgetAssembly) feet(width, height, depth float64) {
	for _, side := range []float64{-1, 1} {
		a.casing(gadgetAt(side*width/2, 0, 0), gadgetBlack, width/5, height, depth, .02)
	}
}
