//go:build nanovdb && cgo

package oakland

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/oakland/internal/nanovdb"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/voxel"
)

const maxNanoSamples = 4 << 20

// volumeDims computes the padded sample counts for a bounded volume.
func volumeDims(bounds maths.Box, pitch float64, padding int) ([3]int, error) {
	span := bounds.Max.Sub(bounds.Min)
	var dims [3]int
	count := 1
	for i, side := range [...]float64{span.X, span.Y, span.Z} {
		n := math.Ceil(side/pitch) + float64(padding)
		if !validNumber(side) || side <= 0 || !validNumber(n) || n > float64(maxNanoSamples/count) {
			return dims, fmt.Errorf("oakland: NanoVDB needs finite bounds and at most %d samples", maxNanoSamples)
		}
		dims[i] = int(n)
		count *= dims[i]
	}
	return dims, nil
}

// decodeNanoVDB opens a checked grid and extracts a mesh within the import limits.
func decodeNanoVDB(data []byte, limits Limits) (*mesh.Mesh, error) {
	volume, err := nanovdb.Open(data)
	if err != nil {
		return nil, err
	}
	defer volume.Close()
	b := volume.Bounds
	bounds := maths.NewBox(maths.V(b[0], b[1], b[2]), maths.V(b[3], b[4], b[5]))
	dims, err := volumeDims(bounds, volume.Pitch, 4)
	if err != nil {
		return nil, err
	}
	centre := bounds.Min.Scale(.5).Add(bounds.Max.Scale(.5))
	grid, err := voxel.New(maths.V(float64(dims[0]), float64(dims[1]), float64(dims[2])), volume.Pitch)
	if err != nil {
		return nil, err
	}
	parts, err := grid.FieldSurfaceWith(func(p maths.Vec) (float64, voxel.Voxel) {
		p = centre.Add(p)
		return volume.Distance(p.X, p.Y, p.Z), 1
	}, voxel.FieldFinish{Smoothing: .85})
	if err != nil {
		return nil, err
	}
	skin := parts[0].Mesh.(*shape.Mesh)
	if limits == (Limits{}) {
		limits = DefaultLimits()
	}
	if len(skin.Vertices) > limits.Vertices || len(skin.Faces) > limits.Indices/3 {
		return nil, fmt.Errorf("oakland: NanoVDB contour exceeds the geometry limits")
	}
	vertices := make([]maths.Vec, len(skin.Vertices))
	for i, point := range skin.Vertices {
		vertices[i] = point.Add(centre)
	}
	return mesh.New(vertices, skin.Faces, skin.Normals, true)
}

// encodeNanoVDB samples the signed field on a bounded grid at the requested pitch.
func encodeNanoVDB(name string, field voxel.SurfaceField, bounds maths.Box, pitch float64) ([]byte, error) {
	dims, err := volumeDims(bounds, pitch, 9)
	if err != nil {
		return nil, err
	}
	origin := bounds.Min.Sub(maths.V(4*pitch, 4*pitch, 4*pitch))
	samples := make([]float32, 0, dims[0]*dims[1]*dims[2])
	for z := 0; z < dims[2]; z++ {
		for y := 0; y < dims[1]; y++ {
			for x := 0; x < dims[0]; x++ {
				point := origin.Add(maths.V(float64(x)*pitch, float64(y)*pitch, float64(z)*pitch))
				distance, _ := field(point)
				if !validNumber(distance) || math.Abs(distance) > math.MaxFloat32 {
					return nil, fmt.Errorf("oakland: NanoVDB field returned an invalid distance")
				}
				if distance < 0 && (x == 0 || y == 0 || z == 0 || x == dims[0]-1 || y == dims[1]-1 || z == dims[2]-1) {
					return nil, fmt.Errorf("oakland: NanoVDB field crosses the padded export boundary")
				}
				samples = append(samples, float32(distance))
			}
		}
	}
	return nanovdb.Encode(name, pitch, [3]float64{origin.X, origin.Y, origin.Z}, dims, samples)
}
