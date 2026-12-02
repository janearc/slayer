package terrain

import (
	"crypto/sha256"
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// ReliefMeshStats accounts for every triangle in the supplied sample grid.
type ReliefMeshStats struct {
	Retained  int     `json:"retained_triangles"`
	Omitted   int     `json:"omitted_triangles"`
	Clearance float64 `json:"minimum_vertex_clearance_m"`
}

// ReliefLandMesh triangulates the sampled gnomonic heights in metre east,
// up, south axes centred at the radial anchor on the reference sphere.
// It retains original sample heights and excludes triangles whose vertices
// do not guarantee clearance above the currently rendered opaque sphere.
// The result is open at its edges and has no sea, skirt, or infilled cells.
func ReliefLandMesh(window Window, radius float64) (*mesh.Mesh, ReliefMeshStats, error) {
	across, down, step := window.Size()
	if across < 2 || down < 2 || across > 128 || down > 128 ||
		len(window.heights) != across*down ||
		!validCityNumber(radius, 100, 1e13) || !validCityNumber(step, 1, radius/100) {
		return nil, ReliefMeshStats{}, fmt.Errorf("relief land mesh needs a bounded metre window and reference sphere")
	}
	// This exceeds the sag between any two same-cell directions. On a
	// gnomonic plane the normalization derivative has norm at most 1/R;
	// thus their unit chord is at most sqrt(2)*step/R. With that bound,
	// projecting a retained triangle onto one corner direction puts all
	// three vertices strictly above radius.
	clearance := 2*(step/radius)*step + .01
	stats := ReliefMeshStats{Clearance: clearance}
	vertices := make([]maths.Vec, 0, len(window.heights))
	faces := make([][3]int, 0, 2*(across-1)*(down-1))
	indices := make([]int, len(window.heights))
	for index, height := range window.heights {
		x, y := index%across, index/across
		point := window.cityPoint(x, y)
		if !validCityNumber(point.East, -radius/100, radius/100) ||
			!validCityNumber(point.North, -radius/100, radius/100) ||
			!validCityNumber(height, -radius/100, radius/100) {
			return nil, ReliefMeshStats{}, fmt.Errorf("relief land mesh samples must lie within one hundredth of the radius")
		}
		indices[index] = -1
	}
	for row := 0; row < down-1; row++ {
		for column := 0; column < across-1; column++ {
			base := row*across + column
			nw, ne, sw, se := base, base+1, base+across, base+across+1
			for _, face := range [2][3]int{{nw, sw, se}, {nw, se, ne}} {
				if min(window.heights[face[0]], window.heights[face[1]], window.heights[face[2]]) < clearance {
					stats.Omitted++
					continue
				}
				for corner, cell := range face {
					if indices[cell] < 0 {
						point := window.cityPoint(cell%across, cell/across)
						indices[cell] = len(vertices)
						vertices = append(vertices, gnomonicReliefPoint(point, radius, window.heights[cell]))
					}
					face[corner] = indices[cell]
				}
				faces = append(faces, face)
				stats.Retained++
			}
		}
	}
	if len(faces) == 0 {
		return nil, stats, fmt.Errorf("relief land mesh has no triangle wholly above the reference sphere")
	}
	made, err := mesh.New(vertices, faces, nil, false)
	return made, stats, err
}

// Compute the local height without subtracting two planet radii.
func gnomonicReliefPoint(point CityPoint, radius, height float64) maths.Vec {
	east, north := point.East/radius, point.North/radius
	tangent2 := east*east + north*north
	length := math.Sqrt(1 + tangent2)
	scale := (1 + height/radius) / length
	vertical := (height - radius*tangent2/(1+length)) / length
	return maths.V(point.East*scale, vertical, -point.North*scale)
}

// ReliefGridDigest identifies the renderable grid independently of YAML's
// treatment of signed zero. The original planner window digest remains bit-exact.
func ReliefGridDigest(window Window) [32]byte {
	if window.west == 0 {
		window.west = 0
	}
	if window.north == 0 {
		window.north = 0
	}
	window.heights = append([]float64(nil), window.heights...)
	for i := range window.heights {
		if window.heights[i] == 0 {
			window.heights[i] = 0
		}
	}
	return sha256.Sum256(window.Bytes())
}
