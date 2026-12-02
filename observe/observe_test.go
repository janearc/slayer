package observe_test

import (
	"math"
	"testing"

	"github.com/janearc/slayer/observe"
)

func TestTimeWindowWideAndPrecise(t *testing.T) {
	const years90k = 90_000 * 31_557_600
	past := observe.Instant{Seconds: -years90k, Nanoseconds: 999_999_998}
	future := observe.Instant{Seconds: years90k, Nanoseconds: 999_999_999}
	if !(observe.TimeWindow{Start: past, End: future}).Valid() {
		t.Fatal("a 180,000-year window should be valid")
	}
	next := past
	next.Nanoseconds++
	if !past.Before(next) || next.Before(past) {
		t.Fatal("instants a nanosecond apart should remain ordered")
	}
	if (observe.TimeWindow{Start: next, End: past}).Valid() {
		t.Fatal("reversed window should be invalid")
	}
	if (observe.TimeWindow{Start: future, End: observe.Instant{Seconds: years90k, Nanoseconds: 1_000_000_000}}).Valid() {
		t.Fatal("non-normalized nanoseconds should be invalid")
	}
}

func TestFrustumMayIntersect(t *testing.T) {
	frustum := observe.Frustum{FrameID: "world", Planes: [6]observe.Plane{
		{Normal: observe.Vec3{X: 1}, Dist: 6},
	}}
	tangent := observe.Bounds3{Min: observe.Vec3{X: 5}, Max: observe.Vec3{X: 6, Y: 1, Z: 1}}
	outside := observe.Bounds3{Min: observe.Vec3{X: 4}, Max: observe.Vec3{X: 5}}
	inverted := observe.Bounds3{Min: observe.Vec3{X: 6}, Max: observe.Vec3{X: 5}}
	if !frustum.MayIntersect(tangent) || frustum.MayIntersect(outside) || !frustum.MayIntersect(inverted) {
		t.Fatal("expected possible tangency, proven exclusion, and retention of invalid bounds")
	}
	unknown := observe.Frustum{FrameID: "world", Planes: [6]observe.Plane{
		{Normal: observe.Vec3{X: math.NaN()}, Dist: 6},
	}}
	if !unknown.MayIntersect(outside) || !(observe.Frustum{}).MayIntersect(outside) {
		t.Fatal("missing or invalid constraints must retain possible contributors")
	}
}

func TestFrustumRetainsTangencyUnderCancellation(t *testing.T) {
	frustum := observe.Frustum{FrameID: "world", Planes: [6]observe.Plane{
		{Normal: observe.Vec3{X: 1, Y: 1, Z: 1}, Dist: 1},
	}}
	point := observe.Vec3{X: 1e16, Y: 1, Z: -1e16}
	if !frustum.MayIntersect(observe.Bounds3{Min: point, Max: point}) {
		t.Fatal("rounded arithmetic culled a mathematically tangent box")
	}
}

func TestEffectiveOutcome(t *testing.T) {
	a := observe.Answer{Outcome: observe.OutcomeEmpty}
	if a.EffectiveOutcome() != observe.OutcomeEmpty {
		t.Fatal("successful empty answer should be usable")
	}
	for _, status := range []observe.StatusKind{
		observe.StatusBudgetExceeded, observe.StatusCancelled, observe.StatusError, 255,
	} {
		a.Status.Kind = status
		if a.EffectiveOutcome() != observe.OutcomeUnknown {
			t.Fatalf("status %v cannot authorize culling", status)
		}
	}
	a.Status.Kind = observe.StatusOK
	a.Outcome = 255
	if a.EffectiveOutcome() != observe.OutcomeUnknown || (observe.Answer{}).EffectiveOutcome() != observe.OutcomeUnknown {
		t.Fatal("zero or unrecognized answers should be unknown")
	}
}

func TestQueryLimits(t *testing.T) {
	foot := observe.Footprint{MaxPxX: 32, MaxPxY: 32, FilterRadiusPx: 1.5, MotionPx: 2}
	if !foot.Valid() {
		t.Fatal("valid tile footprint rejected")
	}
	foot.MotionPx = math.Inf(1)
	if foot.Valid() {
		t.Fatal("infinite motion accepted")
	}
	tol := observe.Tolerance{MaxAbsErr: 0.01, MaxRelErr: 0.1, MinTransmitted: 0.9}
	if !tol.Valid() {
		t.Fatal("valid tolerance rejected")
	}
	tol.MinTransmitted = 1.01
	if tol.Valid() {
		t.Fatal("minimum transmission over 100% accepted")
	}
}
