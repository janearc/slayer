package primates

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/bioforms/framing"
	"github.com/janearc/slayer/maths"
)

type headVertices struct {
	first, crown int
}

// FeaturePose supplies a fitted head region and facial feature samples for
// this native pose at its scene placement. The feature samples use the actual
// posed skin vertices from the two eyelid margins, the authored nasal relief
// and the lip contour. The region bounds the exterior head rings and crown. Attachments
// such as hair and glasses may extend beyond it or obscure the features.
func (pose *HumanPose) FeaturePose(root maths.Subspace) (framing.Pose, error) {
	if pose == nil || pose.human == nil {
		return framing.Pose{}, fmt.Errorf("adult human: need a posed skin to frame features")
	}
	head, ok := pose.Frame("head")
	if !ok {
		return framing.Pose{}, fmt.Errorf("adult human: no posed head frame")
	}
	placement := maths.NewSubspace(head.Apply(maths.Vec{}), maths.Orientation{
		X: head.Direction(maths.XAxis),
		Y: head.Direction(maths.YAxis),
		Z: head.Direction(maths.ZAxis),
	}, 1)
	vertices := pose.human.headVertices
	bounds := maths.Box{Min: placement.In(pose.points[vertices.first]), Max: placement.In(pose.points[vertices.first])}
	// The crown follows the exterior rings. Later vertices include interior
	// lid and nasal lining, which should not drive the exterior framing.
	for _, world := range pose.points[vertices.first+1 : vertices.crown+1] {
		point := placement.In(world)
		bounds.Min = maths.V(min(bounds.Min.X, point.X), min(bounds.Min.Y, point.Y), min(bounds.Min.Z, point.Z))
		bounds.Max = maths.V(max(bounds.Max.X, point.X), max(bounds.Max.Y, point.Y), max(bounds.Max.Z, point.Z))
	}
	features := []framing.Feature{{Name: "eye at +x"}, {Name: "eye at -x"}, {Name: "nose"}, {Name: "mouth"}}
	for i, margin := range pose.human.lashMargins {
		seen := make(map[int]bool)
		for _, face := range pose.human.faces[margin.first:margin.end] {
			for _, vertex := range face {
				if !seen[vertex] {
					seen[vertex] = true
					features[i].Points = append(features[i].Points, placement.In(pose.points[vertex]))
				}
			}
		}
	}
	for i := vertices.first; i < vertices.crown; i++ {
		chart := pose.human.chart[i]
		if chart.Z <= 0 {
			continue
		}
		x := math.Abs(chart.X)
		if noseRelief(x, chart.Y) > 0 {
			features[2].Points = append(features[2].Points, placement.In(pose.points[i]))
		}
		lips := lipsAt(x)
		offset := chart.Y - lips.line
		if lips.span > 0 && offset >= -lips.lower && offset <= lips.upper {
			features[3].Points = append(features[3].Points, placement.In(pose.points[i]))
		}
	}
	return framing.Pose{
		Root:     placement.Within(root),
		Parts:    []framing.Part{{Bounds: bounds}},
		Features: features,
	}, nil
}
