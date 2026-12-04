package section

import (
	"context"
	"fmt"
	"image"
	"math"

	"github.com/janearc/slayer/film"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/observe"
)

const observationTileSide = 32

// FrameObservation describes the actual film and camera used for a staging
// observation. Screening applies only to straight camera rays. Set Straight
// only if the camera pose is fixed for this instant and every camera path
// before the observed payload stays straight in the stated coordinate frame.
type FrameObservation struct {
	Width, Height int
	Eye           maths.Subspace
	Sensor        film.Sensor
	Straight      bool
}

// EachQuery visits one primary query per 32 by 32 pixel tile, followed by
// frame-wide illumination and shadow queries. A zero rectangle means a
// frame-wide dependency query. Dependency frusta are unbounded until their
// own transport paths are established. Query answers are staging metadata.
// The visitor owns frame-level budget accounting and representation assembly.
func (frame FrameObservation) EachQuery(ctx context.Context, base observe.Query,
	visit func(image.Rectangle, observe.Query) error) error {
	if frame.Width <= 0 || frame.Height <= 0 || visit == nil {
		return fmt.Errorf("observation staging requires a positive film size and a visitor")
	}
	if base.ID == "" || base.ScopeID == "" || base.Frustum.FrameID == "" ||
		base.Time.PropModel == "" || !base.Time.Valid() || !base.Footprint.Valid() || !base.Tol.Valid() {
		return fmt.Errorf("observation staging requires a query ID, scope, coordinate frame, propagation model and valid time, footprint and tolerance")
	}
	send := func(box image.Rectangle, query observe.Query) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return visit(box, query)
	}
	query := base
	query.Purpose = observe.PurposePrimary
	for box := range rectangles(frame.Width, frame.Height, observationTileSide) {
		query.ID = fmt.Sprintf("%s/primary/%d/%d", base.ID, box.Min.X, box.Min.Y)
		// One pixel beyond the tile covers the tent filter as well as the
		// box filter. Use full-film coordinates throughout.
		query.Footprint = observe.Footprint{
			MinPxX: float64(box.Min.X), MinPxY: float64(box.Min.Y),
			MaxPxX: float64(box.Max.X), MaxPxY: float64(box.Max.Y),
			FilterRadiusPx: max(1, base.Footprint.FilterRadiusPx),
			MotionPx:       base.Footprint.MotionPx,
		}
		query.Frustum = frame.primaryFrustum(box, query)
		if err := send(box, query); err != nil {
			return err
		}
	}
	query.Frustum = observe.Frustum{FrameID: base.Frustum.FrameID}
	query.Footprint = observe.Footprint{
		MaxPxX: float64(frame.Width), MaxPxY: float64(frame.Height),
		FilterRadiusPx: max(1, base.Footprint.FilterRadiusPx),
		MotionPx:       base.Footprint.MotionPx,
	}
	query.ID, query.Purpose = base.ID+"/illumination", observe.PurposeIllumination
	if err := send(image.Rectangle{}, query); err != nil {
		return err
	}
	query.ID, query.Purpose = base.ID+"/shadow", observe.PurposeShadow
	return send(image.Rectangle{}, query)
}

// primaryFrustum derives a primary-ray frustum from the selected image rectangle.
func (frame FrameObservation) primaryFrustum(box image.Rectangle, base observe.Query) observe.Frustum {
	unknown := observe.Frustum{FrameID: base.Frustum.FrameID}
	if !frame.Straight || base.Time.Start != base.Time.End || unknown.FrameID == "" ||
		base.Footprint.MotionPx != 0 || base.Footprint.FilterRadiusPx > 1 {
		return unknown
	}
	var pinhole interface {
		RayThrough(int, int, float64, float64, int, int, maths.Band) maths.Ray
	}
	switch sensor := frame.Sensor.(type) {
	case nil:
		pinhole = film.Pinhole{}
	case film.Pinhole:
		pinhole = sensor
	case film.Lens:
		pinhole = sensor
	default:
		return unknown
	}

	// A perspective pinhole maps the rectangle to the convex hull of
	// its four corner directions in the image plane. Each side plane
	// passes through the eye. Corner order makes the inward normal the
	// cross product of successive rays for a proper camera orientation.
	x0, y0 := box.Min.X, box.Min.Y
	x1, y1 := box.Max.X-1, box.Max.Y-1
	corners := [4]struct {
		x, y         int
		across, down float64
	}{{x0, y0, -1.5, -1.5}, {x1, y0, 1.5, -1.5}, {x1, y1, 1.5, 1.5}, {x0, y1, -1.5, 1.5}}
	var rays [4]maths.Vec
	for i, corner := range corners {
		local := pinhole.RayThrough(corner.x, corner.y, corner.across, corner.down,
			frame.Width, frame.Height, maths.Band{})
		rays[i] = frame.Eye.Orientation.Out(local.Dir)
	}
	inside := rays[0].Add(rays[1]).Add(rays[2]).Add(rays[3])
	frustum := unknown
	for i, first := range rays {
		normal := first.Cross(rays[(i+1)%len(rays)]).Unit()
		// Orient towards the interior and allow for the cross product
		// rounding at the boundary. Angular expansion is also supplied
		// by padding the tile outside the film samples.
		switch dot := normal.Dot(inside); {
		case dot < 0:
			normal = normal.Neg()
		case !(dot > 0):
			return unknown
		}
		origin := frame.Eye.Origin
		magnitude := math.Abs(normal.X*origin.X) + math.Abs(normal.Y*origin.Y) + math.Abs(normal.Z*origin.Z)
		const roundoff = 0x1p-48
		distance := math.Nextafter(normal.Dot(origin)-roundoff*magnitude, math.Inf(-1))
		if math.IsNaN(distance) || math.IsInf(distance, 0) {
			return unknown
		}
		frustum.Planes[i] = observe.Plane{
			Normal: observe.Vec3{X: normal.X, Y: normal.Y, Z: normal.Z}, Dist: distance,
		}
	}
	return frustum
}
