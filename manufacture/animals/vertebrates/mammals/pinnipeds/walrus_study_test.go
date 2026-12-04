package pinnipeds

import (
	"errors"
	"math"
	"sync"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

// testWalrusMesh is a part's points and faces and whether it is closed,
// failing the test if the part is not a mesh.
func testWalrusMesh(t *testing.T, part thing.Thing) ([]maths.Vec, [][3]int, bool) {
	t.Helper()
	switch made := part.Shape.(type) {
	case *mesh.Mesh:
		return made.Points(), made.Faces(), made.Closed()
	case *shape.Mesh:
		return made.Vertices, made.Faces, made.Closed()
	}
	t.Fatalf("part %q is not a mesh", part.Material.Name)
	return nil, nil, false
}

// testWalrusStudy is the walrus at yaw and phase, failing the test on an
// error.
func testWalrusStudy(t *testing.T, yaw, phase float64) []thing.Thing {
	t.Helper()
	parts, err := WalrusStudy(yaw, phase)
	if err != nil {
		t.Fatalf("walrus at yaw %g phase %g: %v", yaw, phase, err)
	}
	return parts
}

// walrusRestFixture builds the default pose for read-only geometry checks.
var walrusRestFixture = sync.OnceValues(func() ([]thing.Thing, error) {
	return WalrusStudy(0, 0)
})

// testRestWalrusStudy returns the read-only default rest pose.
func testRestWalrusStudy(t *testing.T) []thing.Thing {
	t.Helper()
	parts, err := walrusRestFixture()
	if err != nil {
		t.Fatalf("walrus at rest: %v", err)
	}
	return parts
}

// testWalrusConnected is how many of the vertices faces name can be
// reached from the first along edges, and how many faces name.
func testWalrusConnected(points []maths.Vec, faces [][3]int) (int, int) {
	neighbours := make([][]int, len(points))
	for _, face := range faces {
		for i := 0; i < 3; i++ {
			u, v := face[i], face[(i+1)%3]
			neighbours[u] = append(neighbours[u], v)
			neighbours[v] = append(neighbours[v], u)
		}
	}
	seen := make([]bool, len(points))
	todo := []int{faces[0][0]}
	seen[faces[0][0]] = true
	reached := 0
	for len(todo) > 0 {
		u := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		reached++
		for _, v := range neighbours[u] {
			if !seen[v] {
				seen[v] = true
				todo = append(todo, v)
			}
		}
	}
	named := 0
	for _, each := range neighbours {
		if len(each) > 0 {
			named++
		}
	}
	return reached, named
}

func TestWalrusStudy(t *testing.T) {
	type pose struct{ yaw, phase float64 }
	rest := pose{}
	turned := pose{yaw: .8}
	stroke := pose{yaw: .28, phase: math.Pi / 2}
	loop := pose{phase: 2 * math.Pi}

	// Only build poses requested by the selected subtests. Keep distinct
	// non-rest poses local to this test.
	poses := make(map[pose][]thing.Thing)
	at := func(t *testing.T, p pose) []thing.Thing {
		t.Helper()
		if p == rest {
			return testRestWalrusStudy(t)
		}
		parts, ok := poses[p]
		if !ok {
			parts = testWalrusStudy(t, p.yaw, p.phase)
			poses[p] = parts
		}
		return parts
	}

	t.Run("Construction", func(t *testing.T) {
		for _, p := range []pose{rest, turned, stroke} {
			if got := len(at(t, p)); got != walrusPartIndex(1, walrusHeadPartCount) {
				t.Errorf("yaw %g phase %g: %d parts", p.yaw, p.phase, got)
			}
		}
	})
	t.Run("ConnectedAndMotion", func(t *testing.T) {
		checkWalrusMotion(t, at(t, rest), at(t, stroke), at(t, loop))
	})
	t.Run("EyesAndNostrilsAreOnTheHide", func(t *testing.T) {
		for _, p := range []pose{rest, turned} {
			checkWalrusLandmarks(t, p.yaw, at(t, p))
		}
	})
	t.Run("TuskIsItsLength", func(t *testing.T) {
		checkWalrusTuskLength(t, at(t, turned))
	})
}

// checkWalrusMotion checks closedness, connectedness and the stroke loop.
func checkWalrusMotion(t *testing.T, rest, swim, loop []thing.Thing) {
	t.Helper()
	a, faces, closed := testWalrusMesh(t, rest[walrusHidePart])
	c, _, swimClosed := testWalrusMesh(t, swim[walrusHidePart])
	d, _, _ := testWalrusMesh(t, loop[walrusHidePart])
	if !closed || !swimClosed {
		t.Fatal("open hide")
	}
	if reached, named := testWalrusConnected(a, faces); reached != named {
		t.Fatalf("connected %d of %d face-named vertices", reached, named)
	}
	moved, back := 0., 0.
	for i := range a {
		moved = math.Max(moved, c[i].Sub(a[i]).Len())
		back = math.Max(back, d[i].Sub(a[i]).Len())
	}
	if !(moved >= .05) || !(back <= 1e-8) {
		t.Fatalf("moved %f, a whole stroke comes back %g away", moved, back)
	}
}

// checkWalrusLandmarks checks that both eyes and nostrils reach the hide.
func checkWalrusLandmarks(t *testing.T, yaw float64, parts []thing.Thing) {
	t.Helper()
	hide, _, _ := testWalrusMesh(t, parts[walrusHidePart])
	for side := 0; side < 2; side++ {
		for _, part := range []int{walrusEyePart, walrusNostrilPart} {
			at := parts[walrusPartIndex(side, part)].Motion.At(0).Origin
			nearest := math.Inf(1)
			for _, v := range hide {
				nearest = math.Min(nearest, v.Sub(at).Len())
			}
			if !(nearest <= .05) {
				t.Fatalf("yaw %g side %d part %d is %.3f m off the hide",
					yaw, side, part, nearest)
			}
		}
	}
}

func TestWalrusLandmarkOffTheHideIsRefused(t *testing.T) {
	outside := func(maths.Vec) float64 { return 1 }
	if _, err := defaultWalrusRig().walrusEyeAt(outside, 1); !errors.Is(err, errWalrusLandmark) {
		t.Fatalf("an eye with no hide gave %v", err)
	}
	if _, err := defaultWalrusRig().walrusNostrilAt(outside, -1); !errors.Is(err, errWalrusLandmark) {
		t.Fatalf("a nostril with no hide gave %v", err)
	}
	if _, err := defaultWalrusRig().walrusHeadParts(outside, func(p maths.Vec) maths.Vec { return p },
		1); !errors.Is(err, errWalrusLandmark) {
		t.Fatalf("head parts with no hide gave %v", err)
	}
}

// checkWalrusTuskLength follows the centres of the posed tusk's rings.
func checkWalrusTuskLength(t *testing.T, parts []thing.Thing) {
	t.Helper()
	points, _, _ := testWalrusMesh(t, parts[walrusPartIndex(0, walrusTuskPart)])
	length := 0.
	var previous maths.Vec
	for ring := 0; ring <= walrusTuskSections; ring++ {
		centre := maths.Vec{}
		for j := 0; j < walrusTuskRadial; j++ {
			centre = centre.Add(points[ring*walrusTuskRadial+j])
		}
		centre = centre.Scale(1. / walrusTuskRadial)
		if ring > 0 {
			length += centre.Sub(previous).Len()
		}
		previous = centre
	}
	if !(math.Abs(length-walrusTuskLength) <= .02*walrusTuskLength) {
		t.Fatalf("posed tusk %.3f m along its rings, want %.3f",
			length, walrusTuskLength)
	}
}
