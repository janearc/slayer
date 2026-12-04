//go:build nanovdb && cgo

package nanovdb

/*
#cgo CXXFLAGS: -std=c++17 -I${SRCDIR}/upstream
#include <stdlib.h>
#include "nvdb.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

type Grid struct {
	handle unsafe.Pointer
	Bounds [6]float64
	Pitch  float64
}

// Open opens encoded NanoVDB data and returns an owned grid handle.
func Open(data []byte) (Grid, error) {
	if len(data) == 0 {
		return Grid{}, fmt.Errorf("empty NanoVDB file")
	}
	var bounds [7]C.double
	handle := C.slayer_nvdb_open(unsafe.Pointer(&data[0]), C.size_t(len(data)), &bounds[0])
	if handle == nil {
		return Grid{}, fmt.Errorf("expected a valid uncompressed NanoVDB file containing one float level set")
	}
	var result Grid
	result.handle = handle
	for i := range result.Bounds {
		result.Bounds[i] = float64(bounds[i])
	}
	result.Pitch = float64(bounds[6])
	return result, nil
}

// Close releases the native resources owned by the grid.
func (grid Grid) Close() { C.slayer_nvdb_close(grid.handle) }

// Distance samples the grid’s signed distance at a world position.
func (grid Grid) Distance(x, y, z float64) float64 {
	return float64(C.slayer_nvdb_sample(grid.handle, C.double(x), C.double(y), C.double(z)))
}

// Encode writes sampled float32 distances to a named NanoVDB grid.
func Encode(name string, pitch float64, origin [3]float64, dims [3]int, values []float32) ([]byte, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	at := [3]C.double{C.double(origin[0]), C.double(origin[1]), C.double(origin[2])}
	shape := [3]C.int{C.int(dims[0]), C.int(dims[1]), C.int(dims[2])}
	var size C.size_t
	encoded := C.slayer_nvdb_encode(cname, C.double(pitch), &at[0], &shape[0], (*C.float)(unsafe.Pointer(&values[0])), &size)
	if encoded == nil {
		return nil, fmt.Errorf("could not encode NanoVDB level set at the requested pitch")
	}
	defer C.free(encoded)
	if size > 32<<20 {
		return nil, fmt.Errorf("NanoVDB grid exceeds 32 MiB")
	}
	return C.GoBytes(encoded, C.int(size)), nil
}
