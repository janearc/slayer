package manufacture

import (
	"fmt"
	"strings"
	"sync"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
	yaml "gopkg.in/yaml.v3"
)

const workshopLibrary = "propulsion/libraries/power-unit-hardware.yaml"

// WorkshopPart places a passive visual part in a common native assembly
// frame. Positions, sizes and bore diameters are in metres; rotations are
// XYZ degrees. Round parts use local Z as their axis.
type WorkshopPart struct {
	Name, Kind, Finish string
	At, Size, Rotate   [3]float64
	Bore               float64
	Teeth              int
}

type workshopStock struct{ gear, shaft, ring, pulley, box mechanismSolid }

var workshopPrototypes = sync.OnceValues(loadWorkshopStock)

// loadWorkshopStock loads the embedded mechanism parts used by workshop studies.
func loadWorkshopStock() (workshopStock, error) {
	raw, err := propulsionProfiles.ReadFile(workshopLibrary)
	if err != nil {
		return workshopStock{}, err
	}
	library, err := readGadgetLibrary(raw)
	if err != nil {
		return workshopStock{}, err
	}
	const pump = "external-gear-pump"
	const motor = "rotating-electrical-machine"
	var stock workshopStock
	for _, pick := range []struct {
		into *mechanismSolid
		book string
		path []string
		kind string
	}{
		{&stock.gear, pump, []string{"driving-gear", "gear"}, "gear"},
		{&stock.shaft, pump, []string{"driving-gear", "keyed-shaft"}, "cylinder"},
		{&stock.ring, motor, []string{"bearing"}, "ring"},
		{&stock.pulley, motor, []string{"shaft-and-field", "pulley"}, "ring"},
		{&stock.box, pump, []string{"casing"}, "box"},
	} {
		solid := workshopStockLeaf(library.Templates[pick.book], pick.path)
		if solid == nil || solid.Kind != pick.kind {
			return workshopStock{}, fmt.Errorf("packaged workshop component %s/%s needs a native %s", pick.book, strings.Join(pick.path, "/"), pick.kind)
		}
		*pick.into = *solid
	}
	return stock, nil
}

// workshopStockLeaf walks an authored node path to its solid part definition.
func workshopStockLeaf(nodes []mechanismNode, path []string) *mechanismSolid {
	for _, node := range nodes {
		if node.ID == path[0] {
			if len(path) == 1 {
				return node.Solid
			}
			return workshopStockLeaf(node.Parts, path[1:])
		}
	}
	return nil
}

// WorkshopStudy materializes a standalone native gadget profile from
// independently placed visual components and returns its checked bounds.
func WorkshopStudy(title string, parts []WorkshopPart) ([]byte, maths.Box, error) {
	if strings.TrimSpace(title) == "" || len(parts) == 0 || len(parts) > 64 {
		return nil, maths.Box{}, fmt.Errorf("a workshop study needs a title and 1 to 64 placed parts")
	}
	stock, err := workshopPrototypes()
	if err != nil {
		return nil, maths.Box{}, err
	}
	profile := mechanismSpec{Version: mechanismVersion, Name: "workshop-study", Title: title,
		Sources: []string{"https://github.com/janearc/slayer"},
		GeometryNotes: "Static visual workshop assembly. Gear, shaft, bearing, pulley and mounting prototypes come from Slayer's packaged " + workshopLibrary + ". " +
			"Compound display components are sized from those native forms. The layout carries no operating, manufacturing or load claims.",
		Drives: map[string]assembly.Drive{"display": {Hertz: 1}}, Mounts: map[string]mechanismMount{}}
	for _, part := range parts {
		if _, exists := profile.Mounts[part.Name]; exists {
			return nil, maths.Box{}, fmt.Errorf("two placed parts use the name %q", part.Name)
		}
		nodes, err := stock.component(part)
		if err != nil {
			return nil, maths.Box{}, fmt.Errorf("part %s: %w", part.Name, err)
		}
		profile.Parts = append(profile.Parts, mechanismNode{ID: part.Name, At: part.At, Rotate: part.Rotate, Parts: nodes})
		profile.Mounts[part.Name] = mechanismMount{On: part.Name}
	}
	raw, err := yaml.Marshal(profile)
	if err != nil {
		return nil, maths.Box{}, err
	}
	bounds, err := checkWorkshopStudy(raw, parts)
	if err != nil {
		return nil, maths.Box{}, err
	}
	return raw, bounds, nil
}

// checkWorkshopStudy loads the generated mechanism and measures the checked study bounds.
func checkWorkshopStudy(raw []byte, parts []WorkshopPart) (maths.Box, error) {
	kind, err := ReadGadgetAssembly("workshop-study", raw, "assembled")
	if err != nil {
		return maths.Box{}, err
	}
	provider, err := GadgetAssemblyProvider(kind)
	if err != nil {
		return maths.Box{}, err
	}
	pose, err := provider.PoseAt(0)
	if err != nil {
		return maths.Box{}, err
	}
	seen := map[string]bool{}
	for _, leaf := range pose.Parts {
		name, _, _ := strings.Cut(leaf.MeshID, "/")
		seen[name] = true
	}
	fit, err := provider.MountsAndBounds(0, 0)
	if err != nil {
		return maths.Box{}, err
	}
	span := fit.Bounds.Max.Sub(fit.Bounds.Min)
	if !fit.BoundKnown || !mechanismVector([3]float64{span.X, span.Y, span.Z}) ||
		min(span.X, span.Y, span.Z) <= 0 || max(span.X, span.Y, span.Z) > 5 {
		return maths.Box{}, fmt.Errorf("keep the complete native workshop within a 5 m span on each axis")
	}
	for _, part := range parts {
		mount, mounted := fit.Mounts[part.Name]
		want := mechanismRotation(part.Rotate)
		if !seen[part.Name] || !mounted || mount.Origin.Sub(mechanismVec(part.At)).Len() > 1e-9 ||
			mount.Orientation.Z.Sub(want.Z).Len() > 1e-9 || mount.Orientation.X.Sub(want.X).Len() > 1e-9 {
			return maths.Box{}, fmt.Errorf("the native profile did not retain part %s in its selected pose", part.Name)
		}
	}
	return fit.Bounds, nil
}
