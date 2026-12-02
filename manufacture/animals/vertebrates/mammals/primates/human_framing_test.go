package primates

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/slayer/bioforms/framing"
	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"github.com/janearc/slayer/trace"
)

func TestHumanFeatureFraming(t *testing.T) {
	body, err := NewHuman(AdultHuman())
	if err != nil {
		t.Fatal(err)
	}
	headVertices := body.headVertices
	if point := body.chart[headVertices.crown]; point != maths.V(0, humanHeight, humanHead[len(humanHead)-1].front) {
		t.Fatalf("compacted crown chart point = %v", point)
	}
	if first := body.chart[headVertices.first].Y; !(first > headBase && first < 1.46) {
		t.Fatalf("first compacted head ring chart height = %v", first)
	}
	pose, err := body.Pose(skeleton.Pose{}.With("head", skeleton.NewTurn(maths.YAxis, .35)))
	if err != nil {
		t.Fatal(err)
	}
	root := maths.NewSubspace(maths.V(3, 2, -1), maths.Rotation(maths.YAxis, .31), 2)
	sample, err := pose.FeaturePose(root)
	if err != nil {
		t.Fatal(err)
	}
	request := framing.Request{
		Source: func(time.Duration) (framing.Pose, error) { return sample, nil },
		View:   framing.Front,
		Settings: framing.Settings{Aspect: 1.5, Features: framing.FeatureSettings{
			Width: 600, Height: 400, MinSpan: 12, MaxAngle: math.Pi / 6,
		}},
	}
	track, err := framing.New(request)
	if err != nil {
		t.Fatal(err)
	}
	shot, err := track.At(0)
	if err != nil {
		t.Fatal(err)
	}
	head, _ := pose.Frame("head")
	front := root.Orientation.Out(head.Direction(maths.ZAxis))
	if shot.Eye().Orientation.Z.Dot(front) < .999999 {
		t.Fatal("front camera did not follow the posed head")
	}
	spans := shot.FeatureSpans()
	if len(spans) != 4 {
		t.Fatalf("measured features = %v", spans)
	}
	for _, feature := range spans {
		if feature.Width <= 0 || feature.Height <= 0 {
			t.Errorf("degenerate projected feature: %v", feature)
		}
	}
	shots, err := track.Suggestions(0)
	if err != nil || len(shots) != 1 || shots[0].View() != framing.Front {
		t.Fatalf("suggested views = %v, %v", shots, err)
	}

	request.Settings.Features.Width = 6
	request.Settings.Features.Height = 4
	track, err = framing.New(request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := track.At(0); err == nil {
		t.Fatal("the same framing cannot satisfy the span at six pixels wide")
	}
}

func TestHumanFeatureVisibility(t *testing.T) {
	body, err := NewHuman(AdultHuman())
	if err != nil {
		t.Fatal(err)
	}
	pose, err := body.Pose(skeleton.Pose{}.With("head", skeleton.NewTurn(maths.YAxis, .35)))
	if err != nil {
		t.Fatal(err)
	}
	root := maths.NewSubspace(maths.V(3, 2, -1), maths.Rotation(maths.YAxis, .31), 2)
	sample, err := pose.FeaturePose(root)
	if err != nil {
		t.Fatal(err)
	}
	skin, err := pose.Surface(nil)
	if err != nil {
		t.Fatal(err)
	}
	skin.Motion = thing.Still(root)
	world := &thing.World{Things: []*thing.Thing{&skin}}
	request := framing.Request{
		Source: func(time.Duration) (framing.Pose, error) { return sample, nil },
		View:   framing.Front,
		Settings: framing.Settings{Aspect: 1.5, Features: framing.FeatureSettings{
			Width: 600, Height: 400, MinSpan: 12, MaxAngle: math.Pi / 6, MinVisibleFraction: .1,
		}},
	}
	track, err := framing.New(request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := track.At(0); err == nil {
		t.Fatal("visibility passed without a scene surface test")
	}
	sample.SurfaceSight, err = trace.SurfaceSight(world, &skin, 0)
	if err != nil {
		t.Fatal(err)
	}
	shot, err := track.At(0)
	if err != nil {
		t.Fatal(err)
	}
	results := shot.FeatureVisibility()
	if len(results) != 4 {
		t.Fatalf("measured features = %v", results)
	}
	for _, result := range results {
		if result.Visible < 2 || result.Visible > result.Samples {
			t.Fatalf("invalid feature sample counts: %v", result)
		}
	}
	behind := shot.Target().Scale(2).Sub(shot.Eye().Origin)
	for _, point := range sample.Features[2].Points {
		if sample.SurfaceSight(behind, sample.Root.Out(point)) {
			t.Fatal("a rear ray must meet the posed head before reaching a nose sample")
		}
	}

	midpoint := shot.Eye().Origin.Add(shot.Target()).Scale(.5)
	prop := &thing.Thing{Shape: shape.Sphere{Radius: .4},
		Motion: thing.Still(maths.NewSubspace(midpoint, maths.Identity, 1))}
	world.Things = append(world.Things, prop)
	sample.SurfaceSight, err = trace.SurfaceSight(world, &skin, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := track.At(0); err == nil {
		t.Fatal("visibility passed with a scene prop occluding the face")
	}
}
