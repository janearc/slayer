package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

var engineComponentNames = []string{
	"intercooler", "turbocharger", "cylinder-head", "piston", "connecting-rod",
	"crankshaft", "supercharger", "hydraulic-manifold", "fuel-manifold",
	"propane-air-manifold", "intake-manifold",
}

var wideV12ComponentRows = func() map[string]maker {
	rows := map[string]maker{}
	if wideV12Error != nil {
		return rows
	}
	for _, name := range engineComponentNames {
		bank, cylinder := "right", 0
		switch name {
		case "crankshaft", "supercharger":
			bank = ""
		case "piston", "connecting-rod":
			cylinder = 1
		}
		row, _, err := VEngineComponent(wideV12Spec, name, bank, cylinder)
		if err != nil {
			panic(err)
		}
		rows[row.name] = row.how
	}
	return rows
}()

// EngineComponentReference names coincident mating frames in metres. Axes
// are right-handed. Mate frames use the same orientation when installed.
type EngineComponentReference struct {
	Component string                    `json:"component"`
	Bank      string                    `json:"bank,omitempty"`
	Cylinder  int                       `json:"cylinder,omitempty"`
	Installed maths.Subspace            `json:"installed-frame"`
	Anchors   map[string]maths.Subspace `json:"local-anchors"`
}

// VEngineComponent returns a separately placeable model and its attachment
// frames. Bank is "left", "right" or empty for a shared component.
// Cylinder numbers start at one.
func VEngineComponent(spec VEngineDisplaySpec, name, bank string, cylinder int) (Kind, EngineComponentReference, error) {
	if name == "rotating-throw" {
		if bank != "" || cylinder != 0 {
			return Kind{}, EngineComponentReference{}, fmt.Errorf("rotating throw spans both banks")
		}
		turn, err := NewVEngineThrow(spec)
		if err != nil {
			return Kind{}, EngineComponentReference{}, err
		}
		return kind{name: "wide-v12-rotating-throw", how: turn}, EngineComponentReference{
			Component: name, Anchors: map[string]maths.Subspace{"mount": maths.Local()},
		}, nil
	}
	switch name {
	case rotatingAssembly, shortBlock, longBlock, assembledEngine, engineCutaway:
		if bank != "" || cylinder != 0 {
			return Kind{}, EngineComponentReference{}, fmt.Errorf("%s spans both engine banks", name)
		}
		row, err := NewVEngineAssembly(spec, name)
		if err != nil {
			return Kind{}, EngineComponentReference{}, err
		}
		mounts, err := row.MountsAndBounds(0, 0)
		return kind{name: "wide-v12-" + name, how: row}, EngineComponentReference{Component: name, Anchors: mounts.Mounts}, err
	}
	if err := spec.check(); err != nil {
		return Kind{}, EngineComponentReference{}, err
	}
	e := engineLayout(spec)
	var side float64
	switch bank {
	case "":
	case "left":
		side = -1
	case "right":
		side = 1
	default:
		return Kind{}, EngineComponentReference{}, fmt.Errorf("unknown engine bank %q", bank)
	}
	if err := e.checkComponent(name, side, cylinder); err != nil {
		return Kind{}, EngineComponentReference{}, err
	}
	data := e.component(name, side, max(0, cylinder-1))
	bounds, err := data.bounds()
	if err != nil {
		return Kind{}, EngineComponentReference{}, err
	}
	maker := engineComponentMaker{part: data, box: bounds}
	return kind{name: "wide-v12-" + name, how: maker}, data.ref, nil
}

// checkComponent checks whether a module belongs to the centre, a bank or a named cylinder.
func (e vEngineLayout) checkComponent(name string, side float64, cylinder int) error {
	central := name == "crankshaft" || name == "supercharger"
	if central != (side == 0) {
		return fmt.Errorf("wrong bank for engine component %q", name)
	}
	switch name {
	case "piston", "connecting-rod":
		if cylinder < 1 || cylinder > e.spec.Cylinders/2 {
			return fmt.Errorf("cylinder %d is outside its bank", cylinder)
		}
		return nil
	case "turbocharger", "intercooler", "cylinder-head", "crankshaft", "supercharger",
		"hydraulic-manifold", "fuel-manifold", "propane-air-manifold", "intake-manifold":
	default:
		return fmt.Errorf("unknown engine component %q", name)
	}
	if cylinder != 0 {
		return fmt.Errorf("engine component %q applies to a whole bank or engine", name)
	}
	return nil
}

// EngineComponentReferences reports every kit instance of the supplied
// component kind, including both banks and all cylinders as appropriate.
func EngineComponentReferences(row Kind) []EngineComponentReference {
	if engine, ok := row.how.(VEngineAssembly); ok {
		mounts, _ := engine.MountsAndBounds(0, 0)
		return []EngineComponentReference{{Component: engine.view, Anchors: mounts.Mounts}}
	}
	part, ok := row.how.(engineComponentMaker)
	if !ok {
		return nil
	}
	e, reference := part.part.layout, part.part.ref
	if reference.Bank == "" {
		return []EngineComponentReference{reference}
	}
	var all []EngineComponentReference
	count := 1
	if reference.Cylinder != 0 {
		count = e.spec.Cylinders / 2
	}
	for _, side := range []float64{-1, 1} {
		for i := range count {
			all = append(all, e.component(reference.Component, side, i).ref)
		}
	}
	return all
}

// SnapEngineAnchor returns the child placement that makes its local
// anchor coincide with a target frame. These frames are rigid and unscaled.
func SnapEngineAnchor(local, target maths.Subspace) (maths.Subspace, error) {
	for _, f := range []maths.Subspace{local, target} {
		if !rigidEngineFrame(f) {
			return maths.Subspace{}, fmt.Errorf("engine anchor is not a finite right-handed unit frame")
		}
	}
	return snapEngineFrame(local, target), nil
}

// rigidEngineFrame checks the finite, right-handed unit basis required for anchor alignment.
func rigidEngineFrame(f maths.Subspace) bool {
	const tol = 1e-8
	if f.Scale != 0 && f.Scale != 1 || !finite(f.Origin.X) || !finite(f.Origin.Y) || !finite(f.Origin.Z) {
		return false
	}
	x, y, z := f.Orientation.Out(maths.XAxis), f.Orientation.Out(maths.YAxis), f.Orientation.Out(maths.ZAxis)
	return math.Abs(x.Len()-1) < tol && math.Abs(y.Len()-1) < tol &&
		math.Abs(z.Len()-1) < tol && x.Cross(y).Sub(z).Len() < tol &&
		math.Abs(x.Dot(y)) < tol && math.Abs(y.Dot(z)) < tol && math.Abs(z.Dot(x)) < tol
}

// snapEngineFrame computes the rigid placement that carries the local anchor onto its target.
func snapEngineFrame(local, target maths.Subspace) maths.Subspace {
	inverse := maths.Orientation{X: local.Orientation.In(maths.XAxis),
		Y: local.Orientation.In(maths.YAxis), Z: local.Orientation.In(maths.ZAxis)}
	turn := target.Orientation.Then(inverse)
	return maths.NewSubspace(target.Origin.Sub(turn.Out(local.Origin)), turn, 1)
}

// engineFrameAt creates a translation with identity orientation and unit scale.
func engineFrameAt(at maths.Vec) maths.Subspace {
	return maths.NewSubspace(at, maths.Identity, 1)
}

type vEngineComponent struct {
	layout vEngineLayout
	ref    EngineComponentReference
	draw   func(*gadgetAssembly)
}

type engineComponentMaker struct {
	part vEngineComponent
	box  maths.Box
}

// extent returns the standalone module’s checked bounding box.
func (row engineComponentMaker) extent(seed) (maths.Box, error) { return row.box, nil }

// made builds the standalone component at the default detail.
func (row engineComponentMaker) made(from seed) (good, error) { return row.madeAt(from, "quick") }

// madeAt builds the module in its own frame using the requested display detail.
func (row engineComponentMaker) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	a := gadgetAssembly{instrumentAssembly: instrumentAssembly{
		fine:   cut{around: int(spacecraftValue("sides-" + detail))},
		object: good{dressed: gadgetFinishes()},
	}}
	dressVEngine(&a)
	row.part.appendTo(&a, maths.Local())
	made, err := a.finish(row.box)
	if err != nil {
		return good{}, err
	}
	return *made, nil
}

// bounds builds a conservative local envelope before installation.
func (part vEngineComponent) bounds() (maths.Box, error) {
	a := gadgetAssembly{instrumentAssembly: instrumentAssembly{fine: cut{around: 96}}}
	part.appendTo(&a, maths.Local())
	if a.trouble != nil {
		return maths.Box{}, a.trouble
	}
	box := partBounds(a.object.parts)
	margin := maths.V(1, 1, 1).Scale(.005 * part.layout.bore)
	box.Min, box.Max = box.Min.Sub(margin), box.Max.Add(margin)
	return box, nil
}

// appendTo adds the module’s pieces to the assembly at the supplied frame.
func (part vEngineComponent) appendTo(a *gadgetAssembly, at maths.Subspace) {
	if a.trouble != nil {
		return
	}
	raw := gadgetAssembly{instrumentAssembly: instrumentAssembly{fine: a.fine}}
	part.draw(&raw)
	if raw.trouble != nil {
		a.trouble = raw.trouble
		return
	}
	move := snapEngineFrame(part.ref.Installed, at)
	for _, p := range raw.object.parts {
		p.space = p.space.Within(move)
		a.object.parts = append(a.object.parts, p)
	}
}

// installComponent aligns the module’s mount with the installed reference before appending it.
func (e vEngineLayout) installComponent(a *gadgetAssembly, name string, side float64, cylinder int) {
	part := e.component(name, side, cylinder)
	at := snapEngineFrame(part.ref.Anchors["mount"], part.ref.Installed)
	part.appendTo(a, at)
}
