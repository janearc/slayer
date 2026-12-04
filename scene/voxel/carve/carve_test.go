package carve_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/janearc/slayer/scene/voxel/carve"
	"github.com/janearc/slayer/scene/voxel/vox"
)

// carved is the file a spec makes, failing the test where it is refused.
func carved(t *testing.T, spec string) vox.File {
	t.Helper()
	_, file, err := carve.Bytes([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// painted is how many voxels of a file's one model wear each paint.
func painted(file vox.File) map[uint8]int {
	count := map[uint8]int{}
	for _, each := range file.Models[0].Voxels {
		count[each.Paint]++
	}
	return count
}

// has is whether a file's one model fills cube x, y, z, and with what.
func has(file vox.File, x, y, z uint8) uint8 {
	for _, each := range file.Models[0].Voxels {
		if each.X == x && each.Y == y && each.Z == z {
			return each.Paint
		}
	}
	return 0
}

// A box fills the cubes whose middles it holds and no others, in the
// model's own size, painted the colour its palette gives.
func TestABoxFillsTheCubesItHolds(t *testing.T) {
	file := carved(t, `dims: [4, 3, 2]
palette: {5: [10, 20, 30]}
ops:
  - fill: {box: {min: [1, 0, 0], max: [3, 2, 1]}, paint: 5}
`)
	if file.Models[0].Size != [3]int{4, 3, 2} {
		t.Errorf("size %v", file.Models[0].Size)
	}
	if got := painted(file); got[5] != 4 || len(got) != 1 {
		t.Errorf("paints %v, wanted four of paint 5", got)
	}
	if has(file, 1, 0, 0) != 5 || has(file, 2, 1, 0) != 5 ||
		has(file, 0, 0, 0) != 0 || has(file, 1, 0, 1) != 0 {
		t.Errorf("voxels %v", file.Models[0].Voxels)
	}
	if file.Palette[5] != [4]uint8{10, 20, 30, 255} ||
		file.Palette[4] != [4]uint8{} {
		t.Errorf("palette 4 %v, 5 %v", file.Palette[4], file.Palette[5])
	}
}

// A ball as an ellipsoid of one radius fills as many cubes on each side
// of its centre, a carve empties what it holds of what was filled, and a
// later fill paints over an earlier one.
func TestFillsAndCarvesGoInOrder(t *testing.T) {
	file := carved(t, `dims: [9, 9, 9]
palette: {1: [255, 255, 255], 2: [0, 0, 0]}
ops:
  - fill: {ellipsoid: {centre: [4.5, 4.5, 4.5], radii: [3, 3, 3]}, paint: 1}
  - carve: {box: {min: [5, 0, 0], max: [9, 9, 9]}}
  - fill:
      capsule: {from: [0, 4.5, 4.5], to: [2, 4.5, 4.5], radius: 0.5}
      paint: 2
`)
	if has(file, 4, 4, 4) != 1 || has(file, 5, 4, 4) != 0 ||
		has(file, 1, 4, 4) != 2 || has(file, 3, 4, 4) != 1 {
		t.Errorf("voxels %v", file.Models[0].Voxels)
	}
	for _, each := range file.Models[0].Voxels {
		if each.X >= 5 {
			t.Errorf("the carve left %+v", each)
		}
	}
}

// A tube runs through every point it is given: an L of two segments fills
// its corner and both arms' ends.
func TestATubeRunsThroughItsPoints(t *testing.T) {
	file := carved(t, `dims: [8, 8, 1]
palette: {3: [1, 2, 3]}
ops:
  - fill:
      tube:
        points: [[0.5, 0.5, 0.5], [6.5, 0.5, 0.5], [6.5, 6.5, 0.5]]
        radius: 0.4
      paint: 3
`)
	ends := [][3]uint8{{0, 0, 0}, {6, 0, 0}, {6, 6, 0}, {3, 0, 0}}
	for _, cube := range ends {
		if has(file, cube[0], cube[1], cube[2]) != 3 {
			t.Errorf("cube %v is empty", cube)
		}
	}
	if got := painted(file)[3]; got != 13 {
		t.Errorf("%d cubes filled, wanted 13", got)
	}
}

// Bands paint the filled cubes by height, the first band a cube is below,
// and leave the cubes above every band as the fills left them.
func TestBandsPaintByHeight(t *testing.T) {
	file := carved(t, `dims: [1, 1, 6]
palette: {1: [9, 9, 9], 2: [8, 8, 8], 3: [7, 7, 7]}
ops:
  - fill: {box: {min: [0, 0, 0], max: [1, 1, 5]}, paint: 1}
bands:
  - {below: 2, paint: 2}
  - {below: 4, paint: 3}
`)
	for z, want := range []uint8{2, 2, 3, 3, 1, 0} {
		if got := has(file, 0, 0, uint8(z)); got != want {
			t.Errorf("at height %d: paint %d, wanted %d", z, got, want)
		}
	}
}

// Noise moves a surface: a ball roughened is not the ball smooth, two
// seeds give two balls, and the same seed gives the same one; a carve may
// be roughened too.
func TestNoiseRoughensTheSurface(t *testing.T) {
	spec := func(seed string) string {
		return `dims: [24, 24, 24]
palette: {1: [100, 90, 80]}
ops:
  - fill:
      ellipsoid: {centre: [12, 12, 12], radii: [8, 8, 8]}
      noise: {seed: ` + seed + `, scale: 4, amount: 2, octaves: 3}
      paint: 1
  - carve:
      box: {min: [0, 0, 16], max: [24, 24, 24]}
      noise: {seed: 9, scale: 3, amount: 1, octaves: 1}
`
	}
	smooth := carved(t, `dims: [24, 24, 24]
palette: {1: [100, 90, 80]}
ops:
  - fill: {ellipsoid: {centre: [12, 12, 12], radii: [8, 8, 8]}, paint: 1}
`)
	one, again, two := carved(t, spec("1")), carved(t, spec("1")),
		carved(t, spec("2"))
	if len(one.Models[0].Voxels) == len(smooth.Models[0].Voxels) {
		t.Error("the noise moved no cube")
	}
	if !sameVoxels(one, again) || sameVoxels(one, two) {
		t.Error("one seed made two balls, or two seeds one")
	}
}

// sameVoxels is whether two files' one models hold the same voxels.
func sameVoxels(one, other vox.File) bool {
	if len(one.Models[0].Voxels) != len(other.Models[0].Voxels) {
		return false
	}
	for index, each := range one.Models[0].Voxels {
		if other.Models[0].Voxels[index] != each {
			return false
		}
	}
	return true
}

// The same spec carves the same bytes every time, and they read back as a
// .vox file of the model carved.
func TestTheSameSpecIsTheSameBytes(t *testing.T) {
	spec := []byte(`dims: [32, 32, 32]
palette: {1: [120, 110, 90], 2: [60, 140, 50]}
ops:
  - fill:
      ellipsoid: {centre: [16, 16, 12], radii: [12, 10, 9]}
      noise: {seed: 7, scale: 6, amount: 2.5, octaves: 4}
      paint: 1
  - carve:
      tube: {points: [[0, 16, 10], [16, 18, 12], [32, 14, 10]], radius: 2}
bands:
  - {below: 6, paint: 2}
`)
	first, _, err := carve.Bytes(spec)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		again, _, err := carve.Bytes(spec)
		if err != nil || !bytes.Equal(first, again) {
			t.Fatalf("a second carve differs: %v", err)
		}
	}
	if _, err := vox.Read(first, 0, 1); err != nil {
		t.Errorf("the carve does not read back: %v", err)
	}
}

// Every spec that cannot be carved is refused, and says why.
// anti-test of TestABoxFillsTheCubesItHolds
func TestASpecIsRefused(t *testing.T) {
	good := `dims: [4, 4, 4]
palette: {1: [1, 2, 3]}
ops:
  - fill: {box: {min: [0, 0, 0], max: [2, 2, 2]}, paint: 1}
`
	if _, err := carve.Read([]byte(good)); err != nil {
		t.Fatalf("the good spec: %v", err)
	}
	box, paint := "box: {min: [0, 0, 0], max: [2, 2, 2]}", "paint: 1}"
	ball := "ellipsoid: {centre: [1, 1, 1], radii: [1, 1, 1]}"
	noisy := func(said string) [2]string {
		return [2]string{paint, "paint: 1, noise: {" + said + "}}"}
	}
	shaped := func(said string) [2]string { return [2]string{box, said} }
	banded := func(said string) [2]string {
		return [2]string{"ops:", "bands: [" + said + "]\nops:"}
	}
	cases := map[string][2]string{
		"an unknown key":       {"dims:", "size: 3\ndims:"},
		"two dims":             {"[4, 4, 4]", "[4, 4]"},
		"a side of none":       {"[4, 4, 4]", "[4, 0, 4]"},
		"a side past 256":      {"[4, 4, 4]", "[4, 257, 4]"},
		"a side in halves":     {"[4, 4, 4]", "[4, 4.5, 4]"},
		"a paint of none":      {"{1: [1, 2, 3]}", "{0: [1, 2, 3]}"},
		"a paint past 255":     {"3]}", "3], 256: [1, 1, 1]}"},
		"a colour of two":      {"[1, 2, 3]}", "[1, 2]}"},
		"a colour past a byte": {"[1, 2, 3]}", "[1, 2, 300]}"},
		"no ops": {"ops:\n  - fill: {" + box + ", " + paint,
			"ops: []"},
		"a fill and a carve": {paint,
			paint + "\n    carve: {box: {min: [0, 0, 0], max: [1, 1, 1]}}"},
		"an op of nothing":     {"  - fill:", "  - {}\n  - fill:"},
		"a fill of no paint":   {", " + paint, "}"},
		"a paint unknown":      {paint, "paint: 2}"},
		"a carve with paint":   {"- fill:", "- carve:"},
		"two shapes":           {box, box + ", " + ball},
		"no shape":             {box + ", ", ""},
		"a box inside out":     {"max: [2, 2, 2]", "max: [2, 0, 2]"},
		"a box corner of two":  {"min: [0, 0, 0]", "min: [0, 0]"},
		"a place not a number": {"min: [0, 0, 0]", "min: [0, .nan, 0]"},
		"a flat ellipsoid": shaped(
			"ellipsoid: {centre: [1, 1, 1], radii: [1, 0, 1]}"),
		"a thin capsule": shaped(
			"capsule: {from: [0, 0, 0], to: [1, 1, 1], radius: 0}"),
		"a tube of one point": shaped("tube: {points: [[0, 0, 0]], radius: 1}"),
		"a tube point of four": shaped(
			"tube: {points: [[0, 0, 0], [1, 1, 1, 1]], radius: 1}"),
		"a tube of no width": shaped(
			"tube: {points: [[0, 0, 0], [1, 1, 1]], radius: -1}"),
		"noise of no scale": noisy("seed: 1, scale: 0, amount: 1, octaves: 1"),
		"noise of no amount": noisy(
			"seed: 1, scale: 1, amount: 0, octaves: 1"),
		"noise too fine": noisy(
			"seed: 1, scale: 0.009, amount: 1, octaves: 1"),
		"noise too wide": noisy(
			"seed: 1, scale: 2e6, amount: 1, octaves: 1"),
		"noise of no octaves": noisy("seed: 1, scale: 1, amount: 1"),
		"noise of nine": noisy(
			"seed: 1, scale: 1, amount: 1, octaves: 9"),
		"a negative seed": noisy(
			"seed: -1, scale: 1, amount: 1, octaves: 1"),
		"a band of no colour": banded("{below: 1, paint: 4}"),
		"bands high to low": banded(
			"{below: 3, paint: 1}, {below: 1, paint: 1}"),
		"a band at infinity": banded("{below: .inf, paint: 1}"),
		"two documents":      {"ops:", "---\nops:"},
		"keep of another":    {"ops:", "keep: floating\nops:"},
		"nothing":            {good, ""},
	}
	for name, change := range cases {
		spec := strings.Replace(good, change[0], change[1], 1)
		if spec == good {
			t.Fatalf("%s: %q is not in the spec", name, change[0])
		}
		if _, err := carve.Read([]byte(spec)); err == nil {
			t.Errorf("%s: read", name)
		}
	}
}

// limited is a spec of ops ops, each a tube through points points, and
// whether it reads.
func limited(ops, points int) error {
	var through []string
	for point := range points {
		through = append(through, fmt.Sprintf("[%d, 0, 0]", point%4))
	}
	op := "  - carve: {tube: {points: [" + strings.Join(through, ", ") +
		"], radius: 1}}\n"
	spec := "dims: [4, 4, 4]\nops:\n" + strings.Repeat(op, ops)
	_, err := carve.Read([]byte(spec))
	return err
}

// A spec of 256 ops reads and one of 257 does not; a tube through 1024
// points reads and one through 1025 does not. Noise from a hundredth of a
// cube wide to a million reads.
// anti-test of TestASpecIsRefused
func TestASpecAtItsLimitsReads(t *testing.T) {
	if err := limited(256, 2); err != nil {
		t.Errorf("256 ops: %v", err)
	}
	if limited(257, 2) == nil {
		t.Error("257 ops read")
	}
	if err := limited(1, 1024); err != nil {
		t.Errorf("1024 points: %v", err)
	}
	if limited(1, 1025) == nil {
		t.Error("1025 points read")
	}
	for _, scale := range []string{"0.01", "1e6"} {
		spec := `dims: [2, 2, 2]
palette: {1: [1, 1, 1]}
ops:
  - fill:
      box: {min: [0, 0, 0], max: [2, 2, 2]}
      noise: {seed: 0, scale: ` + scale + `, amount: 1, octaves: 1}
      paint: 1
`
		if _, err := carve.Read([]byte(spec)); err != nil {
			t.Errorf("noise %s cubes wide: %v", scale, err)
		}
	}
}

// A ball of radius 5 whose centre is a cube's middle holds the cube three
// along x and four along y from it: that middle is on its surface, at a
// distance that is exactly nought when each product is rounded on its
// own (3/5 and 4/5 squared sum to one), so a surface point is held.
func TestAThreeFourFivePointOnABallIsHeld(t *testing.T) {
	file := carved(t, `dims: [17, 17, 17]
palette: {1: [1, 1, 1]}
ops:
  - fill: {ellipsoid: {centre: [8.5, 8.5, 8.5], radii: [5, 5, 5]}, paint: 1}
`)
	if has(file, 11, 12, 8) != 1 || has(file, 5, 4, 8) != 1 {
		t.Errorf("the cubes at 3, 4, 0 from the centre are %d and %d",
			has(file, 11, 12, 8), has(file, 5, 4, 8))
	}
	if has(file, 12, 12, 8) != 0 {
		t.Error("a cube outside the ball is held")
	}
}

// standing is a stack two cubes wide on the floor, an overhang reaching
// east from its top, a cube that touches the stack only along an edge,
// and an island floating off to the east, with keep said as given.
func standing(keep string) string {
	return `dims: [8, 2, 6]
palette: {1: [1, 1, 1], 2: [2, 2, 2]}
` + keep + `ops:
  - fill: {box: {min: [0, 0, 0], max: [1, 1, 6]}, paint: 1}
  - fill: {box: {min: [1, 0, 4], max: [4, 1, 5]}, paint: 1}
  - fill: {box: {min: [1, 1, 1], max: [2, 2, 2]}, paint: 1}
  - fill: {box: {min: [6, 0, 2], max: [8, 2, 4]}, paint: 1}
bands:
  - {below: 1, paint: 2}
`
}

// keep: grounded empties the island and the cube that meets the stack
// only along an edge, and keeps the stack and its overhang, which reaches
// the floor face to face; then the bands paint what is left. Unsaid, the
// island stays.
func TestKeepGroundedEmptiesFloatingIslands(t *testing.T) {
	grounded := carved(t, standing("keep: grounded\n"))
	for _, kept := range [][3]uint8{{0, 0, 1}, {0, 0, 5}, {3, 0, 4}} {
		if has(grounded, kept[0], kept[1], kept[2]) != 1 {
			t.Errorf("cube %v of the stack or overhang is gone", kept)
		}
	}
	if has(grounded, 0, 0, 0) != 2 {
		t.Error("the band did not paint the floor after keep")
	}
	for _, gone := range [][3]uint8{{6, 0, 2}, {7, 1, 3}, {1, 1, 1}} {
		if has(grounded, gone[0], gone[1], gone[2]) != 0 {
			t.Errorf("cube %v is kept, joined to nothing", gone)
		}
	}
	if got := painted(grounded); got[1]+got[2] != 9 {
		t.Errorf("%v cubes are kept, wanted the stack's 6 and 3 overhanging",
			got)
	}
	if has(carved(t, standing("")), 6, 0, 2) != 1 {
		t.Error("with keep unsaid, the island went")
	}
}

// A wall 256 cubes long and tall, every cube joined to the floor by a
// long way round, is kept whole: the walk from the floor is a queue, not
// recursion, so its depth asks no stack.
func TestKeepGroundedWalksALargeModel(t *testing.T) {
	file := carved(t, `dims: [256, 1, 256]
palette: {1: [1, 1, 1]}
keep: grounded
ops:
  - fill: {box: {min: [0, 0, 0], max: [256, 1, 256]}, paint: 1}
  - carve: {box: {min: [1, 0, 0], max: [256, 1, 255]}}
`)
	if got := len(file.Models[0].Voxels); got != 256+255 {
		t.Errorf("%d cubes kept of the wall's 511", got)
	}
}
