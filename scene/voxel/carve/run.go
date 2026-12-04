package carve

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel/vox"
)

// block is a model's cubes as carving holds them: the paint of each, nought
// for empty, x fastest, then y, then z.
type block struct {
	dims  [axes]int
	cubes []uint8
	pitch float64
	start maths.Vec
}

// Carve is the checked spec's model as a .vox file: every op in its
// order, then the bands, then each paint's colour, opaque. The same spec
// is the same file on the same architecture: carving's own products are
// each rounded, but gradient noise's last bit is the machine's (its
// package pins arm64's), so across architectures only where noise agrees.
func (spec Spec) Carve() vox.File {
	made := block{pitch: 1}
	for axis, side := range spec.Dims {
		made.dims[axis] = int(side)
	}
	spec.apply(&made)
	file := vox.File{Painted: true,
		Models: []vox.Model{{Size: made.dims, Voxels: made.voxels()}}}
	file.Palette = spec.palette()
	return file
}

// apply replays the authored paint and carve operations in order into the voxel block.
func (spec Spec) apply(made *block) {
	made.cubes = make([]uint8, made.dims[0]*made.dims[1]*made.dims[2])
	for _, each := range spec.Ops {
		if each.Fill != nil {
			made.apply(*each.Fill, uint8(*each.Fill.Paint))
			continue
		}
		made.apply(*each.Carve, 0)
	}
	if spec.Keep == keepGrounded {
		made.ground()
	}
	made.band(spec.Bands)
}

// palette expands the authored palette into the full byte-indexed colour table.
func (spec Spec) palette() [256][4]uint8 {
	var palette [256][4]uint8
	for paint, colour := range spec.Palette {
		palette[paint] = [4]uint8{uint8(colour[0]), uint8(colour[1]),
			uint8(colour[2]), opaque}
	}
	return palette
}

// Bytes is the spec a YAML document says, carved and encoded.
func Bytes(source []byte) ([]byte, vox.File, error) {
	spec, err := Read(source)
	if err != nil {
		return nil, vox.File{}, err
	}
	file := spec.Carve()
	data, err := file.Encode()
	return data, file, err
}

// apply sets every cube the shaping holds to paint: a fill's paint, or
// nought for a carve. Only cubes in the shape's box, widened by its
// noise's amount, can be held, so only they are asked.
func (made *block) apply(shaped Shaped, paint uint8) {
	shape := shaped.shape()
	low, high := shape.bounds()
	reach := 0.0
	if shaped.Noise != nil {
		reach = shaped.Noise.Amount
	}
	pad := maths.V(reach, reach, reach)
	from, to := made.span(low.Sub(pad)), made.span(high.Add(pad))
	for z := from[2]; z <= to[2]; z++ {
		for y := from[1]; y <= to[1]; y++ {
			for x := from[0]; x <= to[0]; x++ {
				middle := maths.V(float64(x)+half, float64(y)+half,
					float64(z)+half).Scale(made.pitch).Add(made.start)
				if holds(shaped, shape, middle) {
					made.cubes[made.index(x, y, z)] = paint
				}
			}
		}
	}
}

// holds is whether the shaping holds a point: its shape's distance, less
// the noise's push there, is nought or below.
func holds(shaped Shaped, shape solid, p maths.Vec) bool {
	distance := shape.distance(p)
	if shaped.Noise != nil {
		distance -= product(shaped.Noise.Amount, shaped.Noise.at(p))
	}
	return distance <= 0
}

// span is the cube of the model nearest a corner: the cube it falls in,
// held inside the model. A shape wholly outside asks the cubes along the
// side nearest it, which it does not hold. Holding the corner before it
// is a whole number keeps a far one from overflowing.
func (made *block) span(corner maths.Vec) [axes]int {
	var cube [axes]int
	local := corner.Sub(made.start).Scale(1 / made.pitch)
	for axis, at := range [axes]float64{local.X, local.Y, local.Z} {
		cube[axis] = int(math.Min(math.Max(math.Floor(at), 0),
			float64(made.dims[axis]-1)))
	}
	return cube
}

// ground empties every filled cube that no path of filled cubes, face to
// face, joins to a filled cube on the floor, z nought. It walks from the
// floor with a queue of its own, not by recursion, so a model of 256
// cubes a side asks no more stack than one of one.
func (made *block) ground() {
	reached := make([]bool, len(made.cubes))
	var queue []int32
	reach := func(x, y, z int) {
		if x < 0 || y < 0 || z < 0 || x >= made.dims[0] ||
			y >= made.dims[1] || z >= made.dims[2] {
			return
		}
		cube := made.index(x, y, z)
		if made.cubes[cube] != 0 && !reached[cube] {
			reached[cube] = true
			queue = append(queue, int32(cube))
		}
	}
	for y := range made.dims[1] {
		for x := range made.dims[0] {
			reach(x, y, 0)
		}
	}
	for head := 0; head < len(queue); head++ {
		cube := int(queue[head])
		x, y := cube%made.dims[0], cube/made.dims[0]%made.dims[1]
		z := cube / (made.dims[0] * made.dims[1])
		reach(x-1, y, z)
		reach(x+1, y, z)
		reach(x, y-1, z)
		reach(x, y+1, z)
		reach(x, y, z-1)
		reach(x, y, z+1)
	}
	for cube := range made.cubes {
		if !reached[cube] {
			made.cubes[cube] = 0
		}
	}
}

// index is where cube x, y, z is in cubes.
func (made *block) index(x, y, z int) int {
	return x + made.dims[0]*(y+made.dims[1]*z)
}

// band paints every filled cube with the paint of the first band its
// middle is below; a cube above every band keeps its paint.
func (made *block) band(bands []Band) {
	for z := range made.dims[2] {
		middle := (float64(z) + half) * made.pitch
		at := firstBand(bands, middle)
		if at == noBand {
			continue
		}
		for y := range made.dims[1] {
			for x := range made.dims[0] {
				if cube := made.index(x, y, z); made.cubes[cube] != 0 {
					made.cubes[cube] = uint8(bands[at].Paint)
				}
			}
		}
	}
}

// firstBand is the first band whose height is above middle, or noBand
// where there is none.
func firstBand(bands []Band, middle float64) int {
	for at, each := range bands {
		if middle < each.Below {
			return at
		}
	}
	return noBand
}

// noBand is the place of no band in a list of them.
const noBand = -1

// voxels is the filled cubes as a model's voxels, z slowest and x
// fastest, as MagicaVoxel writes them.
func (made *block) voxels() []vox.Voxel {
	var out []vox.Voxel
	for z := range made.dims[2] {
		for y := range made.dims[1] {
			for x := range made.dims[0] {
				if paint := made.cubes[made.index(x, y, z)]; paint != 0 {
					out = append(out, vox.Voxel{X: uint8(x), Y: uint8(y),
						Z: uint8(z), Paint: paint})
				}
			}
		}
	}
	return out
}
