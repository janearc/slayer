package manufacture

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

type vehicleBaySpec struct {
	Name       string     `yaml:"name"`
	HostMount  string     `yaml:"host-mount"`
	Guest      string     `yaml:"guest"`
	GuestMount string     `yaml:"guest-mount"`
	Min        [3]float64 `yaml:"min"`
	Max        [3]float64 `yaml:"max"`
	Wall       float64    `yaml:"wall"`
	Clearance  float64    `yaml:"clearance"`
	Scale      *float64   `yaml:"display-scale"`
	Omit       []string   `yaml:"omit"`
}

// VehicleInstallation records a static mate and the conservative envelope of
// the swept guest in the bay's own frame, where the cavity walls are defined.
type VehicleInstallation struct {
	Name       string             `json:"name"`
	HostMount  string             `json:"host-mount"`
	Guest      string             `json:"guest"`
	GuestMount string             `json:"guest-mount"`
	Scale      float64            `json:"display-scale"`
	Cavity     maths.Box          `json:"cavity-metres"`
	Swept      maths.Box          `json:"swept-metres"`
	Margins    [6]float64         `json:"clearance-by-face-metres"`
	Fit        assembly.FitReport `json:"fit"`
	Omitted    []string           `json:"omitted-components,omitempty"`
}

type vehicleBay struct {
	report VehicleInstallation
	frame  maths.Subspace
	guest  maths.Subspace
	wall   float64
	model  mechanismView
}

// addBay checks the bay fit and adds it under the named vehicle mount.
func (row *vehicleProfile) addBay(spec vehicleBaySpec) error {
	seat, found := row.mounts[spec.HostMount]
	if !found || !vehicleName(spec.Name) || !vehicleDims(spec.Wall) ||
		!vehicleValues(spec.Min[:], 10000) || !vehicleValues(spec.Max[:], 10000) ||
		!vehicleValues([]float64{spec.Clearance}, 1000) || spec.Clearance < 0 {
		return fmt.Errorf("invalid name, host seat or cavity dimensions")
	}
	cavity := maths.NewBox(vehicleVec(spec.Min), vehicleVec(spec.Max))
	size := cavity.Max.Sub(cavity.Min)
	if !vehicleDims(size.X, size.Y, size.Z) {
		return fmt.Errorf("cavity must have positive width, height and length")
	}
	for _, old := range row.bays {
		if old.report.Name == spec.Name || old.report.HostMount == spec.HostMount {
			return fmt.Errorf("duplicate bay or claimed seat")
		}
	}
	guest, known := propulsionBook()[spec.Guest]
	if !known {
		return fmt.Errorf("unknown power-unit gadget %q", spec.Guest)
	}
	view, err := guest.load()
	if err != nil {
		return err
	}
	if len(spec.Omit) != 0 {
		view, err = vehicleGuestView(view, spec.Omit)
		if err != nil {
			return err
		}
	}
	datum, found := view.mounts[spec.GuestMount]
	if !found {
		return fmt.Errorf("guest does not export mount %q", spec.GuestMount)
	}
	fixed, still := thing.FixedFrame(datum)
	if !still || !assembly.Rigid(fixed) {
		return fmt.Errorf("guest mount %q moves or is not rigid", spec.GuestMount)
	}
	scale := 1.0
	if spec.Scale != nil {
		scale = *spec.Scale
	}
	if !vehicleValues([]float64{scale}, 4) || scale < .05 {
		return fmt.Errorf("invalid authored display scale")
	}
	inside := placeVehicleGuest(fixed, scale)
	pose := inside.Within(seat)
	mate := fixed.Within(pose)
	mate.Scale = 1 // datum orientation is rigid even for a display-scale guest
	report := assembly.CheckReference(&assembly.Node{Name: "installation",
		Children: []*assembly.Node{
			{Name: "vehicle", Attachments: map[string]assembly.Attachment{"seat": {Frame: seat}}},
			{Name: "gadget", Attachments: map[string]assembly.Attachment{"case": {Frame: mate}}},
		},
		Mates: []assembly.Mate{{Name: "mount", A: assembly.AttachmentRef{Child: "vehicle", Name: "seat"},
			B:         assembly.AttachmentRef{Child: "gadget", Name: "case"},
			Tolerance: assembly.FrameTolerance{MaxPosErrM: 1e-7, MaxAngleRad: 1e-7}}},
	})
	if issue := report.FirstViolation(); issue != "" {
		return fmt.Errorf("%s", issue)
	}
	observed, err := view.MountsAndBounds(0, 0)
	if err != nil || !observed.BoundKnown {
		return fmt.Errorf("guest has no conservative swept bound")
	}
	swept := transformed(observed.Bounds, inside)
	lo, hi := swept.Min.Sub(cavity.Min), cavity.Max.Sub(swept.Max)
	margins := [6]float64{lo.X, hi.X, lo.Y, hi.Y, lo.Z, hi.Z}
	clearance := math.Inf(1)
	for _, margin := range margins {
		clearance = min(clearance, margin)
	}
	if clearance < spec.Clearance {
		return fmt.Errorf("swept clearance %.4f m below %.4f m", clearance, spec.Clearance)
	}
	report.Issues = append(report.Issues, assembly.FitIssue{
		Name: "cavity-clearance", Status: assembly.FitOK,
		Comparisons: []assembly.FitComparison{{Quantity: "six-face minimum", Unit: "m", Measured: clearance, Limit: spec.Clearance, Minimum: true}},
	})
	placed := transformed(swept, seat)
	for _, other := range row.bays {
		if vehicleBoxesOverlap(placed, transformed(other.report.Swept, other.frame)) {
			return fmt.Errorf("swept volume overlaps bay %q", other.report.Name)
		}
	}
	row.bays = append(row.bays, vehicleBay{frame: seat, guest: pose, wall: spec.Wall, model: view,
		report: VehicleInstallation{Name: spec.Name, HostMount: spec.HostMount, Guest: spec.Guest,
			GuestMount: spec.GuestMount, Scale: scale, Cavity: cavity, Swept: swept, Margins: margins, Fit: report,
			Omitted: slices.Clone(spec.Omit)},
	})
	return nil
}

// An installation can leave a display stand or an external propeller outside
// the bay. The same selected leaves are measured and staged.
func vehicleGuestView(view mechanismView, omit []string) (mechanismView, error) {
	if len(omit) > 16 {
		return mechanismView{}, fmt.Errorf("too many omitted guest components")
	}
	matched := make(map[string]bool, len(omit))
	all := view.parts
	view.parts = make([]mechanismPart, 0, len(all))
	for _, part := range all {
		excluded := false
		for _, name := range omit {
			if part.path == name || strings.HasPrefix(part.path, name+"/") {
				matched[name] = true
				excluded = true
			}
		}
		if excluded {
			continue
		}
		bounds := part.swept()
		if len(view.parts) == 0 {
			view.bounds = bounds
		} else {
			view.bounds = enclosing(view.bounds, bounds)
		}
		view.parts = append(view.parts, part)
	}
	if len(matched) != len(omit) || len(view.parts) == 0 {
		return mechanismView{}, fmt.Errorf("unknown, duplicate or exhaustive omitted guest components")
	}
	return view, nil
}

// placeVehicleGuest aligns a guest’s scaled datum with the bay reference frame.
func placeVehicleGuest(datum maths.Subspace, scale float64) maths.Subspace {
	inverse := maths.Orientation{
		X: datum.Orientation.In(maths.XAxis), Y: datum.Orientation.In(maths.YAxis), Z: datum.Orientation.In(maths.ZAxis),
	}
	return maths.NewSubspace(inverse.Out(datum.Origin).Scale(-scale), inverse, scale)
}

// vehicleBoxesOverlap checks whether two boxes overlap with positive extent on all axes.
func vehicleBoxesOverlap(a, b maths.Box) bool {
	return a.Min.X < b.Max.X && a.Max.X > b.Min.X && a.Min.Y < b.Max.Y && a.Max.Y > b.Min.Y &&
		a.Min.Z < b.Max.Z && a.Max.Z > b.Min.Z
}

// VehicleInstallations returns the checked vehicle-to-gadget mates.
func VehicleInstallations(kind Kind) ([]VehicleInstallation, error) {
	row, err := vehicleProfileOf(kind)
	if err != nil {
		return nil, err
	}
	report := make([]VehicleInstallation, 0, len(row.bays))
	for _, bay := range row.bays {
		entry := bay.report
		entry.Omitted = slices.Clone(entry.Omitted)
		entry.Fit.Issues = slices.Clone(entry.Fit.Issues)
		for i := range entry.Fit.Issues {
			entry.Fit.Issues[i].Comparisons = slices.Clone(entry.Fit.Issues[i].Comparisons)
		}
		report = append(report, entry)
	}
	return report, nil
}

// VehicleAssembly selects the mounted inspection view with its fitted bays.
func VehicleAssembly(kind Kind) (Kind, error) {
	row, err := vehicleProfileOf(kind)
	if err != nil {
		return Kind{}, err
	}
	if len(row.bays) == 0 {
		return Kind{}, fmt.Errorf("vehicle %q has no checked installations", kind.name)
	}
	row.mounted = true
	return Kind{name: kind.name + "-installed", how: row}, nil
}

// bound bounds the bay and its wall thickness.
func (b vehicleBay) bound() maths.Box {
	inset := maths.V(b.wall, b.wall, b.wall)
	cavity := b.report.Cavity
	return transformed(maths.NewBox(cavity.Min.Sub(inset), cavity.Max.Add(inset)), b.frame)
}

// draw builds the bay and its fitted display components.
func (b vehicleBay) draw(build *showcaseBuild) {
	cavity := b.report.Cavity
	size := cavity.Max.Sub(cavity.Min)
	centre := cavity.Min.Add(cavity.Max).Scale(.5)
	// The cutaway shows a shallow walled tray. The declared envelope also
	// limits the guest above the exposed tray.
	railHeight := size.Y * .32
	for _, side := range []float64{-1, 1} {
		rail := maths.V(centre.X+side*(size.X+b.wall)/2, cavity.Min.Y+railHeight/2, centre.Z)
		build.cuboid(showcaseDark, rail, maths.V(b.wall, railHeight, size.Z))
	}
	build.cuboid(showcaseDark, centre.Add(maths.V(0, -(size.Y+b.wall)/2, 0)), maths.V(size.X+2*b.wall, b.wall, size.Z))
}
