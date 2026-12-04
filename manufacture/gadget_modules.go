package manufacture

import (
	"fmt"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
)

type mechanicalEngine struct {
	engineGadget
	build func(*engineModuleBuild)
}

var mechanicalEngineRows = map[string]mechanicalEngine{
	"merlin-v12":           {engineGadget{halfWidth: .55, height: 1.09, front: -1.20, rear: 1.15}, buildMerlin},
	"desmosedici-stradale": {engineGadget{halfWidth: .37, height: .63, front: -.41, rear: .44}, buildDesmosedici},
	"detroit-diesel-8v-71": {engineGadget{halfWidth: .67, height: 1.16, front: -.83, rear: .85}, buildDetroit},
	"shvetsov-ash-73tk":    {engineGadget{halfWidth: .75, height: 1.53, front: -.53, rear: .52}, buildShvetsov},
	"kuznetsov-nk-12":      {engineGadget{halfWidth: 2.81, height: 5.67, front: -2.75, rear: 2.59}, buildKuznetsov},
	"rb26dett":             {engineGadget{halfWidth: .38, height: .70, front: -.49, rear: .47}, buildRB26},
	"sr20det":              {engineGadget{halfWidth: .38, height: .70, front: -.36, rear: .32}, buildSR20},
	"mazda-13b":            {engineGadget{halfWidth: .39, height: .605, front: -.225, rear: .225}, buildMazda13B},
	"mazda-20b":            {engineGadget{halfWidth: .39, height: .605, front: -.29, rear: .29}, buildMazda20B},
}

// made builds the engine modules at the default detail.
func (row mechanicalEngine) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt builds the engine module assembly with the requested detail.
func (row mechanicalEngine) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	display := row.draw(detail)
	if _, err := display.reference("engine"); err != nil {
		return good{}, err
	}
	bounds, _ := row.extent(from)
	made, err := display.finish(bounds)
	if err != nil {
		return good{}, err
	}
	return *made, nil
}

// EngineModule describes a component in the installed engine's reference
// frame. Selecting a parent also selects its descendant modules.
type EngineModule struct {
	Name, Parent string
	Mount        maths.Subspace
}

type gadgetModule struct {
	EngineModule
	spread maths.Vec // translation relative to the parent in an exploded view
}

type engineModuleBuild struct {
	gadgetAssembly
	modules []gadgetModule
	owners  []string
	active  string
}

// module records one module’s parent, installed mount and exploded offset.
func (build *engineModuleBuild) module(name, parent string, mount maths.Subspace, spread maths.Vec) {
	build.modules = append(build.modules, gadgetModule{
		EngineModule: EngineModule{Name: name, Parent: parent, Mount: mount}, spread: spread,
	})
	build.use(name)
}

// use assigns the preceding run of geometry to its current owner. Runs
// can alternate between modules while retaining the catalogue's part order.
func (build *engineModuleBuild) use(name string) {
	for len(build.owners) < len(build.object.parts) {
		build.owners = append(build.owners, build.active)
	}
	build.active = name
}

// draw constructs the configured engine layout and its display module records.
func (row mechanicalEngine) draw(detail string) *engineModuleBuild {
	build := &engineModuleBuild{gadgetAssembly: gadgetAssembly{
		instrumentAssembly: instrumentAssembly{
			fine:   cut{around: int(spacecraftValue("sides-" + detail))},
			object: good{dressed: gadgetFinishes()},
		},
	}}
	row.build(build)
	build.use("")
	return build
}

// localEngineMount expresses an installed mount relative to its parent frame.
func localEngineMount(installed, parent maths.Subspace) maths.Subspace {
	return maths.NewSubspace(parent.In(installed.Origin), maths.Orientation{
		X: parent.Orientation.In(installed.Orientation.X),
		Y: parent.Orientation.In(installed.Orientation.Y),
		Z: parent.Orientation.In(installed.Orientation.Z),
	}, 1)
}

// reference resolves the checked reference frames for the named module layout.
func (build *engineModuleBuild) reference(name string) (map[string]gadgetModule, error) {
	root := &assembly.Node{Name: name, Frame: maths.Local()}
	layout := make(map[string]gadgetModule, len(build.modules))
	nodes := make(map[string]*assembly.Node, len(build.modules))
	tolerance := assembly.Tolerance{FrameTolerance: assembly.FrameTolerance{
		MaxPosErrM: 1e-8, MaxAngleRad: 1e-6,
	}}
	for _, module := range build.modules {
		if nodes[module.Name] != nil || !assembly.Rigid(module.Mount) {
			return nil, fmt.Errorf("manufacture: %s has an invalid or repeated module %q", name, module.Name)
		}
		parent, installed := root, maths.Local()
		if module.Parent != "" {
			parent = nodes[module.Parent]
			if parent == nil {
				return nil, fmt.Errorf("manufacture: %s module %q has no earlier parent %q", name, module.Name, module.Parent)
			}
			installed = layout[module.Parent].Mount
		}
		frame := localEngineMount(module.Mount, installed)
		node := &assembly.Node{Name: module.Name, Frame: frame,
			Attachments: map[string]assembly.Attachment{"mount": {Frame: maths.Local()}}}
		parent.Children = append(parent.Children, node)
		parent.Exported = append(parent.Exported, assembly.ExportedAttachment{
			Name: module.Name + "-seat", Child: assembly.AttachmentRef{Child: module.Name, Name: "mount"},
			Offset: maths.Local(), Expected: assembly.Attachment{Frame: frame}, Tolerance: tolerance,
		})
		layout[module.Name], nodes[module.Name] = module, node
	}
	for _, owner := range build.owners {
		if nodes[owner] == nil {
			return nil, fmt.Errorf("manufacture: %s geometry has unknown owner %q", name, owner)
		}
	}
	if report := assembly.CheckReference(root); report.HasViolation() {
		return nil, fmt.Errorf("manufacture: %s: %s", name, report.FirstViolation())
	}
	return layout, nil
}

// EngineGadgetModules returns the named modules and installed mount frames
// of one of the mechanical display engines.
func EngineGadgetModules(name string) ([]EngineModule, error) {
	row, ok := mechanicalEngineRows[name]
	if !ok {
		return nil, fmt.Errorf("manufacture: unknown mechanical engine %q", name)
	}
	build := row.draw("hull")
	if _, err := build.reference(name); err != nil {
		return nil, err
	}
	modules := make([]EngineModule, 0, len(build.modules))
	for _, module := range build.modules {
		modules = append(modules, module.EngineModule)
	}
	return modules, nil
}

// EngineGadgetDisplay selects a complete mechanical engine, an exploded
// view, or a named subtree. Installed views retain the engine's datum.
func EngineGadgetDisplay(name, component string) (Kind, error) {
	row, ok := mechanicalEngineRows[name]
	if !ok {
		return Kind{}, fmt.Errorf("manufacture: unknown mechanical engine %q", name)
	}
	if component == "" {
		return kind{name: name, how: row}, nil
	}
	if component != "exploded" {
		modules, err := EngineGadgetModules(name)
		if err != nil {
			return Kind{}, err
		}
		found := false
		for _, module := range modules {
			found = found || module.Name == component
		}
		if !found {
			return Kind{}, fmt.Errorf("manufacture: %s has no module %q", name, component)
		}
	}
	return kind{name: name + "-" + component,
		how: engineGadgetView{name: name, component: component, engine: row}}, nil
}

type engineGadgetView struct {
	name, component string
	engine          mechanicalEngine
}

// made builds the selected module view at the default detail.
func (row engineGadgetView) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt constructs the selected engine module view and its placed geometry.
func (row engineGadgetView) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	build := row.engine.draw(detail)
	if build.trouble != nil {
		return good{}, build.trouble
	}
	layout, err := build.reference(row.name)
	if err != nil {
		return good{}, err
	}
	display := good{dressed: build.object.dressed}
	for i, piece := range build.object.parts {
		shift := maths.Vec{}
		include := row.component == "exploded"
		for name := build.owners[i]; name != ""; name = layout[name].Parent {
			module := layout[name]
			include = include || name == row.component
			shift = shift.Add(module.spread)
		}
		if include {
			if row.component == "exploded" {
				piece.space.Origin = piece.space.Origin.Add(shift)
			}
			display.parts = append(display.parts, piece)
		}
	}
	return display, nil
}
