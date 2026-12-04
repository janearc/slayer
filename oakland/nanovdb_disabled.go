//go:build !nanovdb || !cgo

package oakland

import (
	"errors"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/voxel"
)

var errNanoVDBDisabled = errors.New("oakland: NanoVDB requires a Slayer build with cgo and -tags nanovdb")

// decodeNanoVDB reports that NanoVDB decoding was omitted from this build.
func decodeNanoVDB([]byte, Limits) (*mesh.Mesh, error) { return nil, errNanoVDBDisabled }

// encodeNanoVDB reports that NanoVDB encoding was omitted from this build.
func encodeNanoVDB(string, voxel.SurfaceField, maths.Box, float64) ([]byte, error) {
	return nil, errNanoVDBDisabled
}
