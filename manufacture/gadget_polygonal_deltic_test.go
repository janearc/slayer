package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestPolygonalDelticBuildsTheRequestedRing(t *testing.T) {
	for _, count := range []int{3, 5, 7, 12} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			raw, bounds, err := PolygonalDeltic(count)
			if err != nil {
				t.Fatal(err)
			}
			kind, err := ReadGadgetAssembly("design.yaml", raw, "assembled")
			if err != nil {
				t.Fatal(err)
			}
			provider, err := GadgetAssemblyProvider(kind)
			if err != nil {
				t.Fatal(err)
			}
			inventory, err := GadgetAssemblyInventoryOf(kind)
			if err != nil || inventory.MovingParts != 0 || !strings.Contains(inventory.GeometryNotes, "static display") {
				t.Fatalf("the exhibit must report an honest motion boundary: %+v, %v", inventory, err)
			}
			checked, err := provider.MountsAndBounds(0, time.Second)
			if err != nil || !checked.BoundKnown || checked.Bounds != bounds {
				t.Fatalf("the emitted mechanism bounds disagree: %+v, %v", checked, err)
			}
			pose, err := provider.PoseAt(0)
			if err != nil {
				t.Fatal(err)
			}
			leaves := make(map[string]maths.Subspace, len(pose.Parts))
			liners, pistons, journals := 0, 0, 0
			for _, leaf := range pose.Parts {
				leaves[leaf.MeshID] = leaf.Pose
				switch {
				case strings.HasSuffix(leaf.MeshID, "/liner/chamber-wall"):
					liners++
				case strings.HasSuffix(leaf.MeshID, "/piston/crown"):
					pistons++
				case strings.HasSuffix(leaf.MeshID, "/journal"):
					journals++
				}
			}
			if liners != count || pistons != 2*count || journals != count {
				t.Fatalf("native leaves: %d liners, %d crowns, %d journals; want one bank per side", liners, pistons, journals)
			}
			for index := range count {
				bank := fmt.Sprintf("bank-%02d/", index+1)
				a := leaves[fmt.Sprintf("vertex-%02d/journal", index+1)].Origin
				b := leaves[fmt.Sprintf("vertex-%02d/journal", (index+1)%count+1)].Origin
				chord := b.Sub(a)
				liner := leaves[bank+"liner/chamber-wall"]
				left := leaves[bank+"start/piston/crown"]
				right := leaves[bank+"end/piston/crown"]
				if math.Abs(a.Len()-b.Len()) > 1e-8 || math.Abs(chord.Len()-.76) > 1e-8 ||
					liner.Origin.Sub(a.Add(b).Scale(.5)).Len() > 1e-8 || chord.Unit().Dot(liner.Orientation.Z) < .999999 ||
					left.Orientation.Z.Dot(chord.Unit()) < .999999 || right.Orientation.Z.Dot(chord.Unit()) > -.999999 ||
					left.Origin.Sub(right.Origin).Len() < .01 {
					t.Fatalf("bank %d does not span its adjacent vertices with opposed pistons", index+1)
				}
				for _, end := range []string{"start", "end"} {
					wrist := leaves[bank+end+"/piston/wrist-pin"]
					eye := leaves[bank+end+"/rod/wrist-eye"]
					if wrist.Origin.Sub(eye.Origin).Len() > 1e-8 || math.Abs(wrist.Orientation.Z.Dot(eye.Orientation.Z)) < .999999 {
						t.Fatalf("bank %d %s wrist connection is open", index+1, end)
					}
				}
			}
		})
	}
}

func TestPolygonalDelticRejectsUnsupportedCounts(t *testing.T) {
	for _, count := range []int{-1, 0, 2, 13, 200} {
		if raw, _, err := PolygonalDeltic(count); err == nil || raw != nil {
			t.Errorf("accepted %d sides", count)
		}
	}
}
