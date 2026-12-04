package manufacture

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"math"
	"regexp"
	"strings"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
	yaml "gopkg.in/yaml.v3"
)

const mechanismVersion = "gadget-assembly/v1"

var mechanismName = regexp.MustCompile("^[a-z][a-z0-9-]*$")

type mechanismSpec struct {
	Version       string                    `yaml:"version"`
	Name          string                    `yaml:"name"`
	Title         string                    `yaml:"title"`
	Sources       []string                  `yaml:"sources"`
	GeometryNotes string                    `yaml:"geometry-notes"`
	Drives        map[string]assembly.Drive `yaml:"drives"`
	Mounts        map[string]mechanismMount `yaml:"mounts,omitempty"`
	Libraries     []string                  `yaml:"libraries,omitempty"`
	templates     map[string][]mechanismNode
	Parts         []mechanismNode `yaml:"parts"`
}

type mechanismMount struct {
	At     [3]float64 `yaml:"at"`
	Rotate [3]float64 `yaml:"rotate-deg,omitempty"`
	On     string     `yaml:"on,omitempty"`
}

type mechanismNode struct {
	ID            string            `yaml:"id"`
	At            [3]float64        `yaml:"at,omitempty"`
	Rotate        [3]float64        `yaml:"rotate-deg,omitempty"`
	Spread        [3]float64        `yaml:"explode,omitempty"`
	Scale         *float64          `yaml:"scale,omitempty"`
	Cover         bool              `yaml:"cover,omitempty"`
	Use           string            `yaml:"use,omitempty"`
	DriveBindings map[string]string `yaml:"bind-drives,omitempty"`
	PhaseDeg      float64           `yaml:"phase-deg,omitempty"`
	Joint         *mechanismJoint   `yaml:"joint,omitempty"`
	Repeat        *mechanismRepeat  `yaml:"repeat,omitempty"`
	Solid         *mechanismSolid   `yaml:"solid,omitempty"`
	Lamp          *mechanismLamp    `yaml:"lamp,omitempty"`
	Vary          *mechanismVary    `yaml:"vary,omitempty"`
	Settle        *mechanismSettle  `yaml:"settle,omitempty"`
	Parts         []mechanismNode   `yaml:"parts,omitempty"`
}

type mechanismJoint struct {
	Kind        string   `yaml:"kind"`
	Drive       string   `yaml:"drive"`
	Ratio       *float64 `yaml:"ratio,omitempty"`
	PhaseDeg    float64  `yaml:"phase-deg,omitempty"`
	BoreDeg     float64  `yaml:"bore-deg,omitempty"`
	ThrowM      float64  `yaml:"throw-m,omitempty"`
	RodM        float64  `yaml:"rod-m,omitempty"`
	MasterM     float64  `yaml:"master-m,omitempty"`
	MasterDeg   float64  `yaml:"master-deg,omitempty"`
	ArticulateM float64  `yaml:"articulation-m,omitempty"`
	TravelM     float64  `yaml:"travel-m,omitempty"`
	WidthDeg    float64  `yaml:"width-deg,omitempty"`
	SunTeeth    int      `yaml:"sun-teeth,omitempty"`
	PlanetTeeth int      `yaml:"planet-teeth,omitempty"`
	RingTeeth   int      `yaml:"ring-teeth,omitempty"`
}

type mechanismRepeat struct {
	Count   int        `yaml:"count"`
	Step    [3]float64 `yaml:"step,omitempty"`
	TurnDeg float64    `yaml:"turn-deg,omitempty"`
}

type mechanismSolid struct {
	Kind      string     `yaml:"kind"`
	Finish    string     `yaml:"finish"`
	Size      [3]float64 `yaml:"size,omitempty"`
	Radius    float64    `yaml:"radius,omitempty"`
	Bore      float64    `yaml:"bore,omitempty"`
	Length    float64    `yaml:"length,omitempty"`
	SweepDeg  float64    `yaml:"sweep-deg,omitempty"`
	Taper     float64    `yaml:"taper,omitempty"`
	Wire      float64    `yaml:"wire,omitempty"`
	Turns     float64    `yaml:"turns,omitempty"`
	Teeth     int        `yaml:"teeth,omitempty"`
	Rim       float64    `yaml:"rim,omitempty"`
	Eccentric float64    `yaml:"eccentric-m,omitempty"`
	Wall      float64    `yaml:"wall-m,omitempty"`
	// Profile is a turned solid's points, each a radius and a height.
	Profile [][2]float64 `yaml:"profile,omitempty"`
	// Path is a tube's points, which it bends smoothly through.
	Path [][3]float64 `yaml:"path,omitempty"`
}

type mechanismPart struct {
	path     string
	solid    mechanismSolid
	motion   thing.Motion
	frames   []mechanismFrame
	animated bool
	lamp     *mechanismLamp
}

type mechanismFrame struct {
	trans        maths.Subspace
	joint        thing.Motion
	travel       float64
	displacement maths.Vec
}

type mechanismMaker struct {
	templates map[string][]mechanismNode
	active    map[string]bool
	anchors   map[string]thing.Motion
	count     int
	parts     []mechanismPart
}

type mechanismView struct {
	name   string
	notes  string
	parts  []mechanismPart
	bounds maths.Box
	mounts map[string]thing.Motion
}

const (
	mechanismCopper slot = gadgetTip + 1 + iota
	mechanismBoard
	mechanismCeramic
	mechanismConcrete
	mechanismAsphalt
	mechanismSand
	mechanismSea
	mechanismPolishedCopper
	mechanismDulledCopper
	mechanismFloatGlass
	mechanismOxideSteel
	mechanismKraftPaper
	mechanismWax
)

// mechanismFinishes are the finishes a solid may name, but the woods,
// which woods.yaml names and each part wears as its own board.
var mechanismFinishes = map[string]slot{
	"casting": gadgetCasting, "paint": gadgetCover, "steel": gadgetHardware,
	"hot": gadgetExhaust, "dark": gadgetBlack, "fin": gadgetFin,
	"blade": gadgetBlade, "brass": gadgetTip,
	"copper": mechanismCopper, "board": mechanismBoard, "ceramic": mechanismCeramic,
	"concrete": mechanismConcrete, "asphalt": mechanismAsphalt,
	"sand": mechanismSand, "sea": mechanismSea,
	"polished-copper": mechanismPolishedCopper,
	"dulled-copper":   mechanismDulledCopper,
	"float-glass":     mechanismFloatGlass,
	"oxide-steel":     mechanismOxideSteel,
	"kraft-paper":     mechanismKraftPaper,
	"wax":             mechanismWax,
}

// ReadGadgetAssembly compiles a versioned YAML mechanism into a maker for
// ordinary set staging. Named paths select subassemblies in installed space.
func ReadGadgetAssembly(file string, raw []byte, component string) (Kind, error) {
	return ReadGadgetAssemblyWithLibraries(file, raw, component, nil)
}

// ReadGadgetAssemblyWithLibraries resolves template libraries through the provided source loader.
func ReadGadgetAssemblyWithLibraries(file string, raw []byte, component string, load func(string) ([]byte, error)) (Kind, error) {
	spec, err := readMechanism(raw)
	if err == nil {
		err = spec.loadLibraries(load)
	}
	if err == nil {
		var view mechanismView
		view, err = mechanismSelection(spec, component)
		if err == nil {
			return kind{name: view.name, how: view}, nil
		}
	}
	return Kind{}, fmt.Errorf("%s: gadget assembly: %w", file, err)
}

// readMechanism is a profile read strictly, one document of known fields,
// with its version, names, sources and drives checked.
func readMechanism(raw []byte) (mechanismSpec, error) {
	var spec mechanismSpec
	if len(raw) > 1<<20 {
		return spec, fmt.Errorf("profile exceeds 1 MiB")
	}
	reading := yaml.NewDecoder(bytes.NewReader(raw))
	reading.KnownFields(true)
	if err := reading.Decode(&spec); err != nil {
		return spec, err
	}
	if err := reading.Decode(new(any)); err != io.EOF {
		return spec, fmt.Errorf("expected one YAML document")
	}
	if spec.Version != mechanismVersion || !mechanismName.MatchString(spec.Name) ||
		spec.Title == "" || spec.GeometryNotes == "" || len(spec.Sources) == 0 ||
		len(spec.Parts) == 0 {
		return spec, fmt.Errorf("version, name, title, sources, geometry notes and parts are required")
	}
	for name, drive := range spec.Drives {
		if !mechanismName.MatchString(name) {
			return spec, fmt.Errorf("invalid drive name %q", name)
		}
		if err := drive.Validate(); err != nil {
			return spec, fmt.Errorf("drive %q: %w", name, err)
		}
	}
	for _, source := range spec.Sources {
		if !strings.HasPrefix(source, "https://") || len(source) <= len("https://") {
			return spec, fmt.Errorf("invalid source %q", source)
		}
	}
	return spec, nil
}

// mechanismSelection is the view of a profile a component asks for: a
// mode, assembled, exploded or cutaway, and the parts under a path.
func mechanismSelection(spec mechanismSpec, component string) (mechanismView, error) {
	viewMode, pathFilter := "assembled", component
	switch mode, sub, _ := strings.Cut(component, "/"); mode {
	case "", "assembled", "exploded", "cutaway":
		viewMode, pathFilter = mode, sub
	}
	build := mechanismMaker{templates: spec.templates, active: map[string]bool{}}
	view := mechanismView{name: spec.Name, notes: spec.GeometryNotes, mounts: map[string]thing.Motion{"mount": thing.Still(maths.Local())}}
	build.anchors = make(map[string]thing.Motion, len(spec.Mounts))
	for name, mounted := range spec.Mounts {
		if !mechanismName.MatchString(name) || !mechanismVector(mounted.At) || !mechanismVector(mounted.Rotate) {
			return mechanismView{}, fmt.Errorf("invalid mounting frame %q", name)
		}
		if mounted.On != "" {
			build.anchors[mounted.On] = nil
		}
	}
	if err := build.expand(spec.Parts, spec.Drives, "", nil, false, viewMode, 0, 0); err != nil {
		return mechanismView{}, err
	}
	for name, mounted := range spec.Mounts {
		parent := build.anchors[mounted.On]
		if mounted.On != "" && parent == nil {
			return mechanismView{}, fmt.Errorf("mount %q refers to unknown instance %q", name, mounted.On)
		}
		local := maths.NewSubspace(mechanismVec(mounted.At), mechanismRotation(mounted.Rotate), 1)
		view.mounts[name] = thing.WithinMotion(thing.Still(local), parent)
	}
	if component != "" && component != "assembled" {
		view.name += "-" + strings.ReplaceAll(component, "/", "-")
	}
	for _, part := range build.parts {
		if pathFilter == "" || part.path == pathFilter || strings.HasPrefix(part.path, pathFilter+"/") {
			bounds := part.swept()
			if len(view.parts) == 0 {
				view.bounds = bounds
			} else {
				view.bounds = enclosing(view.bounds, bounds)
			}
			view.parts = append(view.parts, part)
		}
	}
	if len(view.parts) == 0 {
		return view, fmt.Errorf("component %q has no parts", component)
	}
	return view, nil
}

// expand walks a list of nodes, each repeat of each, into the maker's
// leaf parts, carrying the frames above them and whether they move.
func (build *mechanismMaker) expand(nodes []mechanismNode, drives map[string]assembly.Drive,
	prefix string, frames []mechanismFrame, animated bool, view string, depth int, phase float64,
) error {
	if depth >= 16 {
		return fmt.Errorf("assembly exceeds 16 nested levels at %s", prefix)
	}
	names := map[string]bool{}
	for _, node := range nodes {
		if !mechanismName.MatchString(node.ID) {
			return fmt.Errorf("%s%s needs a valid id", prefix, node.ID)
		}
		parts, available, err := build.children(node, drives)
		if err != nil {
			return fmt.Errorf("%s%s: %w", prefix, node.ID, err)
		}
		nodePhase := phase + node.PhaseDeg
		if !mechanismVector(node.At) || !mechanismVector(node.Rotate) || !mechanismVector(node.Spread) {
			return fmt.Errorf("%s%s has an invalid placement", prefix, node.ID)
		}
		if node.Scale != nil && !(*node.Scale >= .01 && *node.Scale <= 100) {
			return fmt.Errorf("%s%s scale must be between .01 and 100", prefix, node.ID)
		}
		frame, err := node.jointFrame(available, nodePhase)
		if err != nil {
			return fmt.Errorf("%s%s: %w", prefix, node.ID, err)
		}
		repeat := mechanismRepeat{Count: 1}
		if node.Repeat != nil {
			repeat = *node.Repeat
			if repeat.Count < 2 || repeat.Count > 256 || !mechanismVector(repeat.Step) || !mechanismNumber(repeat.TurnDeg) ||
				(repeat.Step == [3]float64{} && (repeat.TurnDeg == 0 || math.Abs(repeat.TurnDeg)*float64(repeat.Count-1) >= 360)) {
				return fmt.Errorf("%s%s has an invalid repeat", prefix, node.ID)
			}
		}
		if node.Solid != nil {
			if err := node.Solid.validate(); err != nil {
				return fmt.Errorf("%s%s: %w", prefix, node.ID, err)
			}
		}
		if err := node.checkLamp(); err != nil {
			return fmt.Errorf("%s%s: %w", prefix, node.ID, err)
		}
		if err := node.checkStanding(); err != nil {
			return fmt.Errorf("%s%s: %w", prefix, node.ID, err)
		}
		for i := range repeat.Count {
			id := node.ID
			if node.Repeat != nil {
				id = fmt.Sprintf("%s-%d", id, i+1)
			}
			if names[id] {
				return fmt.Errorf("duplicate assembly id %s%s", prefix, id)
			}
			names[id] = true
			path := prefix + id
			frame.trans = node.Vary.varied(node.placement(repeat, i, view),
				path)
			if node.Settle != nil {
				if animated || frame.joint != nil {
					return fmt.Errorf("%s: %w", path, errMovingSettle)
				}
				if frame.trans, err = build.settled(*node.Settle, frames,
					frame); err != nil {
					return fmt.Errorf("%s: %w", path, err)
				}
			}
			if view == "exploded" && node.Spread != [3]float64{} {
				frame.displacement = frame.trans.Origin.Sub(node.placement(repeat, i, "assembled").Origin)
			}
			chain := append(append([]mechanismFrame(nil), frames...), frame)
			if _, requested := build.anchors[path]; requested {
				anchor := chain
				if view == "exploded" {
					anchor = append([]mechanismFrame(nil), chain...)
					for i := range anchor {
						anchor[i].trans.Origin = anchor[i].trans.Origin.Sub(anchor[i].displacement)
					}
				}
				build.anchors[path] = mechanismMotion(anchor)
			}
			moves := animated || frame.joint != nil
			if err := node.checkPlaced(moves, chain); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			if node.Solid == nil {
				childView := view
				if node.Cover && view == "cutaway" {
					childView = "hidden"
				}
				if node.Use != "" {
					build.active[node.Use] = true
				}
				err := build.expand(parts, available, path+"/", chain, moves, childView, depth+1, nodePhase)
				delete(build.active, node.Use)
				if err != nil {
					return err
				}
				continue
			}
			build.count++
			if build.count > 12_000 {
				return fmt.Errorf("assembly exceeds 12000 solid instances")
			}
			if view == "hidden" || view == "cutaway" && node.Cover {
				continue
			}
			build.parts = append(build.parts, mechanismPart{path, *node.Solid, mechanismMotion(chain), chain, moves, node.Lamp})
		}
	}
	return nil
}

// mechanismMotion is a chain of frames as one motion, the innermost last.
func mechanismMotion(frames []mechanismFrame) thing.Motion {
	var motion thing.Motion
	for _, frame := range frames {
		motion = thing.WithinMotion(thing.PlaceMotion(frame.joint, frame.trans), motion)
	}
	return motion
}

// children resolves an invocation without mutating the definition or outer bindings.
func (build *mechanismMaker) children(node mechanismNode, drives map[string]assembly.Drive) ([]mechanismNode, map[string]assembly.Drive, error) {
	if node.Use == "" {
		if (node.Solid == nil) == (len(node.Parts) == 0) || len(node.DriveBindings) != 0 || node.PhaseDeg != 0 {
			return nil, nil, fmt.Errorf("expected exactly one solid, child list or template invocation")
		}
		return node.Parts, drives, nil
	}
	parts, exists := build.templates[node.Use]
	if !exists || build.active[node.Use] || node.Solid != nil || len(node.Parts) != 0 || !mechanismNumber(node.PhaseDeg) {
		return nil, nil, fmt.Errorf("unknown, recursive or invalid template %q", node.Use)
	}
	if len(node.DriveBindings) == 0 {
		return parts, drives, nil
	}
	available := maps.Clone(drives)
	for name, target := range node.DriveBindings {
		drive, exists := drives[target]
		if !exists || !mechanismName.MatchString(name) {
			return nil, nil, fmt.Errorf("invalid drive binding %q to %q", name, target)
		}
		available[name] = drive
	}
	return parts, available, nil
}

// mechanismNumber is whether a number is one a profile may give.
func mechanismNumber(value float64) bool { return math.Abs(value) <= 100_000 }

// mechanismVector is whether each of three numbers is one a profile may give.
func mechanismVector(v [3]float64) bool {
	return mechanismNumber(v[0]) && mechanismNumber(v[1]) && mechanismNumber(v[2])
}

// mechanismVec is three numbers as a vector.
func mechanismVec(v [3]float64) maths.Vec { return maths.V(v[0], v[1], v[2]) }

// placement is where one repeat of a node stands in its parent, moved
// out along its explode offset in the exploded view.
func (node mechanismNode) placement(repeat mechanismRepeat, index int, view string) maths.Subspace {
	orientation := mechanismRotation(node.Rotate)
	at := mechanismVec(node.At)
	if view == "exploded" {
		at = at.Add(mechanismVec(node.Spread))
	}
	spin := maths.Rotation(maths.ZAxis, repeat.TurnDeg*float64(index)*maths.Degree)
	outside := maths.NewSubspace(mechanismVec(repeat.Step).Scale(float64(index)), spin, 1)
	scale := 1.0
	if node.Scale != nil {
		scale = *node.Scale
	}
	return maths.NewSubspace(at, orientation, scale).Within(outside)
}

// mechanismRotation is a turn of three angles in degrees, about z, y and x.
func mechanismRotation(degrees [3]float64) maths.Orientation {
	angle := mechanismVec(degrees).Scale(maths.Degree)
	return maths.Rotation(maths.ZAxis, angle.Z).
		Then(maths.Rotation(maths.YAxis, angle.Y)).
		Then(maths.Rotation(maths.XAxis, angle.X))
}

// jointFrame is the motion a node's joint gives it on its drive, or none,
// with each kind of joint's parameters checked.
func (node mechanismNode) jointFrame(drives map[string]assembly.Drive, instancePhase float64) (mechanismFrame, error) {
	joint := node.Joint
	if joint == nil {
		return mechanismFrame{}, nil
	}
	drive, known := drives[joint.Drive]
	if !known || !mechanismNumber(joint.PhaseDeg) {
		return mechanismFrame{}, fmt.Errorf("unknown drive or invalid phase")
	}
	if (joint.SunTeeth != 0 || joint.PlanetTeeth != 0 || joint.RingTeeth != 0) &&
		joint.Kind != "planet-carrier" && joint.Kind != "planet-spin" {
		return mechanismFrame{}, fmt.Errorf("tooth counts require a planetary joint")
	}
	if (joint.MasterM != 0 || joint.MasterDeg != 0 || joint.ArticulateM != 0) &&
		joint.Kind != "radial-rod" && joint.Kind != "radial-piston" {
		return mechanismFrame{}, fmt.Errorf("master linkage parameters require a radial joint")
	}
	switch joint.Kind {
	case "radial-rod", "radial-piston":
		if joint.Ratio != nil || joint.TravelM != 0 || joint.WidthDeg != 0 ||
			!mechanismNumber(joint.ThrowM) || !mechanismNumber(joint.RodM) || !mechanismNumber(joint.BoreDeg) ||
			!mechanismNumber(joint.MasterM) || !mechanismNumber(joint.MasterDeg) || !mechanismNumber(joint.ArticulateM) {
			return mechanismFrame{}, fmt.Errorf("invalid radial joint parameters")
		}
		link := assembly.RadialLinkage{
			Master: assembly.SliderCrank{Drive: drive, ThrowM: joint.ThrowM, LengthM: joint.MasterM,
				BoreDeg: joint.MasterDeg, PhaseDeg: joint.PhaseDeg},
			BoreDeg: joint.BoreDeg, RodM: joint.RodM, ArticulationM: joint.ArticulateM, Rod: joint.Kind == "radial-rod",
		}
		if err := link.Validate(); err != nil {
			return mechanismFrame{}, err
		}
		travel := joint.ThrowM + joint.ArticulateM
		if !link.Rod {
			travel += joint.RodM
		}
		return mechanismFrame{joint: link, travel: travel}, nil
	case "planet-carrier", "planet-spin":
		if joint.Ratio != nil || joint.TravelM != 0 || joint.WidthDeg != 0 || joint.ThrowM != 0 || joint.RodM != 0 || joint.BoreDeg != 0 {
			return mechanismFrame{}, fmt.Errorf("planetary motion is derived from tooth counts")
		}
		carrier, planet, err := assembly.FixedRingPlanetary(joint.SunTeeth, joint.PlanetTeeth, joint.RingTeeth)
		if err != nil {
			return mechanismFrame{}, err
		}
		ratio := carrier
		if joint.Kind == "planet-spin" {
			ratio = planet
		}
		return mechanismFrame{joint: assembly.Spin{Drive: drive, Ratio: ratio, PhaseDeg: joint.PhaseDeg + instancePhase}}, nil
	case "spin":
		ratio := joint.ratio()
		if ratio == 0 || !mechanismNumber(ratio) || joint.ThrowM != 0 || joint.RodM != 0 || joint.BoreDeg != 0 || joint.TravelM != 0 || joint.WidthDeg != 0 {
			return mechanismFrame{}, fmt.Errorf("invalid spin parameters")
		}
		return mechanismFrame{joint: assembly.Spin{Drive: drive, Ratio: ratio, PhaseDeg: joint.PhaseDeg + instancePhase}}, nil
	case "pulse":
		if joint.ThrowM != 0 || joint.RodM != 0 || joint.BoreDeg != 0 {
			return mechanismFrame{}, fmt.Errorf("invalid pulse parameters")
		}
		pulse := assembly.Pulse{Drive: drive, Ratio: joint.ratio(), PhaseDeg: joint.PhaseDeg + instancePhase,
			TravelM: joint.TravelM, WidthDeg: joint.WidthDeg}
		if err := pulse.Validate(); err != nil {
			return mechanismFrame{}, err
		}
		return mechanismFrame{joint: pulse}, nil
	case "rod", "piston":
		if joint.TravelM != 0 || joint.WidthDeg != 0 || joint.Ratio != nil || !mechanismNumber(joint.ThrowM) || !mechanismNumber(joint.RodM) || !mechanismNumber(joint.BoreDeg) {
			return mechanismFrame{}, fmt.Errorf("invalid slider-crank parameters")
		}
		slider := assembly.SliderCrank{Drive: drive, ThrowM: joint.ThrowM, LengthM: joint.RodM,
			PhaseDeg: joint.PhaseDeg, BoreDeg: joint.BoreDeg, Rod: joint.Kind == "rod"}
		if err := slider.Validate(); err != nil {
			return mechanismFrame{}, err
		}
		travel := joint.ThrowM
		if !slider.Rod {
			travel += joint.RodM
		}
		return mechanismFrame{joint: slider, travel: travel}, nil
	default:
		return mechanismFrame{}, fmt.Errorf("unknown joint %q", joint.Kind)
	}
}

// ratio is the joint's ratio to its drive, one where it gives none.
func (joint mechanismJoint) ratio() float64 {
	if joint.Ratio == nil {
		return 1
	}
	return *joint.Ratio
}
