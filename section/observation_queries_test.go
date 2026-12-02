package section

import (
	"context"
	"errors"
	"image"
	"testing"

	"github.com/janearc/slayer/film"
	"github.com/janearc/slayer/maths"
	gauges "github.com/janearc/slayer/ninjafilm/film"
	"github.com/janearc/slayer/observe"
)

func observationFixture() observe.Query {
	return observe.Query{
		ID: "view", ScopeID: "bay/school", Revision: 15,
		Time:    observe.TimeWindow{PropModel: "fixture-frozen", Start: observe.Instant{Seconds: 2}, End: observe.Instant{Seconds: 2}},
		Frustum: observe.Frustum{FrameID: "bay"},
		Tol:     observe.Tolerance{MaxAbsErr: 0.01},
		Budget:  observe.Budget{MaxNodeOpens: 3, MaxMemBytes: 2048},
	}
}

func TestObservationTilesKeepDependenciesAndFullFilmCoordinates(t *testing.T) {
	frame := FrameObservation{Width: 65, Height: 33, Straight: true}
	base := observationFixture()
	offCamera := observationPoint(maths.V(30, 0, -1))
	want := []image.Rectangle{
		image.Rect(0, 0, 32, 32), image.Rect(32, 0, 64, 32),
		image.Rect(64, 0, 65, 32), image.Rect(0, 32, 32, 33),
		image.Rect(32, 32, 64, 33), image.Rect(64, 32, 65, 33),
		{}, {},
	}
	purposes := []observe.Purpose{observe.PurposePrimary, observe.PurposePrimary,
		observe.PurposePrimary, observe.PurposePrimary, observe.PurposePrimary, observe.PurposePrimary,
		observe.PurposeIllumination, observe.PurposeShadow}
	ids := make(map[string]bool)
	i := 0
	err := frame.EachQuery(context.Background(), base, func(box image.Rectangle, query observe.Query) error {
		if i >= len(want) || box != want[i] || query.Purpose != purposes[i] {
			t.Fatalf("query %d rectangle %v purpose %v", i, box, query.Purpose)
		}
		if ids[query.ID] || query.ScopeID != base.ScopeID || query.Time != base.Time ||
			query.Frustum.FrameID != base.Frustum.FrameID || query.Revision != base.Revision ||
			query.Tol != base.Tol || query.Budget != base.Budget {
			t.Fatalf("query identity or policy changed: %+v", query)
		}
		ids[query.ID] = true
		if keep := query.Frustum.MayIntersect(offCamera); keep != box.Empty() {
			t.Fatalf("%v retained off-camera bounds = %v", query.Purpose, keep)
		}
		if box.Empty() {
			box = image.Rect(0, 0, frame.Width, frame.Height)
		}
		if query.Footprint != (observe.Footprint{
			MinPxX: float64(box.Min.X), MaxPxX: float64(box.Max.X),
			MinPxY: float64(box.Min.Y), MaxPxY: float64(box.Max.Y), FilterRadiusPx: 1,
		}) {
			t.Fatalf("query %d footprint %v", i, query.Footprint)
		}
		i++
		return nil
	})
	if err != nil || i != len(want) {
		t.Fatalf("visited %d queries: %v", i, err)
	}
}

func TestObservationPinholeFrustaContainSampledRays(t *testing.T) {
	origin := maths.V(40, 17, 12)
	eye := maths.Subspace{Origin: origin, Orientation: maths.LookAt(origin, maths.V(1, 2, 3))}
	sensor := film.Pinhole{Wide: 110 * maths.Degree, Pixel: 1.4}
	frame := FrameObservation{Width: 77, Height: 53, Eye: eye, Sensor: sensor, Straight: true}
	err := frame.EachQuery(context.Background(), observationFixture(), func(box image.Rectangle, query observe.Query) error {
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				for _, offset := range []float64{-1, -0.5, 0, 0.5, 1} {
					dir := sensor.RayThrough(x, y, offset, -offset, frame.Width, frame.Height, maths.Band{}).Dir
					dir = eye.Orientation.Out(dir)
					for _, length := range []float64{0, 1e-8, 10, 10_000} {
						point := eye.Origin.Add(dir.Scale(length))
						if !query.Frustum.MayIntersect(observationPoint(point)) {
							t.Fatalf("tile %v excluded ray point %v at (%d,%d) offset %g", box, point, x, y, offset)
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestObservationDoesNotCullWithoutStraightInstantaneousCamera(t *testing.T) {
	base := observationFixture()
	straight := FrameObservation{Width: 1, Height: 1, Straight: true}
	dynamic := base
	dynamic.Time.End.Seconds++
	moving := base
	moving.Footprint.MotionPx = 1
	for _, check := range []struct {
		name  string
		frame FrameObservation
		base  observe.Query
	}{
		{"time interval", straight, dynamic},
		{"sensor motion", straight, moving},
		{"bent path", FrameObservation{Width: 1, Height: 1}, base},
		{"equidistant lens", FrameObservation{Width: 1, Height: 1, Straight: true, Sensor: gauges.Fisheye{}}, base},
	} {
		t.Run(check.name, func(t *testing.T) {
			err := check.frame.EachQuery(context.Background(), check.base, func(_ image.Rectangle, query observe.Query) error {
				if query.Frustum != (observe.Frustum{FrameID: base.Frustum.FrameID}) {
					t.Fatalf("unexpected frustum %+v", query.Frustum)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestObservationStopsBeforeFurtherScopeQueries(t *testing.T) {
	frame := FrameObservation{Width: 64, Height: 64}
	ctx, cancel := context.WithCancel(context.Background())
	first := true
	err := frame.EachQuery(ctx, observationFixture(), func(_ image.Rectangle, _ observe.Query) error {
		if !first {
			t.Fatal("visited another query after cancellation")
		}
		first = false
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || first {
		t.Fatalf("cancellation: first %t, error %v", first, err)
	}
}

func observationPoint(point maths.Vec) observe.Bounds3 {
	v := observe.Vec3{X: point.X, Y: point.Y, Z: point.Z}
	return observe.Bounds3{Min: v, Max: v}
}
