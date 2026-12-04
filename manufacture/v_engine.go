package manufacture

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/janearc/slayer/maths"
)

const (
	// WideV12Kind names the catalogue's built-in V12 specimen.
	WideV12Kind = "wide-v12"
	// VEngineDisplayKind names a display built from a custom recipe.
	VEngineDisplayKind = "v-engine-display"
)

// VEngineDisplaySpec describes a static two-bank display model. Counts and
// bore, stroke and angle are recipe inputs. Accessory geometry is authored
// relative to the bore and does not specify operating parameters.
type VEngineDisplaySpec struct {
	Cylinders                int               `yaml:"cylinders"`
	BankAngleDeg             float64           `yaml:"bank-angle-deg"`
	BoreMM                   float64           `yaml:"bore-mm"`
	StrokeMM                 float64           `yaml:"stroke-mm"`
	ValvesPerCylinder        int               `yaml:"valves-per-cylinder"`
	PlugsPerCylinder         int               `yaml:"plugs-per-cylinder"`
	DirectInjection          bool              `yaml:"direct-injection"`
	HydraulicValvetrain      bool              `yaml:"hydraulic-valvetrain"`
	CrankSupercharger        bool              `yaml:"crank-centrifugal-supercharger"`
	SuperchargerVoluteIn     float64           `yaml:"supercharger-volute-in"`
	SuperchargerOutletIn     float64           `yaml:"supercharger-outlet-in"`
	SuperchargerFlowCFM      float64           `yaml:"supercharger-flow-cfm"`
	HotVTwinTurbos           bool              `yaml:"hot-v-twin-turbos"`
	TurboCompressorMM        float64           `yaml:"turbo-compressor-mm"`
	TurboTurbineMM           float64           `yaml:"turbo-turbine-mm"`
	StructuralIntercoolers   bool              `yaml:"structural-air-water-intercoolers"`
	CrankGenerator           bool              `yaml:"crank-generator"`
	ElectricDrySump          bool              `yaml:"electric-dry-sump"`
	ExhaustInjectionDisplays bool              `yaml:"exhaust-injection-displays"`
	ExplodedCylinderBank     bool              `yaml:"exploded-cylinder-bank"`
	RotatingThrow            *VEngineThrowSpec `yaml:"rotating-throw"`
}

// VEngineThrowSpec supplies the display's axial layout. BankStaggerMM is
// the distance between the two cylinder centre planes on one throw.
type VEngineThrowSpec struct {
	CheekSpacingMM      float64   `yaml:"cheek-spacing-mm"`
	RodSeatWidthMM      float64   `yaml:"rod-seat-width-mm"`
	BankStaggerMM       float64   `yaml:"bank-stagger-mm"`
	CrankPhasesDeg      []float64 `yaml:"crank-phases-deg"`
	LeftCrankpinLeadDeg float64   `yaml:"left-crankpin-lead-deg"`
	FiringOrder         []int     `yaml:"firing-order"`
}

//go:embed wide-v12.yaml
var wideV12Raw []byte

// EmbeddedWideV12Profile returns a fresh copy of the packaged display profile.
func EmbeddedWideV12Profile() []byte { return bytes.Clone(wideV12Raw) }

//go:embed v-engine-display.schema.json
var vEngineSchemaRaw []byte

var vEngineSchema, vEngineSchemaError = yamlfile.NewSchema("v-engine-display.schema.json", vEngineSchemaRaw)
var wideV12Spec, wideV12Error = ReadVEngineDisplay("wide-v12.yaml", wideV12Raw)

// ReadVEngineDisplay checks a Puzzlemouth YAML or JSON recipe.
func ReadVEngineDisplay(file string, raw []byte) (VEngineDisplaySpec, error) {
	if vEngineSchemaError != nil {
		return VEngineDisplaySpec{}, vEngineSchemaError
	}
	node, err := vEngineSchema.Read(file, raw)
	if err != nil {
		return VEngineDisplaySpec{}, err
	}
	var spec VEngineDisplaySpec
	if err := node.Decode(&spec); err != nil {
		return VEngineDisplaySpec{}, err
	}
	if err := spec.check(); err != nil {
		return VEngineDisplaySpec{}, fmt.Errorf("%s: %w", file, err)
	}
	return spec, nil
}

// check validates the authored V-engine dimensions and display options.
func (spec VEngineDisplaySpec) check() error {
	bounded := func(x, low, high float64) bool { return x >= low && x <= high }
	if spec.Cylinders < 4 || spec.Cylinders > 16 || spec.Cylinders%2 != 0 {
		return fmt.Errorf("engine display needs an even cylinder count from 4 through 16")
	}
	if !bounded(spec.BankAngleDeg, 60, 150) || !bounded(spec.BoreMM, 20, 300) ||
		!bounded(spec.StrokeMM, 10, 450) {
		return fmt.Errorf("engine display angle, bore or stroke outside its geometry range")
	}
	if spec.ValvesPerCylinder < 2 || spec.ValvesPerCylinder > 6 ||
		spec.PlugsPerCylinder < 0 || spec.PlugsPerCylinder > 3 {
		return fmt.Errorf("engine display supports 2–6 valve and 0–3 plug figures per cylinder")
	}
	if (spec.StructuralIntercoolers || spec.ExhaustInjectionDisplays) && !spec.HotVTwinTurbos {
		return fmt.Errorf("engine display needs the paired turbos for these cooler or exhaust fittings")
	}
	if spec.TurboCompressorMM != 0 && !bounded(spec.TurboCompressorMM, 20, 300) ||
		spec.TurboTurbineMM != 0 && !bounded(spec.TurboTurbineMM, 20, 300) {
		return fmt.Errorf("engine display wheel diameters must be 20–300 mm")
	}
	if spec.SuperchargerVoluteIn != 0 && !bounded(spec.SuperchargerVoluteIn, 2, 20) ||
		spec.SuperchargerOutletIn != 0 && !bounded(spec.SuperchargerOutletIn, 1, 12) ||
		spec.SuperchargerFlowCFM != 0 && !bounded(spec.SuperchargerFlowCFM, 1, 20000) {
		return fmt.Errorf("engine display supercharger dimensions or reference flow outside their ranges")
	}
	if spec.ElectricDrySump && !spec.CrankGenerator {
		return fmt.Errorf("engine display needs the generator for the electric dry-sump module")
	}
	if p := spec.RotatingThrow; p != nil && !(p.RodSeatWidthMM > .05*spec.BoreMM &&
		p.BankStaggerMM > p.RodSeatWidthMM &&
		p.CheekSpacingMM > p.BankStaggerMM+p.RodSeatWidthMM &&
		p.CheekSpacingMM < 1.25*spec.BoreMM) {
		return fmt.Errorf("rotating throw needs two distinct rod seats inside the cheek spacing")
	}
	if p := spec.RotatingThrow; p != nil {
		if !bounded(p.LeftCrankpinLeadDeg, -180, 180) {
			return fmt.Errorf("rotating throw crankpin lead must be within ±180 degrees")
		}
		if len(p.FiringOrder) != 0 {
			return spec.checkFiringOrder()
		}
	}
	return nil
}

// DisplacementLitres is swept cylinder volume in litres (one litre is one
// million cubic millimetres).
func (spec VEngineDisplaySpec) DisplacementLitres() float64 {
	return math.Pi * spec.BoreMM * spec.BoreMM * spec.StrokeMM * float64(spec.Cylinders) / 4e6
}

// VEngineDisplay returns a placeable engine from a checked display recipe.
func VEngineDisplay(spec VEngineDisplaySpec) (Kind, error) {
	if err := spec.check(); err != nil {
		return Kind{}, err
	}
	layout := engineLayout(spec)
	b := layout.bore
	half := layout.length() / 2
	outlet := layout.superchargerOutletRadius()
	return kind{name: VEngineDisplayKind, how: engineGadget{
		halfWidth: max(4.65*b+layout.stroke, 2.5*layout.turboCaseRadius(), math.Abs(layout.superchargerOutlet().X)+1.13*outlet),
		height:    max(5.8*b+layout.stroke, layout.turboAt(1).Y+layout.turboCaseRadius(), layout.superchargerOutlet().Y+1.13*outlet+.17*b),
		front:     min(-half-3.1*b, layout.superchargerAt().Z-layout.superchargerRadius(), layout.superchargerOutlet().Z-outlet-.31*b),
		rear:      max(half+2.25*b, layout.turboPorts(1).hotOut.Z+.21*b),
		build:     layout.build,
	}}, nil
}

// engineLayout converts the checked display specification into model-space dimensions.
func engineLayout(spec VEngineDisplaySpec) vEngineLayout {
	return vEngineLayout{spec: spec, bore: spec.BoreMM / 1000, stroke: spec.StrokeMM / 1000}
}

type vEngineLayout struct {
	spec         VEngineDisplaySpec
	bore, stroke float64
	assembled    bool
}

const assembledBankDatum = .535
const engineHeadDeck = .935

// pitch returns the spacing between adjacent cylinder stations.
func (e vEngineLayout) pitch() float64 { return 1.28 * e.bore }

// length returns the nominal length of the cylinder bank.
func (e vEngineLayout) length() float64 { return float64(e.spec.Cylinders/2) * e.pitch() }

// station places a cylinder station relative to the middle of the bank.
func (e vEngineLayout) station(i int) float64 {
	return (float64(i) - float64(e.spec.Cylinders/2-1)/2) * e.pitch()
}

// bank returns the installed or exploded placement of the requested bank.
func (e vEngineLayout) bank(side float64) maths.Subspace {
	if e.assembled {
		bank := vBankPose(side, e.spec.BankAngleDeg, maths.V(0, e.crankAxisY(), side*e.spec.RotatingThrow.BankStaggerMM/2000))
		bank.Origin = bank.Out(maths.V(0, assembledBankDatum*e.bore, 0))
		return bank
	}
	return vBankPose(side, e.spec.BankAngleDeg, maths.V(side*.54*e.bore, 1.56*e.bore, 0))
}

// vBankPose sets a bank frame rotated about the engine axis.
func vBankPose(side, angle float64, origin maths.Vec) maths.Subspace {
	return maths.NewSubspace(origin, maths.Rotation(maths.ZAxis, -side*(angle/2)*maths.Degree), 1)
}
