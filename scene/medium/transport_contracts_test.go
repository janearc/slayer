package medium

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

// TestCloudFeatherAndWindPreserveTheUnfeatheredInterior checks the local
// box fade separately from the seeded field's wind advection.
func TestCloudFeatherAndWindPreserveTheUnfeatheredInterior(t *testing.T) {
	box := maths.NewBox(maths.V(0, 0, 0), maths.V(8, 8, 8))
	weather := NewWeather(2, 0, 1, 7, maths.XAxis)
	weather.Asymmetry = 0.4
	cloud, err := NewCloud(weather, box, 0, 8)
	if err != nil {
		t.Fatal(err)
	}
	initial := *cloud
	face := maths.V(0, 2, 2)
	shoulder := maths.V(0.5, 2, 2)
	inside := maths.V(2, 2, 2)
	if got := initial.Density(face); got <= 0 {
		t.Fatalf("unfeathered sample at face has density %g", got)
	}
	if err := cloud.Feather(1); err != nil {
		t.Fatal(err)
	}
	for _, width := range []float64{-1, 5, math.Inf(1)} {
		if err := cloud.Feather(width); err == nil {
			t.Fatalf("accepted invalid feather width %v", width)
		}
	}
	if got := cloud.Density(face); got != 0 {
		t.Errorf("feathered face has density %g", got)
	}
	if want := initial.Density(shoulder) / 2; want <= 0 || cloud.Density(shoulder) != want {
		t.Errorf("halfway through the feather: density %g, want %g", cloud.Density(shoulder), want)
	}
	if want := initial.Density(inside); want <= 0 || cloud.Density(inside) != want {
		t.Errorf("interior density with feather = %g, want %g", cloud.Density(inside), want)
	}
	if got := cloud.Asymmetry(); got != weather.Asymmetry {
		t.Errorf("cloud asymmetry = %g, want %g", got, weather.Asymmetry)
	}
	later := cloud.Tick(time.Second).(*Cloud)
	if later.Bounds() != box || later.Density(inside.Add(weather.Wind)) != cloud.Density(inside) ||
		later.seconds != 1 || cloud.seconds != 0 {
		t.Fatal("wind must advect the density through the fixed box without mutating the original")
	}
}

// TestPolarCloudWeatherKeepsStormsOnTheTerminator exercises the weather
// frame when the rotation axis and substellar direction coincide.
func TestPolarCloudWeatherKeepsStormsOnTheTerminator(t *testing.T) {
	clouds := Clouds{Locked: true, Toward: maths.YAxis, HasTurn: true, Turn: 0.75}
	weather := clouds.Weather()
	if weather.Turn != clouds.Turn {
		t.Fatalf("authored storm turn = %g, want %g", weather.Turn, clouds.Turn)
	}
	for index, storm := range weather.Storms {
		if math.Abs(storm.Centre.Len()-1) > 1e-12 {
			t.Fatalf("storm %d centre %v is not on the unit sphere", index, storm.Centre)
		}
		away := math.Acos(storm.Centre.Dot(weather.Toward))
		if math.Abs(away-weather.LockedStorm) > lockedStormSpread {
			t.Errorf("storm %d angle from the substellar point = %g", index, away)
		}
	}
	patches := clouds.Patches()
	if patches.Frequency != choice("cloud-frequency") ||
		patches.Octaves != choiceCount("cloud-octaves") ||
		patches.Detail != choice("cloud-detail") ||
		patches.Reach != choice("cloud-reach") {
		t.Errorf("published patch settings disagree with authored choices: %+v", patches)
	}
}

// TestBentPlumeUsesTheFarVerticalSpreadAndAuthoredScattering checks
// centreline extinction for the Martin class D fit beyond one kilometre.
func TestBentPlumeUsesTheFarVerticalSpreadAndAuthoredScattering(t *testing.T) {
	if _, err := NewStack(1, math.NaN(), 2, 3, 4, 0); err == nil {
		t.Fatal("accepted unknown buoyancy")
	}
	stack, err := NewStack(1, 0, 2, 3, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	stack, err = stack.Scattering(0.4, 1)
	if err != nil {
		t.Fatal(err)
	}
	plume, err := NewBent(stack, 1200, 1800)
	if err != nil {
		t.Fatal(err)
	}
	const distance = 1500
	const km = distance / 1000.0
	horizontal := math.Hypot(1/math.Sqrt2, 68*math.Pow(km, 0.894))
	vertical := math.Hypot(1/math.Sqrt2, 44.5*math.Pow(km, 0.516)-13)
	want := 4 * 3 / (2 * math.Pi * 2 * horizontal * vertical)
	if got := plume.Density(maths.V(distance, 0, 0)); math.Abs(got-want) > want*1e-12 {
		t.Errorf("far centreline density = %g, want %g", got, want)
	}
	tint := plume.Tint()
	if !(tint.R < tint.G && tint.G == 1 && tint.B > tint.G) || plume.Asymmetry() != 0.4 {
		t.Errorf("plume tint %v and scattering asymmetry %g", tint, plume.Asymmetry())
	}
}

// TestVerticalPropellerKeepsAClipAndAnAdvectedFilament checks the
// alternate radial frame for a shaft parallel to up.
func TestVerticalPropellerKeepsAClipAndAnAdvectedFilament(t *testing.T) {
	config := propellerCavitationConfigNamed(t, "standard")
	config.Axis = maths.YAxis
	field, err := NewPropellerCavitation(config)
	if err != nil {
		t.Fatal(err)
	}
	origin := config.Origin.Sub(maths.YAxis.Scale(5))
	ray := maths.NewRay(origin, maths.YAxis)
	enter, leave, ok := field.Span(ray, 0, 2*config.LengthM)
	active := config.PressureDeficitPa / config.RecoveryPaPerM
	if !ok || enter != 5 || leave != 5+active {
		t.Errorf("vertical shaft clip = %g to %g (%t), want 5 to %g", enter, leave, ok, 5+active)
	}
	later := field.Tick(time.Second / 2).(PropellerCavitation)
	point := later.filamentCentre(active/2, 0)
	offset := point.Sub(config.Origin.Add(maths.YAxis.Scale(active / 2)))
	if field.Seconds() != 0 || later.Seconds() != 0.5 || later.Density(point) <= 0 {
		t.Errorf("clock %g / %g, density on the advected filament %g",
			field.Seconds(), later.Seconds(), later.Density(point))
	}
	if offset.Y != 0 || math.Abs(offset.Len()-config.TipRadius) > 1e-12 {
		t.Errorf("vertical filament has radial offset %v, want radius %g", offset, config.TipRadius)
	}
	config.PressureDeficitPa = math.SmallestNonzeroFloat64
	if _, err := NewPropellerCavitation(config); err == nil || !strings.Contains(err.Error(), "invalid cavity length") {
		t.Fatalf("pressure recovery collapsed to zero length, got %v", err)
	}
}

// TestClearCloudKeepsAnalyticSpanOrUsesTheFieldBox checks the different
// integration intervals for an analytic sphere and a bounded density.
func TestClearCloudKeepsAnalyticSpanOrUsesTheFieldBox(t *testing.T) {
	puff := Puff{Radius: 1, Thick: 1}
	cloud, err := NewClearCloud(puff)
	if err != nil {
		t.Fatal(err)
	}
	if got := cloud.DensityField(); got != puff {
		t.Fatalf("wrapped density field = %v, want %v", got, puff)
	}
	ray := maths.NewRay(maths.V(-3, 0.75, 0.75), maths.XAxis)
	if _, _, ok := cloud.Span(ray, 0, 6); ok {
		t.Error("clear cloud used the bounding box for a ray missing the sphere")
	}

	column := Fizz{Radius: 0.5, Height: 2, Thick: 1, Rise: 2}
	cloud, err = NewClearCloud(column)
	if err != nil {
		t.Fatal(err)
	}
	ray = maths.NewRay(maths.V(-3, 1, 0), maths.XAxis)
	if enter, leave, ok := cloud.Span(ray, 0, 6); !ok || enter != 2 || leave != 4 {
		t.Errorf("bounded density span = %g to %g (%t), want 2 to 4", enter, leave, ok)
	}
	later := column.Tick(time.Second).(Fizz)
	if later.AdvectionDistance() != 2 || column.AdvectionDistance() != 0 ||
		column.ExpansionFactor() != 2 {
		t.Errorf("column rise %g, original rise %g and expansion %g",
			later.AdvectionDistance(), column.AdvectionDistance(), column.ExpansionFactor())
	}
}

// TestSedimentRejectsOverflowedAndCollapsedEnvelopes checks the bounds
// before those coordinates can reach a volume integrator.
func TestSedimentRejectsOverflowedAndCollapsedEnvelopes(t *testing.T) {
	config := sedimentConfig(t, "fade")
	overflow := config
	overflow.Mouth.X = math.MaxFloat64
	overflow.DirectionX, overflow.DirectionZ = 1, 0
	overflow.Length = math.MaxFloat64
	collapsed := config
	collapsed.Mouth.Y = math.MaxFloat64
	for _, test := range []struct {
		name   string
		config SedimentPlumeConfig
		reason string
	}{
		{"overflow", overflow, "bounds exceed finite coordinates"},
		{"collapsed", collapsed, "bounds must have positive extent"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if plume, err := NewSedimentPlume(test.config); plume != nil || err == nil ||
				!strings.Contains(err.Error(), test.reason) {
				t.Fatalf("plume %v, error %v, want %q", plume, err, test.reason)
			}
		})
	}
}

// TestAerosolAdvectsWhileRetainingItsGasAndExponent exercises the surface
// layer's time dependence and the aerosol's separate optical properties.
func TestAerosolAdvectsWhileRetainingItsGasAndExponent(t *testing.T) {
	if _, err := NewAerosol(nil, 1); err == nil {
		t.Fatal("accepted an aerosol with no layer")
	}
	weather := NewWeather(2, 4, 0.5, 7, maths.XAxis)
	box := maths.NewBox(maths.V(0, 0, 0), maths.V(16, 4, 16))
	layer, err := NewLayer(weather, box, func(float64, float64) float64 { return 0 })
	if err != nil {
		t.Fatal(err)
	}
	gas := maths.RGB(0.1, 0.2, 0.3)
	if _, err := NewAbsorbingAerosol(layer, math.NaN(), gas); err == nil {
		t.Fatal("accepted an undefined Angstrom exponent")
	}
	aerosol, err := NewAbsorbingAerosol(layer, 1, gas)
	if err != nil {
		t.Fatal(err)
	}
	later := aerosol.Tick(time.Second).(*Aerosol)
	if later.Bounds() != aerosol.Bounds() || later.Tint() != aerosol.Tint() ||
		aerosol.seconds != 0 {
		t.Fatal("aerosol tick changed the optics, bounds, or original frame")
	}
	moving := false
	for step := range 12 {
		point := maths.V(1+float64(step), 1, 2)
		if got, want := later.Density(point.Add(weather.Wind)), aerosol.Density(point); got != want {
			t.Fatalf("advected density at %v = %g, want %g", point, got, want)
		}
		moving = moving || later.Density(point) != aerosol.Density(point)
	}
	if !moving {
		t.Fatal("prescribed wind did not move the aerosol pattern")
	}
}

// TestMediumChoicesReportInvalidData checks actionable startup failures
// for bad numeric data and for absent named rows.
func TestMediumChoicesReportInvalidData(t *testing.T) {
	for _, test := range []struct {
		name string
		read func()
		want string
	}{
		{"malformed", func() { readChoiceFile([]byte("[")) }, "choices.yaml refused"},
		{"missing", func() { choice("absent-contract-witness") }, "no usable row \"absent-contract-witness\""},
	} {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				got := recover()
				if !strings.Contains(fmt.Sprint(got), test.want) {
					t.Errorf("bad choice read panicked with %v, want %q", got, test.want)
				}
			}()
			test.read()
		})
	}
}

// TestShellsClipToTheRequestedRayInterval checks both spherical media
// without relying on the architecture-specific digest.
func TestShellsClipToTheRequestedRayInterval(t *testing.T) {
	ray := maths.NewRay(maths.V(-10, 0, 0), maths.XAxis)
	for _, test := range []struct {
		name  string
		shell Spanner
	}{
		{"aurora", Aurora{Radius: 4, High: 2}},
		{"clouds", Clouds{Radius: 4, High: 2}},
	} {
		t.Run(test.name, func(t *testing.T) {
			enter, leave, ok := test.shell.Span(ray, 5, 15)
			if !ok || enter != 5 || leave != 15 {
				t.Errorf("shell span = %g to %g (%t), want 5 to 15", enter, leave, ok)
			}
		})
	}
}

// TestRoundVolumesRejectBoxCornerRays distinguishes an envelope's
// circular cross-section from its broader axis-aligned box.
func TestRoundVolumesRejectBoxCornerRays(t *testing.T) {
	for _, test := range []struct {
		name  string
		field Medium
		y     float64
	}{
		{"disc", Disc{Outer: 4, Thick: 2}, 0},
		{"jet", Jet{Length: 4, Base: 1, Thick: 1}, 1},
		{"tail", Tail{Length: 4, Base: 1, Thick: 1}, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			box := test.field.Bounds()
			radius := box.Max.X
			// x+z is 1.75 radii. The line cuts the box corner
			// but stays more than one radius from the axis.
			ray := maths.NewRay(maths.V(0.5*radius, test.y, 1.25*radius), maths.V(1, 0, -1).Unit())
			if _, _, ok := box.Hit(ray, 0, 10); !ok {
				t.Fatal("corner fixture missed the enclosing box")
			}
			enter, leave, ok := test.field.(Spanner).Span(ray, 0, 10)
			if ok || enter != 0 || leave != 0 {
				t.Errorf("cylinder miss returned %g to %g (%t)", enter, leave, ok)
			}
		})
	}
}

// TestSpansRefuseTheEmptyJetBaseAndTheSpaceBelowATail checks empty
// volume along rays aimed through a stream's lateral envelope.
func TestSpansRefuseTheEmptyJetBaseAndTheSpaceBelowATail(t *testing.T) {
	jet := Jet{Length: 5, Base: 2, From: 2, Thick: 1}
	if _, _, ok := jet.Span(maths.NewRay(maths.V(-5, 1, 0), maths.XAxis), 0, 10); ok {
		t.Error("a ray through the jet's empty base found gas")
	}
	if _, _, ok := jet.Span(maths.NewRay(maths.V(-5, 3, 0), maths.XAxis), 0, 10); !ok {
		t.Error("a ray downstream of the base missed the jet")
	}
	tail := Tail{Length: 5, Base: 2, Thick: 1}
	if _, _, ok := tail.Span(maths.NewRay(maths.V(-5, -1, 0), maths.XAxis), 0, 10); ok {
		t.Error("a ray below the tail found gas")
	}
}
