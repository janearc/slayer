package manufacture

import (
	"reflect"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

// digestTube is a shape that is no mesh, with the measures it is given.
func digestTube(radius, thick, height float64) shape.Shape {
	return shape.Tube{Radius: radius, Thick: thick, Height: height}
}

// digestOf is the digest of one thing with a material and a shape.
func digestOf(look *thing.Material, held shape.Shape) string {
	return Digest([]thing.Thing{{Shape: held, Material: look}}, Boxed{})
}

// digestMaterial is a material with the surface of a polished green stone.
func digestMaterial() *thing.Material {
	return &thing.Material{Name: "stone", Colour: maths.Light{R: .2, G: .5,
		B: .3}, Gloss: .4, Index: 1.5}
}

// digestTriangle is a triangle as a mesh of the scene, with the normals
// and smoothness given.
func digestTriangle(t *testing.T, normals []maths.Vec,
	smooth bool) shape.Shape {
	t.Helper()
	corners := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0),
		maths.V(0, 1, 0)}
	made, err := shape.NewMesh(corners, [][3]int{{0, 1, 2}}, normals, smooth)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// facing is one normal for each corner of the triangle, all the same way.
func facing(way maths.Vec) []maths.Vec { return []maths.Vec{way, way, way} }

// TestDigestSeesAMaterialFieldThatDiffers checks that two objects that
// differ in one field of their material, and in nothing else, differ.
func TestDigestSeesAMaterialFieldThatDiffers(t *testing.T) {
	subsurface, err := thing.NewSubsurface(thing.SubsurfaceProfile{
		Radius: [3]float64{.01, .02, .03}, Share: .3})
	if err != nil {
		t.Fatal(err)
	}
	held := digestTube(1, .1, 2)
	base := digestOf(digestMaterial(), held)
	for name, change := range map[string]func(*thing.Material){
		"gloss":      func(look *thing.Material) { look.Gloss = .41 },
		"index":      func(look *thing.Material) { look.Index = 1.6 },
		"limb":       func(look *thing.Material) { look.Limb = .2 },
		"through":    func(look *thing.Material) { look.Through = .5 },
		"subsurface": func(look *thing.Material) { look.Subsurface = subsurface },
		"direct sun": func(look *thing.Material) {
			look.DirectSun = &maths.Vec{Z: 1}
		},
	} {
		look := digestMaterial()
		change(look)
		if digestOf(look, held) == base {
			t.Errorf("a different %s gave the same digest", name)
		}
	}
}

// TestDigestOfTheSameObjectIsTheSame is the anti-test of the one above: two
// objects made alike, in separate allocations, have one digest.
func TestDigestOfTheSameObjectIsTheSame(t *testing.T) {
	first := digestOf(digestMaterial(), digestTube(1, .1, 2))
	second := digestOf(digestMaterial(), digestTube(1, .1, 2))
	if first != second {
		t.Fatalf("one object has two digests: %s and %s", first, second)
	}
}

// TestDigestSeesWhatAMeshHolds checks that the normals and the smoothness
// of a mesh are part of its digest.
func TestDigestSeesWhatAMeshHolds(t *testing.T) {
	up, down := maths.V(0, 0, 1), maths.V(0, 0, -1)
	flat := digestOf(digestMaterial(), digestTriangle(t, nil, false))
	smooth := digestOf(digestMaterial(),
		digestTriangle(t, facing(up), true))
	other := digestOf(digestMaterial(),
		digestTriangle(t, facing(down), true))
	unused := digestOf(digestMaterial(),
		digestTriangle(t, facing(up), false))
	if flat == smooth || smooth == other || flat == unused ||
		smooth == unused {
		t.Fatalf("meshes that differ share a digest: %s %s %s %s", flat,
			smooth, other, unused)
	}
}

// TestDigestSeesAShapeByEveryField checks that a shape that is no mesh is
// read by its fields and not by its bounds alone.
func TestDigestSeesAShapeByEveryField(t *testing.T) {
	look := digestMaterial()
	thick := digestOf(look, digestTube(1, .2, 2))
	thin := digestOf(look, digestTube(1.1, 0, 2))
	taller := digestOf(look, digestTube(1, .2, 3))
	if thick == thin || thick == taller {
		t.Fatalf("tubes that differ share a digest: %s %s %s", thick, thin,
			taller)
	}
}

// TestDigestOfNilBoxedDoesNotPanic checks that a digest and a line take a
// nil count, and say what they say with a count that is not nil.
func TestDigestOfNilBoxedDoesNotPanic(t *testing.T) {
	made := []thing.Thing{{Shape: digestTube(1, .1, 2),
		Material: digestMaterial()}}
	if Digest(made, nil) != Digest(made, Boxed{}) {
		t.Fatal("a nil count changed the digest")
	}
	row, err := KindNamed("log")
	if err != nil {
		t.Fatal(err)
	}
	if Line(row, 1, nil) != Line(row, 1, Boxed{}) {
		t.Fatal("a nil count changed the line")
	}
}

// digestHolder holds a function and a loop, which a digest cannot read
// inside and must not follow for ever.
type digestHolder struct {
	Act  func()
	Next *digestHolder
}

// TestDigestCountsWhatItCannotRead checks that a function is counted in
// boxed and written as there, and that a pointer back to itself ends.
func TestDigestCountsWhatItCannotRead(t *testing.T) {
	held := &digestHolder{Act: func() {}}
	held.Next = held
	boxed := Boxed{}
	sum := digestWriter{Writer: discard{}, boxed: boxed,
		under: map[uintptr]bool{}}
	sum.value(reflect.ValueOf(held))
	if boxed["func()"] != 1 {
		t.Fatalf("boxed %v, want the one function counted", boxed)
	}
}

// discard is a writer that keeps nothing.
type discard struct{}

// Write takes the bytes and drops them.
func (discard) Write(bytes []byte) (int, error) { return len(bytes), nil }

// TestDigestIsTheSameWhetherATreeIsBuilt checks that the tree a mesh builds
// when it is first hit, which is made and not authored, is not in its
// digest.
func TestDigestIsTheSameWhetherATreeIsBuilt(t *testing.T) {
	corners := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0),
		maths.V(0, 1, 0)}
	faces := [][3]int{{0, 1, 2}}
	cold, err := mesh.New(corners, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	warm, err := mesh.New(corners, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	ray := maths.Ray{At: maths.V(.2, .2, 1), Dir: maths.V(0, 0, -1)}
	if _, hit := warm.Hit(ray, 0, 10); !hit {
		t.Fatal("the ray missed the triangle")
	}
	look := digestMaterial()
	if digestOf(look, cold) != digestOf(look, warm) {
		t.Fatal("a mesh with a tree built has another digest")
	}
}

// TestReadFieldsNameFieldsThatAreThere checks that every field a read set
// names is in its type, so that a renamed field is not silently skipped.
func TestReadFieldsNameFieldsThatAreThere(t *testing.T) {
	for kind, set := range readFields {
		for _, name := range append(set.data, set.present...) {
			if _, found := kind.FieldByName(name); !found {
				t.Errorf("%s has no field %q", kind, name)
			}
		}
	}
}

// TestAFieldNotInTheReadSetIsNotNamedAsThere is the anti-test of the check
// above: a name that is not a field is not found.
func TestAFieldNotInTheReadSetIsNotNamedAsThere(t *testing.T) {
	kind := reflect.TypeFor[shape.Mesh]()
	if _, found := kind.FieldByName("tree"); found {
		t.Fatal("a field that is not there was found")
	}
}

// TestDigestReplaysSharedMeshBytes checks that shared and independent meshes
// have the same encoding while their individual placements still count.
func TestDigestReplaysSharedMeshBytes(t *testing.T) {
	triangle := digestTriangle(t, nil, false)
	members := []shape.MeshMember{
		{Mesh: triangle},
		{Mesh: triangle, Space: maths.Subspace{Origin: maths.V(2, 0, 0)}},
		{Mesh: triangle, Space: maths.Subspace{Origin: maths.V(4, 0, 0)}},
	}
	digest := func() string {
		t.Helper()
		group, err := shape.NewMeshGroup(members)
		if err != nil {
			t.Fatal(err)
		}
		return digestOf(nil, group)
	}
	shared := digest()
	for i := range members {
		members[i].Mesh = digestTriangle(t, nil, false)
	}
	if got := digest(); got != shared {
		t.Fatalf("sharing changed the digest: %s, want %s", got, shared)
	}
	members[2].Space.Origin.X++
	if got := digest(); got == shared {
		t.Fatal("moving the third member left the digest unchanged")
	}
}
