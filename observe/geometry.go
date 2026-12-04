package observe

import "math"

// Vec3 is a position or direction expressed in the containing frame's units.
type Vec3 struct {
	X, Y, Z float64
}

// Valid requires every component to be finite.
func (v Vec3) Valid() bool { return finite(v.X) && finite(v.Y) && finite(v.Z) }

// Bounds3 is a closed axis-aligned box in the containing frame.
type Bounds3 struct {
	Min, Max Vec3
}

// Valid requires ordered finite endpoints and permits a flat or point box.
func (b Bounds3) Valid() bool {
	return b.Min.Valid() && b.Max.Valid() &&
		b.Min.X <= b.Max.X && b.Min.Y <= b.Max.Y && b.Min.Z <= b.Max.Z
}

// Intersects reports possible overlap, including contact at a face, edge or
// point. Callers are responsible for expressing both bounds in the same frame.
func (b Bounds3) Intersects(other Bounds3) bool {
	if !b.Valid() || !other.Valid() {
		return true
	}
	return b.Min.X <= other.Max.X && b.Max.X >= other.Min.X &&
		b.Min.Y <= other.Max.Y && b.Max.Y >= other.Min.Y &&
		b.Min.Z <= other.Max.Z && b.Max.Z >= other.Min.Z
}

// Plane defines the half-space Normal dot position >= Dist. The normal need
// not be unit length. A zero plane imposes no constraint.
type Plane struct {
	Normal Vec3
	Dist   float64
}

// Frustum describes an observation volume in FrameID. Its half-spaces are
// optional. Bounds, if supplied, must conservatively enclose the volume. The
// zero Bounds value is reserved for omission here, including for unbounded
// frusta.
type Frustum struct {
	FrameID string
	Planes  [6]Plane
	Bounds  Bounds3
}

// MayIntersect reports possible intersection with a box in the same frame.
// A false result proves exclusion. Frustum plane tests may retain disjoint
// boxes, and unusable constraints do not participate in exclusion.
func (f Frustum) MayIntersect(b Bounds3) bool {
	if f.FrameID == "" || !b.Valid() {
		return true
	}
	if f.Bounds != (Bounds3{}) && !f.Bounds.Intersects(b) {
		return false
	}
	for _, plane := range f.Planes {
		if plane.excludes(b) {
			return false
		}
	}
	return true
}

// excludes proves that even the box’s furthest point lies outside the plane.
func (p Plane) excludes(b Bounds3) bool {
	if !p.Normal.Valid() || p.Normal == (Vec3{}) || !finite(p.Dist) {
		return false
	}
	x := upperProduct(p.Normal.X, b.Min.X, b.Max.X)
	y := upperProduct(p.Normal.Y, b.Min.Y, b.Max.Y)
	z := upperProduct(p.Normal.Z, b.Min.Z, b.Max.Z)
	// Round each operation toward +Inf so numerical error cannot cull a
	// tangent box. Skip overflow, including overflow in a negative term.
	xy := x + y
	upper := math.Nextafter(xy, math.Inf(1)) + z
	return finite(x) && finite(y) && finite(z) && finite(xy) && finite(upper) &&
		math.Nextafter(upper, math.Inf(1)) < p.Dist
}

// upperProduct rounds the largest possible signed product outward.
func upperProduct(normal, min, max float64) float64 {
	if normal == 0 {
		return 0
	}
	if normal < 0 {
		max = min
	}
	product := normal * max
	if !finite(product) {
		return product
	}
	return math.Nextafter(product, math.Inf(1))
}

// finite excludes both infinities and NaN from observation coordinates.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
