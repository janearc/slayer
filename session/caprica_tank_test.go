package session

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/set"
	"github.com/janearc/slayer/trace"
)

const populatedCapricaSet = "testdata/caprica-populated.yaml"

func TestCapricaTankEnclosesTheUnderwaterEyeAndSchools(t *testing.T) {
	data, err := os.ReadFile(populatedCapricaSet)
	if err != nil {
		t.Fatal(err)
	}
	local := stageCapricaTank(t, data, "caprica-underwater-epoch")
	far := stageCapricaTank(t, data, "transfer")
	if len(local.world.Things) != len(far.world.Things) ||
		len(local.world.Volumes) != len(far.world.Volumes) ||
		len(local.world.Lamps) != len(far.world.Lamps) ||
		len(local.given.authoredOrigins) != 16 {
		t.Fatal("the two cameras did not stage the same city, flock, schools and world")
	}
	if len(local.given.initialMedia) != 1 || local.given.initialMedia[0].Index != 1.333 ||
		len(far.given.initialMedia) != 0 {
		t.Fatal("only the enclosed camera should start in the tank medium")
	}
	if err := trace.ValidateClearState(local.world, local.given.initialMedia); err != nil {
		t.Fatal(err)
	}
	foundTank := false
	for _, part := range local.world.Things {
		if part.Material == nil || part.Material.Name != "caprica-tank-water" {
			continue
		}
		at := part.At(0)
		bounds := part.Shape.Bounds()
		inside := func(p maths.Vec) bool {
			return bounds.Min.X < p.X && p.X < bounds.Max.X &&
				bounds.Min.Y < p.Y && p.Y < bounds.Max.Y &&
				bounds.Min.Z < p.Z && p.Z < bounds.Max.Z
		}
		if _, exact := part.Shape.(shape.Hitter); !exact || !inside(at.In(local.given.eye.Origin)) {
			t.Fatal("the underwater eye must be inside the tank's exact boundary")
		}
		for _, name := range []string{"caprica-shoal-01", "caprica-shoal-02", "caprica-shoal-03"} {
			p, found := local.given.authoredOrigins[name]
			if !found || !inside(at.In(p)) {
				t.Fatalf("%s is not inside the water", name)
			}
		}
		foundTank = true
		break
	}
	if !foundTank {
		t.Fatal("attached water boundary is missing")
	}
	named := strings.Replace(string(data), "index: 1.333, gloss: 1, rank: 7}",
		"index: 1.333, gloss: 1, rank: 7, extinction-per-metre: [0.1, 0.07, 0.045]}", 1)
	withExtinction := stageCapricaTank(t, []byte(named), "caprica-underwater-epoch")
	if err := trace.ValidateClearState(withExtinction.world, withExtinction.given.initialMedia); err == nil ||
		!strings.Contains(err.Error(), "explicitly opted-in clear-cloud volumes") {
		t.Fatalf("named water extinction with retained wind should refuse: %v", err)
	}
}

func stageCapricaTank(t *testing.T, raw []byte, camera string) drawing {
	t.Helper()
	read, err := set.Read(populatedCapricaSet, raw)
	if err != nil {
		t.Fatal(err)
	}
	given := usualAsked()
	given.set, given.preparedSet, given.camera = populatedCapricaSet, &read, camera
	world, made, given, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	return drawing{world: world, made: made, given: given}
}

// The authored tank is a convex box. Fish triangles are strictly inside
// once all their vertices are inside in the tank's own coordinates.
func TestCapricaTankContainsEveryFishTriangle(t *testing.T) {
	data, err := os.ReadFile(populatedCapricaSet)
	if err != nil {
		t.Fatal(err)
	}
	made := stageCapricaTank(t, data, "caprica-underwater-epoch")
	var tankSpace maths.Subspace
	var tank *mesh.Mesh
	for _, part := range made.world.Things {
		if part.Material != nil && part.Material.Name == "caprica-tank-water" {
			tankSpace = part.At(0)
			tank, _ = part.Shape.(*mesh.Mesh)
			break
		}
	}
	bounds := tankBoxBounds(t, tank)

	schools := map[string]map[maths.Vec]bool{
		"caprica-shoal-01": {},
		"caprica-shoal-02": {},
		"caprica-shoal-03": {},
	}
	closest := math.Inf(1)
	vertices := 0
	for _, part := range made.world.Things {
		author, found := made.world.AuthorOf(part)
		positions, school := schools[author.Name]
		if !found || !school {
			continue
		}
		group, ok := part.Shape.(*shape.MeshGroup)
		if !ok {
			t.Fatalf("school %s has an unexpected staged shape %T", author.Name, part.Shape)
		}
		for _, member := range group.Members() {
			placement := member.Space.Within(part.At(0))
			// Body and fins share an instance position across mesh groups.
			positions[placement.Origin] = true
			for _, vertex := range tankFishVertices(t, member.Mesh) {
				inTank := tankSpace.In(placement.Out(vertex))
				lower := inTank.Sub(bounds.Min)
				upper := bounds.Max.Sub(inTank)
				clearance := min(lower.X, lower.Y, lower.Z, upper.X, upper.Y, upper.Z)
				if !(clearance > 0) {
					t.Fatalf("school %s touches or crosses the tank at %+v (vertex %d)", author.Name, inTank, vertices)
				}
				closest = min(closest, clearance)
				vertices++
			}
		}
	}
	for name, positions := range schools {
		if len(positions) != 200 {
			t.Errorf("%s has %d distinct fish placements, want 200", name, len(positions))
		}
	}
	if vertices == 0 {
		t.Fatal("no staged fish vertices were checked")
	}
	const metresPerWorldUnit = 1e6 // the authored world unit of this fixture
	t.Logf("checked %d fish vertices, with %.6f m minimum clearance", vertices, closest*metresPerWorldUnit)
}

// tankBoxBounds checks that the tank surface actually follows the six
// planes whose half spaces are used to check the fish triangles.
func tankBoxBounds(t *testing.T, tank *mesh.Mesh) maths.Box {
	t.Helper()
	if tank == nil || !tank.Closed() {
		t.Fatal("expected the authored closed box boundary")
	}
	points, faces := tank.Points(), tank.Faces()
	if len(points) != 8 || len(faces) != 12 {
		t.Fatal("expected eight box corners and twelve surface triangles")
	}
	bounds := tank.Bounds()
	for _, axis := range []maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
		for _, edge := range []maths.Vec{bounds.Min, bounds.Max} {
			coordinate, triangles := edge.Dot(axis), 0
			for _, face := range faces {
				if points[face[0]].Dot(axis) == coordinate &&
					points[face[1]].Dot(axis) == coordinate &&
					points[face[2]].Dot(axis) == coordinate {
					triangles++
				}
			}
			if triangles != 2 {
				t.Fatalf("tank side at %g on axis %+v has %d triangles, want two", coordinate, axis, triangles)
			}
		}
	}
	return bounds
}

func tankFishVertices(t *testing.T, member shape.Shape) []maths.Vec {
	t.Helper()
	switch m := member.(type) {
	case *mesh.Mesh:
		return m.Points()
	case *shape.Mesh:
		return m.Vertices
	default:
		t.Fatalf("unexpected staged fish mesh %T", member)
		return nil
	}
}
