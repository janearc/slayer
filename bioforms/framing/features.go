package framing

import (
	"fmt"
	"math"
	"slices"

	"github.com/janearc/slayer/maths"
)

// Feature groups model-authored surface samples in the pose's root space.
type Feature struct {
	Name   string
	Points []maths.Vec
}

// FeatureSettings opts into geometric feature checks. Width and Height
// are the rendered raster dimensions. MinSpan is a caller-chosen lower
// bound in pixels on the larger axis of each feature's projected
// extent. MaxAngle is the largest angle in radians away from the posed
// root's +z. These checks measure projection and facing.
//
// MinVisibleFraction additionally requires that fraction of each
// feature's samples to pass Pose.SurfaceSight and applies MinSpan to
// those samples. Zero disables the surface check.
type FeatureSettings struct {
	Width, Height      int
	MinSpan, MaxAngle  float64
	MinVisibleFraction float64
}

// FeatureSpan is the image-axis extent of one projected feature in pixels.
type FeatureSpan struct {
	Name          string
	Width, Height float64
}

// FeatureSpans reports the projection measured for a feature-checked shot.
func (shot Shot) FeatureSpans() []FeatureSpan { return slices.Clone(shot.features) }

// FeatureVisibility records the samples witnessed by scene surface rays
// and the projected extent of just those samples.
type FeatureVisibility struct {
	Span             FeatureSpan
	Visible, Samples int
}

// FeatureVisibility reports per-feature results when visibility was required.
func (shot Shot) FeatureVisibility() []FeatureVisibility { return slices.Clone(shot.visibility) }

// check validates optional framing requirements and accepts the zero defaults.
func (settings FeatureSettings) check() error {
	if settings == (FeatureSettings{}) {
		return nil
	}
	if !finite(settings.MinVisibleFraction) || settings.MinVisibleFraction < 0 || settings.MinVisibleFraction > 1 {
		return fmt.Errorf("framing: minimum visible fraction must be in [0, 1]")
	}
	if settings.Width <= 0 || settings.Height <= 0 ||
		!finite(settings.MinSpan) || settings.MinSpan <= 0 ||
		!(settings.MaxAngle > 0 && settings.MaxAngle <= math.Pi/2) {
		return fmt.Errorf("framing: feature checks need positive raster dimensions and span, and an angle in (0, pi/2]")
	}
	return nil
}

// addFeatures adds named feature bounds after mapping them through the current pose.
func (bounds *posedBounds) addFeatures(pose Pose) error {
	if len(pose.Features) == 0 || pose.Root.Scale < 0 {
		return fmt.Errorf("feature checks need posed features and a non-reflected root")
	}
	bounds.surfaceSight = pose.SurfaceSight
	bounds.featureFront = pose.Root.Orientation.Out(maths.ZAxis)
	for _, feature := range pose.Features {
		if feature.Name == "" || len(feature.Points) < 2 {
			return fmt.Errorf("feature %q needs a name and at least two samples", feature.Name)
		}
		placed := Feature{Name: feature.Name, Points: make([]maths.Vec, 0, len(feature.Points))}
		for _, point := range feature.Points {
			world := pose.Root.Out(point)
			if !finite(world.Len()) {
				return fmt.Errorf("feature %q exceeds the scene's numeric range", feature.Name)
			}
			placed.Points = append(placed.Points, world)
			bounds.corners = append(bounds.corners, world)
		}
		bounds.features = append(bounds.features, placed)
	}
	return nil
}

// checkFeatures evaluates visibility and screen coverage for the requested features.
func (tracking *tracker) checkFeatures(shot *Shot, bounds posedBounds) error {
	settings := tracking.settings.Features
	if settings == (FeatureSettings{}) {
		return nil
	}
	if shot.eye.Orientation.Z.Dot(bounds.featureFront) < math.Cos(settings.MaxAngle) {
		return fmt.Errorf("%s view exceeds the feature facing angle", shot.view)
	}
	for _, feature := range bounds.features {
		span, err := tracking.featureSpan(shot.eye, feature)
		if err != nil {
			return err
		}
		if max(span.Width, span.Height) < settings.MinSpan {
			return fmt.Errorf("%s feature %q spans %.2f pixels, need %.2f", shot.view, feature.Name,
				max(span.Width, span.Height), settings.MinSpan)
		}
		shot.features = append(shot.features, span)
		if settings.MinVisibleFraction > 0 {
			result, err := tracking.visibleFeature(shot.eye, feature, bounds.surfaceSight)
			if err != nil {
				return err
			}
			shot.visibility = append(shot.visibility, result)
		}
	}
	return nil
}

// visibleFeature checks whether a feature has an unobstructed sample from this eye.
func (tracking *tracker) visibleFeature(eye maths.Subspace, feature Feature,
	sight func(eye, sample maths.Vec) bool) (FeatureVisibility, error) {
	visible := Feature{Name: feature.Name, Points: make([]maths.Vec, 0, len(feature.Points))}
	for _, point := range feature.Points {
		if sight(eye.Origin, point) {
			visible.Points = append(visible.Points, point)
		}
	}
	count, total := len(visible.Points), len(feature.Points)
	settings := tracking.settings.Features
	if float64(count)/float64(total) < settings.MinVisibleFraction {
		return FeatureVisibility{}, fmt.Errorf("feature %q has %d/%d surface samples visible, need %g%%",
			feature.Name, count, total, settings.MinVisibleFraction*100)
	}
	span, err := tracking.featureSpan(eye, visible)
	if err != nil {
		return FeatureVisibility{}, err
	}
	if max(span.Width, span.Height) < settings.MinSpan {
		return FeatureVisibility{}, fmt.Errorf("visible feature %q spans %.2f pixels, need %.2f",
			feature.Name, max(span.Width, span.Height), settings.MinSpan)
	}
	return FeatureVisibility{Span: span, Visible: count, Samples: total}, nil
}

// featureSpan projects the feature’s support points into a screen-space rectangle.
func (tracking *tracker) featureSpan(eye maths.Subspace, feature Feature) (FeatureSpan, error) {
	left, bottom := math.Inf(1), math.Inf(1)
	right, top := math.Inf(-1), math.Inf(-1)
	for _, point := range feature.Points {
		local := eye.In(point)
		depth := -local.Z
		x, y := local.X/(depth*tracking.across), local.Y/(depth*tracking.down)
		if !(depth > 0 && math.Abs(x) <= 1 && math.Abs(y) <= 1) {
			return FeatureSpan{}, fmt.Errorf("feature %q falls outside the frame", feature.Name)
		}
		left, right = min(left, x), max(right, x)
		bottom, top = min(bottom, y), max(top, y)
	}
	settings := tracking.settings.Features
	return FeatureSpan{Name: feature.Name, Width: (right - left) * float64(settings.Width) / 2,
		Height: (top - bottom) * float64(settings.Height) / 2}, nil
}
