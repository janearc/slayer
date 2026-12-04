package manufacture

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
	"gopkg.in/yaml.v3"
)

// VehicleProfileKind names a scene recipe which loads an authored vehicle.
const VehicleProfileKind = "vehicle"

type vehicleSpec struct {
	Version    int                      `yaml:"version"`
	Name       string                   `yaml:"name"`
	BaseTruck  string                   `yaml:"base-truck"`
	Paint      [3]float64               `yaml:"paint"`
	Trim       [3]float64               `yaml:"trim"`
	Mounts     map[string]vehicleSocket `yaml:"mounts"`
	Parts      []vehiclePartSpec        `yaml:"parts"`
	PowerUnits []VehiclePowerUnit       `yaml:"power-units"`
	Bays       []vehicleBaySpec         `yaml:"bays"`
}

// VehiclePowerUnit identifies a standalone gadget associated with a vehicle profile.
type VehiclePowerUnit struct {
	Kind  string `yaml:"kind" json:"kind"`
	Count int    `yaml:"count" json:"count"`
}

type vehicleSocket struct {
	At      [3]float64 `yaml:"at"`
	TurnDeg [3]float64 `yaml:"turn-deg"`
}

type vehiclePartSpec struct {
	vehicleSocket `yaml:",inline"`
	Name          string         `yaml:"name"`
	Shape         string         `yaml:"shape"`
	Finish        string         `yaml:"finish"`
	Mount         string         `yaml:"mount"`
	Stock         string         `yaml:"stock"`
	Mirror        bool           `yaml:"mirror"`
	Repeat        int            `yaml:"repeat"`
	Step          [3]float64     `yaml:"step"`
	Size          [3]float64     `yaml:"size"`
	Sections      [][]float64    `yaml:"sections"`
	Points        [][3]float64   `yaml:"points"`
	Radius        float64        `yaml:"radius"`
	Count         int            `yaml:"count"`
	Rate          *float64       `yaml:"rate-hz"`
	Panels        *vehiclePanels `yaml:"panels"`
	FitCover      bool           `yaml:"fit-cover"`
	FitOpening    *[2]int        `yaml:"fit-opening"`
}

type vehiclePart struct {
	spec   vehiclePartSpec
	frame  maths.Subspace
	hand   float64
	finish slot
	stock  Kind
	duct   vehicleDuctLoft
}

type vehicleProfile struct {
	paint, trim maths.Light
	mounts      map[string]maths.Subspace
	parts       []vehiclePart
	bounds      maths.Box
	powerUnits  []VehiclePowerUnit
	bays        []vehicleBay
	mounted     bool
	baseTruck   *truck
	model       string
}

var vehicleMaterials = map[string]slot{
	"": showcaseBody, "body": showcaseBody, "trim": showcaseAccent, "rubber": showcaseRubber,
	"metal": showcaseMetal, "dark": showcaseDark, "glass": showcaseGlass,
	"exhaust": showcaseHot, "brass": showcaseBrass,
}

//go:embed vehicles/*.yaml
var vehicleProfiles embed.FS

var vehicleRows = sync.OnceValue(func() map[string]maker {
	files, err := vehicleProfiles.ReadDir("vehicles")
	if err != nil {
		panic(err)
	}
	rows := make(map[string]maker, len(files))
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".yaml") {
			continue
		}
		name := strings.TrimSuffix(file.Name(), ".yaml")
		rows[name] = &builtinVehicle{name: name}
	}
	return rows
})

type builtinVehicle struct {
	name string
	once sync.Once
	row  vehicleProfile
	err  error
}

// load reads and checks the embedded profile once, including its registry name.
func (row *builtinVehicle) load() (vehicleProfile, error) {
	row.once.Do(func() {
		file := "vehicles/" + row.name + ".yaml"
		raw, err := vehicleProfiles.ReadFile(file)
		if err == nil {
			var kind Kind
			kind, err = ReadVehicleProfile(file, raw)
			if err == nil && kind.name != row.name {
				err = fmt.Errorf("%s: profile names %q", file, kind.name)
			}
			if err == nil {
				row.row = kind.how.(vehicleProfile)
			}
		}
		row.err = err
	})
	return row.row, row.err
}

// extent returns the embedded vehicle’s checked bounds without building its parts.
func (row *builtinVehicle) extent(from seed) (maths.Box, error) {
	profile, err := row.load()
	return profile.bounds, err
}

// made builds the embedded profile at the default detail.
func (row *builtinVehicle) made(from seed) (good, error) { return row.madeAt(from, "quick") }

// madeAt loads the embedded profile before building the requested representation.
func (row *builtinVehicle) madeAt(from seed, detail string) (good, error) {
	profile, err := row.load()
	if err != nil {
		return good{}, err
	}
	return profile.madeAt(from, detail)
}

// vehicleVec reads an authored coordinate triple in vehicle space.
func vehicleVec(values [3]float64) maths.Vec {
	return maths.V(values[0], values[1], values[2])
}

// frame applies the socket’s rotations in local order and mirrors them across X for the opposite side.
func (socket vehicleSocket) frame(hand float64) maths.Subspace {
	at := vehicleVec(socket.At)
	at.X *= hand
	x := maths.Rotation(maths.XAxis, socket.TurnDeg[0]*maths.Degree)
	y := maths.Rotation(maths.YAxis, hand*socket.TurnDeg[1]*maths.Degree)
	z := maths.Rotation(maths.ZAxis, hand*socket.TurnDeg[2]*maths.Degree)
	return maths.NewSubspace(at, z.Then(y).Then(x), 1)
}

// vehicleValues rejects NaN and magnitudes outside the allowed range.
func vehicleValues(values []float64, limit float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.Abs(value) > limit {
			return false
		}
	}
	return true
}

// vehicleDims keeps authored dimensions strictly positive and within the vehicle size limit.
func vehicleDims(values ...float64) bool {
	if !vehicleValues(values, 10000) {
		return false
	}
	for _, value := range values {
		if value < .00001 {
			return false
		}
	}
	return true
}

// valid checks a socket’s position and Euler angles before constructing a frame.
func (socket vehicleSocket) valid() bool {
	return vehicleValues(socket.At[:], 10000) && vehicleValues(socket.TurnDeg[:], 360)
}

// vehicleName accepts lowercase names with nonempty slash-separated components.
func vehicleName(name string) bool {
	if name == "" || len(name) > 96 {
		return false
	}
	return strings.Trim(name, "abcdefghijklmnopqrstuvwxyz0123456789-/") == "" &&
		!strings.HasPrefix(name, "/") && !strings.HasSuffix(name, "/") && !strings.Contains(name, "//")
}

// ReadVehicleProfile validates one YAML profile for ordinary scene staging.
func ReadVehicleProfile(file string, raw []byte) (Kind, error) {
	reader := yaml.NewDecoder(bytes.NewReader(raw))
	reader.KnownFields(true)
	var spec vehicleSpec
	if err := reader.Decode(&spec); err != nil {
		return Kind{}, fmt.Errorf("%s: %w", file, err)
	}
	if err := reader.Decode(new(any)); err != io.EOF {
		return Kind{}, fmt.Errorf("%s: expected one vehicle document", file)
	}
	profile, err := spec.compile()
	if err != nil {
		return Kind{}, fmt.Errorf("%s: %w", file, err)
	}
	return Kind{name: spec.Name, how: profile}, nil
}

// compile validates the authored profile and assembles its placement and bounds data.
func (spec vehicleSpec) compile() (vehicleProfile, error) {
	if spec.Version != 1 || !vehicleName(spec.Name) || strings.Contains(spec.Name, "/") ||
		(len(spec.Parts) == 0 && spec.BaseTruck == "") || len(spec.Parts) > 512 || len(spec.Mounts) > 512 {
		return vehicleProfile{}, fmt.Errorf("vehicle requires version 1, a name and 1–512 parts")
	}
	for _, colour := range [][3]float64{spec.Paint, spec.Trim} {
		for _, channel := range colour {
			if !(channel >= 0 && channel <= 1) {
				return vehicleProfile{}, fmt.Errorf("paint and trim require linear RGB channels between 0 and 1")
			}
		}
	}
	if len(spec.PowerUnits) > 16 {
		return vehicleProfile{}, fmt.Errorf("vehicle declares more than 16 power units")
	}
	powerKinds := make(map[string]bool, len(spec.PowerUnits))
	for _, unit := range spec.PowerUnits {
		_, known := propulsionBook()[unit.Kind]
		if !known || powerKinds[unit.Kind] || unit.Count <= 0 || unit.Count > 64 {
			return vehicleProfile{}, fmt.Errorf("invalid or repeated power-unit gadget %q", unit.Kind)
		}
		powerKinds[unit.Kind] = true
	}
	row := vehicleProfile{
		powerUnits: slices.Clone(spec.PowerUnits),
		model:      spec.Name,
		paint:      maths.RGB(spec.Paint[0], spec.Paint[1], spec.Paint[2]),
		trim:       maths.RGB(spec.Trim[0], spec.Trim[1], spec.Trim[2]),
		mounts:     make(map[string]maths.Subspace, len(spec.Mounts)),
	}
	if spec.BaseTruck != "" {
		base, known := truckRows()[spec.BaseTruck].(truck)
		if !known {
			return vehicleProfile{}, fmt.Errorf("unknown truck chassis %q", spec.BaseTruck)
		}
		rig, err := base.rigged()
		if err != nil {
			return vehicleProfile{}, err
		}
		row.baseTruck = &base
		row.bounds = rig.bounds()
	}
	for name, socket := range spec.Mounts {
		if !vehicleName(name) || !socket.valid() {
			return vehicleProfile{}, fmt.Errorf("invalid mount %q", name)
		}
		row.mounts[name] = socket.frame(1)
	}
	seen := make(map[string]bool, len(spec.Parts))
	for _, part := range spec.Parts {
		if !vehicleName(part.Name) || seen[part.Name] {
			return vehicleProfile{}, fmt.Errorf("invalid or duplicate part %q", part.Name)
		}
		seen[part.Name] = true
		if err := row.add(part); err != nil {
			return vehicleProfile{}, fmt.Errorf("part %q: %w", part.Name, err)
		}
		if len(row.parts) > 2048 {
			return vehicleProfile{}, fmt.Errorf("vehicle expands to more than 2048 parts")
		}
	}
	if len(spec.Bays) > 24 {
		return vehicleProfile{}, fmt.Errorf("vehicle declares more than 24 installation bays")
	}
	remaining := make(map[string]int, len(spec.PowerUnits))
	for _, unit := range spec.PowerUnits {
		remaining[unit.Kind] = unit.Count
	}
	for _, bay := range spec.Bays {
		if remaining[bay.Guest] == 0 {
			return vehicleProfile{}, fmt.Errorf("bay %q exceeds catalogue count for %q", bay.Name, bay.Guest)
		}
		remaining[bay.Guest]--
		if err := row.addBay(bay); err != nil {
			return vehicleProfile{}, fmt.Errorf("bay %q: %w", bay.Name, err)
		}
	}
	return row, nil
}

// add checks a part, resolves its mount and records every requested placement.
func (row *vehicleProfile) add(spec vehiclePartSpec) error {
	finish, known := vehicleMaterials[spec.Finish]
	if !known || !spec.vehicleSocket.valid() || !vehicleValues(spec.Step[:], 10000) ||
		spec.Repeat < 0 || spec.Repeat > 128 || (spec.Rate != nil && !vehicleValues([]float64{*spec.Rate}, 1000)) {
		return fmt.Errorf("invalid finish, placement, repeat count or rate")
	}
	if spec.Panels != nil && ((spec.Shape != "body" && spec.Shape != "foil") || !spec.Panels.valid(len(spec.Sections))) {
		return fmt.Errorf("panels require a valid layout on a body or foil")
	}
	if opening := spec.FitOpening; opening != nil &&
		(spec.Shape != "body" || spec.Panels == nil || spec.FitCover || spec.Panels.Around%2 != 0 ||
			opening[0] < 0 || opening[1] <= opening[0] || opening[1] >= len(spec.Sections)) {
		return fmt.Errorf("fit opening requires an even body panel layout and a valid pair of station indices")
	}
	if spec.Mirror && spec.Mount != "" {
		return fmt.Errorf("use explicit placement for a named mount")
	}
	parent := maths.Local()
	if spec.Mount != "" {
		var found bool
		parent, found = row.mounts[spec.Mount]
		if !found {
			return fmt.Errorf("unknown mount %q", spec.Mount)
		}
	}
	item := vehiclePart{spec: spec, finish: finish}
	bounds, err := item.localBounds()
	if err != nil {
		return err
	}
	hands := []float64{1}
	if spec.Mirror {
		hands = append(hands, -1)
	}
	for _, hand := range hands {
		for index := range max(1, spec.Repeat) {
			item.hand = hand
			socket := spec.vehicleSocket
			for axis := range socket.At {
				socket.At[axis] += float64(index) * spec.Step[axis]
			}
			item.frame = socket.frame(hand).Within(parent)
			local := bounds
			if hand < 0 && (spec.Shape == "foil" || spec.Shape == "beam" || spec.Shape == "duct-loft") {
				local.Min.X, local.Max.X = -bounds.Max.X, -bounds.Min.X
			}
			placed := transformed(local, item.frame)
			if len(row.parts) == 0 && row.baseTruck == nil {
				row.bounds = placed
			} else {
				row.bounds = enclosing(row.bounds, placed)
			}
			row.parts = append(row.parts, item)
		}
	}
	return nil
}

// vehicleCentred builds a box from positive half extents about the origin.
func vehicleCentred(x, y, z float64) maths.Box {
	hi := maths.V(x, y, z)
	return maths.NewBox(hi.Neg(), hi)
}

// localBounds checks the part’s geometry and computes its bounds before placement.
func (item *vehiclePart) localBounds() (maths.Box, error) {
	spec := item.spec
	x, y, z := spec.Size[0], spec.Size[1], spec.Size[2]
	switch spec.Shape {
	case "body", "foil", "tub":
		if spec.Shape == "body" && spec.Count != 0 && (spec.Count < 8 || spec.Count > 64 || spec.Count%4 != 0) {
			return maths.Box{}, fmt.Errorf("body facet count must be a multiple of four from 8 to 64")
		}
		return spec.sectionBounds()
	case "box":
		if vehicleDims(x, y, z) {
			return vehicleCentred(x/2, y/2, z/2), nil
		}
	case "beam":
		if vehicleDims(spec.Radius) && len(spec.Points) >= 2 && len(spec.Points) <= 32 {
			bounds := vehicleCentred(spec.Radius, spec.Radius, spec.Radius)
			var last maths.Vec
			var total maths.Box
			for i, point := range spec.Points {
				at := vehicleVec(point)
				if !vehicleValues(point[:], 10000) || (i > 0 && at.Near(last, .00001)) {
					return maths.Box{}, fmt.Errorf("invalid beam point %d", i+1)
				}
				placed := transformed(bounds, engineFrameAt(at))
				if i == 0 {
					total = placed
				} else {
					total = enclosing(total, placed)
				}
				last = at
			}
			return total, nil
		}
	case "wheel":
		if vehicleDims(x, y) && spec.Count >= 1 && spec.Count <= 48 {
			return vehicleCentred(.55*y, x*math.Sqrt2, x*math.Sqrt2), nil
		}
	case "duct":
		if vehicleDims(x, y, z) && y < x && spec.Count >= 0 && spec.Count <= 48 {
			return vehicleCentred(x*math.Sqrt2, x*math.Sqrt2, z/2), nil
		}
	case "rotor":
		if vehicleDims(x, y, z) && y < x && z < y && spec.Count >= 2 && spec.Count <= 48 {
			diagonal := math.Hypot(x, y/2) * math.Sqrt2
			return vehicleCentred(diagonal, diagonal, z*2), nil
		}
	case "duct-loft":
		loft, bounds, err := readVehicleDuct(spec.Sections)
		item.duct = loft
		return bounds, err
	case "stock":
		if _, ok := vehicleRows()[spec.Stock]; ok {
			return maths.Box{}, fmt.Errorf("stock needs an installed component kind")
		}
		row, err := KindNamed(spec.Stock)
		if err != nil {
			return maths.Box{}, fmt.Errorf("unknown stock component %q", spec.Stock)
		}
		item.stock = row
		return ExtentOf(row, Sow(1))
	}
	return maths.Box{}, fmt.Errorf("invalid %q geometry", spec.Shape)
}

// sectionBounds bounds one loft by its strictly ordered authored sections.
func (spec vehiclePartSpec) sectionBounds() (maths.Box, error) {
	if len(spec.Sections) < 2 || len(spec.Sections) > 48 {
		return maths.Box{}, fmt.Errorf("loft requires 2–48 sections")
	}
	var total maths.Box
	last := math.Inf(-1)
	for _, s := range spec.Sections {
		var box maths.Box
		switch {
		case spec.Shape == "body" && len(s) == 4 && vehicleValues(s, 10000) && s[0] > last && vehicleDims(s[1], s[3]-s[2]):
			box = maths.NewBox(maths.V(-s[1], s[2], s[0]), maths.V(s[1], s[3], s[0]))
		case spec.Shape == "tub" && len(s) == 6 && vehicleValues(s, 10000) && s[0] > last &&
			vehicleDims(s[4], s[1]-s[4], s[5]-s[2], s[3]-s[5]):
			box = maths.NewBox(maths.V(-s[1], s[2], s[0]), maths.V(s[1], s[3], s[0]))
		case spec.Shape == "foil" && len(s) == 5 && vehicleValues(s, 10000) && s[0] > last && vehicleDims(s[3], s[4]):
			box = maths.NewBox(maths.V(s[0], s[1]-s[4]/2, s[2]), maths.V(s[0], s[1]+s[4]/2, s[2]+s[3]))
		default:
			return maths.Box{}, fmt.Errorf("invalid or unordered %s sections", spec.Shape)
		}
		if math.IsInf(last, -1) {
			total = box
		} else {
			total = enclosing(total, box)
		}
		last = s[0]
	}
	return total, nil
}

// extent bounds the vehicle and includes bay loads when requested.
func (row vehicleProfile) extent(seed) (maths.Box, error) {
	bound := row.bounds
	if row.mounted {
		for _, bay := range row.bays {
			bound = enclosing(bound, bay.bound())
		}
	}
	return bound, nil
}

// made builds the authored profile at the default detail.
func (row vehicleProfile) made(from seed) (good, error) { return row.madeAt(from, "quick") }

// madeAt assembles the vehicle’s geometry, finishes and optional bay loads.
func (row vehicleProfile) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	finishes := vehicleFinishes(row.paint, row.trim)
	fine := cut{around: max(24, int(spacecraftValue("sides-"+detail)))}
	bound, _ := row.extent(from)
	result := good{extent: &bound, dressed: finishes}
	for _, item := range row.parts {
		if row.mounted && item.spec.FitCover {
			continue
		}
		if row.mounted && item.spec.FitOpening != nil {
			panels := *item.spec.Panels
			panels.openStations = *item.spec.FitOpening
			item.spec.Panels = &panels
		}
		parts := &showcaseBuild{gadgetAssembly{instrumentAssembly{
			fine: fine, object: good{dressed: finishes},
		}}}
		if item.spec.Shape == "stock" {
			installed, err := MakeWithComplexity(item.stock, Sow(1), detail)
			if err != nil {
				return good{}, err
			}
			native, err := installed.things(item.frame)
			if err != nil {
				return good{}, err
			}
			result.native = append(result.native, native...)
			continue
		}
		item.draw(parts)
		if parts.trouble != nil {
			return good{}, fmt.Errorf("part %q: %w", item.spec.Name, parts.trouble)
		}
		for _, piece := range parts.object.parts {
			piece.space = piece.space.Within(item.frame)
			result.parts = append(result.parts, piece)
		}
		for _, piece := range parts.object.native {
			piece.Motion = thing.PlaceMotion(piece.Motion, item.frame)
			result.native = append(result.native, piece)
		}
	}
	if row.mounted {
		for _, bay := range row.bays {
			hardware := &showcaseBuild{gadgetAssembly{instrumentAssembly{fine: fine, object: good{dressed: finishes}}}}
			bay.draw(hardware)
			for _, piece := range hardware.object.parts {
				piece.space = piece.space.Within(bay.frame)
				result.parts = append(result.parts, piece)
			}
			made, err := bay.model.madeAt(from, detail)
			if err != nil {
				return good{}, err
			}
			pieces, err := made.things(bay.guest)
			if err != nil {
				return good{}, err
			}
			result.native = append(result.native, pieces...)
		}
	}
	if row.baseTruck != nil {
		base, err := row.baseTruck.detailed(from, row.model, row.mounted)
		if err != nil {
			return good{}, err
		}
		if len(result.native) == 0 && len(result.parts) == 0 {
			return base, nil
		}
		return gather(base, result)
	}
	return result, nil
}

// VehicleNamed resolves a built-in YAML vehicle.
func VehicleNamed(name string) (Kind, error) {
	how, found := vehicleRows()[name]
	if !found {
		return Kind{}, fmt.Errorf("unknown vehicle %q", name)
	}
	return kind{name: name, how: how}, nil
}

// vehicleProfileOf retrieves the checked profile from a built-in or explicitly loaded vehicle.
func vehicleProfileOf(row Kind) (vehicleProfile, error) {
	switch built := row.how.(type) {
	case vehicleProfile:
		return built, nil
	case *builtinVehicle:
		return built.load()
	default:
		return vehicleProfile{}, nil
	}
}

// VehiclePowerUnits returns the catalogue associations for a vehicle recipe.
func VehiclePowerUnits(row Kind) ([]VehiclePowerUnit, error) {
	profile, err := vehicleProfileOf(row)
	return slices.Clone(profile.powerUnits), err
}

// VehicleMount returns a named installation frame in the vehicle's space.
func VehicleMount(row Kind, name string) (maths.Subspace, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return maths.Subspace{}, err
	}
	if frame, ok := profile.mounts[name]; ok {
		return frame, nil
	}
	return maths.Subspace{}, fmt.Errorf("vehicle %q has no mount %q", row.name, name)
}
