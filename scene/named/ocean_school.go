package named

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"time"

	"github.com/janearc/slayer/film"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/observe"
	"github.com/janearc/slayer/render/colour"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"github.com/janearc/slayer/section"
	"github.com/janearc/slayer/vaults"
	"github.com/janearc/slayer/vaults/school"
)

const (
	oceanSchoolCount        = 12
	oceanSchoolFishDensity  = .01
	oceanSchoolProxyDensity = oceanSchoolFishDensity / 32
	oceanSchoolSpanLimit    = 4
)

var (
	oceanSchoolLayers      = []school.Layer{{MaxZ: 0, Extinction: .002}, {MaxZ: 1, Extinction: .004}}
	oceanSchoolSlabLengths = []school.Range{{Max: 4}, {Max: 4}}
	schoolBox              = observe.Bounds3{
		Min: observe.Vec3{X: -1, Y: -1, Z: -1},
		Max: observe.Vec3{X: 1, Y: 1, Z: 1},
	}
	oceanSchoolLampPosition = maths.V(18, 0, 120)
)

// oceanSchoolScene declares the built-in ocean scene and its camera choices.
func oceanSchoolScene() Scene {
	return Scene{
		name: "ocean-school", about: "Layered absorbing water and a procedural school under an off-camera light", unit: "m",
		renderers: []Renderer{CPU},
		parameters: []Parameter{
			oneOf("view", "far", []string{"far", "near"}, "Camera distance to the school"),
			toggle("full", false, "Open every fish for a full procedural reference"),
		},
		defaults: Defaults{width: 65, height: 33, rays: 4, wide: 60 * maths.Degree, at: 17 * time.Second,
			tone: colour.Tone{Exposure: 1, Knee: .72, Top: 4}},
		build: buildOceanSchool,
	}
}

// buildOceanSchool places the chosen camera and configures the ocean-school fixture.
func buildOceanSchool(held values, _ io.Writer) (*Built, error) {
	z := 100.0
	if held.choice("view") == "near" {
		z = 4
	}
	eye := maths.Subspace{Origin: maths.V(0, 0, z)}
	root := vaults.Scope{World: "ocean-school"}
	scope := vaults.Scope{World: root.World, Parent: vaults.Identify(root, "school")}
	recipe, err := school.New(scope, "v1", schoolBox, oceanSchoolCount, oceanSchoolFishDensity, oceanSchoolLayers)
	if err != nil {
		return nil, err
	}
	scene := oceanSchool{recipe: recipe, scope: string(scope.Parent), full: held.toggle("full")}
	return &Built{world: oceanSchoolWorld(0, true), eye: eye, frame: scene.stage}, nil
}

// The built-in scene has no user-written state. The school package can use
// the same procedural model with a persistent store supplied by an author.
type oceanSchoolDefaults struct{}

// Load reports an empty overlay for the built-in procedural school.
func (oceanSchoolDefaults) Load(ctx context.Context, _ vaults.Scope) (vaults.Snapshot, error) {
	return vaults.Snapshot{}, ctx.Err()
}

// Commit refuses changes to the built-in read-only school store.
func (oceanSchoolDefaults) Commit(context.Context, vaults.Scope, string, map[string]vaults.Record) (string, error) {
	return "", errors.New("the built-in ocean school has no persistent edits")
}

type oceanSchool struct {
	recipe *school.School
	scope  string
	full   bool
}

// stage opens the school for the sample time and stages its visible contribution.
func (scene oceanSchool) stage(ctx context.Context, at time.Duration, screen section.FrameObservation) (_ *thing.World, err error) {
	opened, err := scene.recipe.Open(ctx, oceanSchoolDefaults{})
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, opened.Vault().Evict()) }()
	// Both water and fish are pure absorption with no refraction. No path
	// bends before reaching the illumination witness or passing through the
	// school. The stage time is relative to Unix epoch in this static scene.
	screen.Straight = true
	instantTime := time.Unix(0, int64(at))
	instant := observe.Instant{Seconds: instantTime.Unix(), Nanoseconds: uint32(instantTime.Nanosecond())}
	base := observe.Query{
		ID: "ocean-school", ScopeID: scene.scope,
		Frustum: observe.Frustum{FrameID: scene.scope},
		Time:    observe.TimeWindow{Start: instant, End: instant, PropModel: "frozen-world"},
		Tol:     observe.Tolerance{MaxAbsErr: .12, MaxRelErr: .15},
		Budget:  observe.Budget{MaxNodeOpens: oceanSchoolCount, MaxMemBytes: 32},
	}
	refine := scene.full || oceanSchoolProjectedSpan(screen) >= oceanSchoolSpanLimit
	light, primaryChecked := false, false
	lamp := observe.Vec3{X: oceanSchoolLampPosition.X, Y: oceanSchoolLampPosition.Y, Z: oceanSchoolLampPosition.Z}
	err = screen.EachQuery(ctx, base, func(_ image.Rectangle, query observe.Query) error {
		if query.Purpose == observe.PurposeIllumination {
			light = query.Frustum.MayIntersect(observe.Bounds3{Min: lamp, Max: lamp})
			return nil
		}
		if query.Purpose == observe.PurposePrimary {
			if primaryChecked || !query.Frustum.MayIntersect(scene.recipe.Bounds()) {
				return nil
			}
			// The same length envelope covers every camera tile. One
			// primary proof suffices for all their retained contributions.
			primaryChecked = true
		}
		// Each line segment stays in a 2 x 2 x 1 layer for no more than
		// its 3 m diagonal. Four metres safely bounds all direct legs.
		answer := scene.recipe.Observe(ctx, opened, query, oceanSchoolSlabLengths)
		refine = refine || answer.EffectiveOutcome() != observe.OutcomeResolved
		return nil
	})
	if err != nil {
		return nil, err
	}
	proxyDensity := oceanSchoolProxyDensity
	if refine {
		proxyDensity = 0
	}
	world := oceanSchoolWorld(proxyDensity, light)
	if refine {
		for i := range oceanSchoolCount {
			child, found, err := opened.Vault().Lookup(ctx, school.FishKey(i))
			if err != nil {
				return nil, err
			}
			if !found {
				return nil, fmt.Errorf("ocean school is missing procedural fish %d", i)
			}
			var fish school.Fish
			if err := json.Unmarshal(child.State.Value, &fish); err != nil {
				return nil, err
			}
			addSchoolAbsorption(world, fish.Bounds, fish.Extinction)
		}
	}
	return world, nil
}

// This projected extent covers an axis-aligned school viewed along -Z
// through a square-pixel pinhole. Unsupported cameras use full detail.
// The max-span threshold retains narrow features that are long on screen.
// Expand the upper bound slightly so borderline cases refine.
func oceanSchoolProjectedSpan(screen section.FrameObservation) float64 {
	pinhole, plain := screen.Sensor.(film.Pinhole)
	eye := screen.Eye
	if !plain || (pinhole.Pixel != 0 && pinhole.Pixel != 1) ||
		(eye.Orientation != (maths.Orientation{}) && eye.Orientation != maths.Identity) ||
		eye.Origin.X != 0 || eye.Origin.Y != 0 || !(eye.Origin.Z > schoolBox.Max.Z) || math.IsInf(eye.Origin.Z, 0) {
		return math.Inf(1)
	}
	wide := pinhole.Wide
	if wide == 0 {
		wide = 60 * maths.Degree
	}
	if !(wide > 0 && wide < math.Pi) {
		return math.Inf(1)
	}
	extent := float64(screen.Width) / ((eye.Origin.Z - schoolBox.Max.Z) * math.Tan(wide/2))
	return extent * (1 + 0x1p-30)
}

// schoolAbsorber models a constant-density box. The CPU tracer integrates its
// density through camera and shadow legs. Its boundary has no index change.
type schoolAbsorber struct {
	box        maths.Box
	extinction float64
}

// Density returns extinction inside the absorber’s half-open bounds.
func (volume schoolAbsorber) Density(point maths.Vec) float64 {
	lo, hi := volume.box.Min, volume.box.Max
	if point.X >= lo.X && point.X < hi.X &&
		point.Y >= lo.Y && point.Y < hi.Y &&
		point.Z >= lo.Z && point.Z < hi.Z {
		return volume.extinction
	}
	return 0
}

// Bounds returns the absorber’s fixed local box.
func (volume schoolAbsorber) Bounds() maths.Box { return volume.box }

// addSchoolAbsorption adds a bounded volume for the unresolved school’s extinction.
func addSchoolAbsorption(world *thing.World, bounds observe.Bounds3, extinction float64) {
	world.AddVolume(thing.Volume{
		Medium: schoolAbsorber{extinction: extinction, box: maths.NewBox(
			maths.V(bounds.Min.X, bounds.Min.Y, bounds.Min.Z),
			maths.V(bounds.Max.X, bounds.Max.Y, bounds.Max.Z))},
		Material: &thing.Material{Name: "pure absorption"},
	})
}

// oceanSchoolWorld builds the ocean fixture and the light used to observe transmission.
func oceanSchoolWorld(proxyDensity float64, lamp bool) *thing.World {
	world := thing.NewWorld()
	// A green emitter witnesses camera-leg transmission. The same flat
	// panel reflects red only, so the red channel also sees the lamp leg.
	world.Add(thing.Thing{Shape: shape.Plane{},
		Material: &thing.Material{Colour: maths.RGB(0.7, 0, 0), Glow: maths.RGB(0, 0.3, 0)},
		Motion: thing.Still(maths.Subspace{
			Origin: maths.V(0, 0, -3), Orientation: maths.Rotation(maths.XAxis, math.Pi/2),
		}),
	})
	if lamp {
		origin := oceanSchoolLampPosition
		world.Lamp(film.Spot{At: origin, Aim: maths.V(0, 0, -3).Sub(origin),
			Strength: maths.RGB(15_000, 0, 0), Cone: 80 * maths.Degree})
	}
	bounds := schoolBox
	for _, layer := range oceanSchoolLayers {
		bounds.Max.Z = layer.MaxZ
		addSchoolAbsorption(world, bounds, layer.Extinction+proxyDensity)
		bounds.Min.Z = layer.MaxZ
	}
	return world
}
