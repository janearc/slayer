package oakland

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/janearc/slayer/maths"
)

// ExportMesh is one triangle mesh and its flat, linear-light material.
type ExportMesh struct {
	Name, Material string
	Colour         maths.Light
	Positions      []maths.Vec
	Normals        []maths.Vec
	Indices        []uint32
	Places         []maths.Subspace
}

// WriteGLB writes placed static geometry as a self-contained glTF 2.0 file.
// MetresPerUnit applies to both mesh coordinates and placement origins.
func WriteGLB(out io.Writer, name string, meshes []ExportMesh, metresPerUnit float64) error {
	if len(meshes) == 0 || !(metresPerUnit > 0) || !validNumber(metresPerUnit) {
		return fmt.Errorf("oakland: GLB export requires meshes and positive metres per unit")
	}
	spool, err := os.CreateTemp("", "oakland-glb-buffer-*")
	if err != nil {
		return err
	}
	defer os.Remove(spool.Name())
	defer spool.Close()
	made := glbExport{data: bufio.NewWriterSize(spool, 64<<10)}
	for _, mesh := range meshes {
		if err := made.add(mesh, metresPerUnit); err != nil {
			return fmt.Errorf("oakland: GLB export %q: %w", mesh.Name, err)
		}
	}
	nodes := make([]int, len(made.nodes))
	for i := range nodes {
		nodes[i] = i
	}
	doc := map[string]any{
		"asset": map[string]string{"version": "2.0", "generator": "Slayer Oakland"},
		"scene": 0, "scenes": []map[string]any{{"name": name, "nodes": nodes}},
		"nodes": made.nodes, "meshes": made.meshes, "materials": made.materials,
		"buffers":     []map[string]int64{{"byteLength": made.size}},
		"bufferViews": made.views, "accessors": made.accessors,
	}
	header, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	for len(header)%4 != 0 {
		header = append(header, ' ')
	}
	length := uint64(28) + uint64(len(header)) + uint64(made.size)
	if length > math.MaxUint32 {
		return fmt.Errorf("oakland: GLB exceeds the 32-bit container size")
	}
	words := []uint32{0x46546c67, 2, uint32(length), uint32(len(header)), 0x4e4f534a}
	if err := binary.Write(out, binary.LittleEndian, words); err != nil {
		return err
	}
	if _, err := out.Write(header); err != nil {
		return err
	}
	if err := binary.Write(out, binary.LittleEndian, []uint32{uint32(made.size), 0x004e4942}); err != nil {
		return err
	}
	if err := made.data.Flush(); err != nil {
		return err
	}
	if _, err := spool.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err = io.Copy(out, spool)
	return err
}

type glbExport struct {
	data                                       *bufio.Writer
	size                                       int64
	err                                        error
	nodes, meshes, materials, views, accessors []map[string]any
}

// add checks and appends mesh data and its placement to the GLB export.
func (made *glbExport) add(mesh ExportMesh, unit float64) error {
	if len(mesh.Positions) == 0 || len(mesh.Indices) == 0 || len(mesh.Indices)%3 != 0 || len(mesh.Places) == 0 ||
		(len(mesh.Normals) != 0 && len(mesh.Normals) != len(mesh.Positions)) {
		return fmt.Errorf("invalid positions, normals, triangles, or placements")
	}
	needed := int64(len(mesh.Positions))*12 + int64(len(mesh.Normals))*12 + int64(len(mesh.Indices))*4
	if needed > math.MaxUint32-made.size {
		return fmt.Errorf("triangle buffers exceed the GLB size")
	}
	position, err := made.vectors(mesh.Positions, true)
	if err != nil {
		return err
	}
	attributes := map[string]int{"POSITION": position}
	if len(mesh.Normals) != 0 {
		normal, err := made.vectors(mesh.Normals, false)
		if err != nil {
			return err
		}
		attributes["NORMAL"] = normal
	}
	start := made.size
	for _, index := range mesh.Indices {
		if uint64(index) >= uint64(len(mesh.Positions)) {
			return fmt.Errorf("triangle index %d exceeds the vertex table", index)
		}
		made.word(index)
	}
	indices := made.accessor(start, 5125, len(mesh.Indices), "SCALAR")
	colour := [4]float64{0, 0, 0, 1}
	for i, channel := range [...]float64{mesh.Colour.R, mesh.Colour.G, mesh.Colour.B} {
		if !validNumber(channel) {
			return fmt.Errorf("invalid material colour")
		}
		colour[i] = max(0, min(1, channel))
	}
	material := len(made.materials)
	materialName := mesh.Material
	if materialName == "" {
		materialName = mesh.Name
	}
	made.materials = append(made.materials, map[string]any{
		"name":                 materialName,
		"pbrMetallicRoughness": map[string]any{"baseColorFactor": colour, "metallicFactor": 0, "roughnessFactor": 1},
	})
	index := len(made.meshes)
	made.meshes = append(made.meshes, map[string]any{
		"name":       mesh.Name,
		"primitives": []map[string]any{{"attributes": attributes, "indices": indices, "material": material}},
	})
	for _, place := range mesh.Places {
		offset := place.Origin.Scale(unit)
		scale := place.Scale
		if scale == 0 {
			scale = 1
		}
		scale *= unit
		if !validNumber(scale) || scale <= 0 || !validNumber(offset.X) || !validNumber(offset.Y) || !validNumber(offset.Z) {
			return fmt.Errorf("invalid placement")
		}
		rotation := exportRotation(place.Orientation)
		for _, value := range rotation {
			if !validNumber(value) {
				return fmt.Errorf("invalid placement rotation")
			}
		}
		made.nodes = append(made.nodes, map[string]any{
			"name": mesh.Name, "mesh": index, "rotation": rotation,
			"translation": [3]float64{offset.X, offset.Y, offset.Z},
			"scale":       [3]float64{scale, scale, scale},
		})
	}
	return made.err
}

// vectors writes float32 vectors and records position bounds when required.
func (made *glbExport) vectors(points []maths.Vec, positions bool) (int, error) {
	start := made.size
	low := [3]float32{math.MaxFloat32, math.MaxFloat32, math.MaxFloat32}
	high := [3]float32{-math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
	for _, point := range points {
		if !positions {
			point = point.Unit()
		}
		for axis, value := range [3]float64{point.X, point.Y, point.Z} {
			if !validNumber(value) || math.Abs(value) > math.MaxFloat32 {
				return 0, fmt.Errorf("invalid geometry coordinate")
			}
			scalar := float32(value)
			low[axis], high[axis] = min(low[axis], scalar), max(high[axis], scalar)
			made.word(math.Float32bits(scalar))
		}
	}
	index := made.accessor(start, 5126, len(points), "VEC3")
	if positions {
		made.accessors[index]["min"], made.accessors[index]["max"] = low, high
	}
	return index, made.err
}

// accessor records a view of the binary buffer and its glTF accessor.
func (made *glbExport) accessor(start int64, component, count int, vector string) int {
	view := len(made.views)
	target := 34962 // ARRAY_BUFFER
	if vector == "SCALAR" {
		target = 34963 // ELEMENT_ARRAY_BUFFER
	}
	made.views = append(made.views, map[string]any{
		"buffer": 0, "byteOffset": start, "byteLength": made.size - start, "target": target,
	})
	made.accessors = append(made.accessors, map[string]any{
		"bufferView": view, "componentType": component, "count": count, "type": vector,
	})
	return len(made.accessors) - 1
}

// word writes a little-endian word unless an earlier output error is pending.
func (made *glbExport) word(value uint32) {
	if made.err != nil {
		return
	}
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], value)
	_, made.err = made.data.Write(data[:])
	made.size += int64(len(data))
}

// exportRotation recovers a quaternion from the most stable diagonal term.
func exportRotation(turn maths.Orientation) [4]float64 {
	x, y, z := turn.Out(maths.XAxis), turn.Out(maths.YAxis), turn.Out(maths.ZAxis)
	if trace := x.X + y.Y + z.Z; trace > 0 {
		s := 2 * math.Sqrt(1+trace)
		return [4]float64{(y.Z - z.Y) / s, (z.X - x.Z) / s, (x.Y - y.X) / s, s / 4}
	}
	if x.X > y.Y && x.X > z.Z {
		s := 2 * math.Sqrt(1+x.X-y.Y-z.Z)
		return [4]float64{s / 4, (y.X + x.Y) / s, (z.X + x.Z) / s, (y.Z - z.Y) / s}
	}
	if y.Y > z.Z {
		s := 2 * math.Sqrt(1+y.Y-x.X-z.Z)
		return [4]float64{(y.X + x.Y) / s, s / 4, (z.Y + y.Z) / s, (z.X - x.Z) / s}
	}
	s := 2 * math.Sqrt(1+z.Z-x.X-y.Y)
	return [4]float64{(z.X + x.Z) / s, (z.Y + y.Z) / s, s / 4, (x.Y - y.X) / s}
}
