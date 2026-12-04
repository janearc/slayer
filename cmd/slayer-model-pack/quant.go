package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

const (
	groupSize   = 64
	bfloatBytes = 2
	levels      = 15
	minScale    = 1e-7
	batchGroups = 1024
)

// fromBFloat expands the stored BF16 bits into a Float32 value.
func fromBFloat(bits uint16) float32 {
	return math.Float32frombits(uint32(bits) << 16)
}

// toBFloat rounds a Float32 value to BF16 with ties to even.
func toBFloat(value float32) uint16 {
	bits := math.Float32bits(value)
	return uint16((bits + 0x7fff + ((bits >> 16) & 1)) >> 16)
}

// quantGroup applies MLX’s endpoint-anchored affine quantizer to one group.
func quantGroup(input, packed []byte) (uint16, uint16, error) {
	var values [groupSize]float32
	low, high := float32(math.Inf(1)), float32(math.Inf(-1))
	for i := range values {
		bits := binary.LittleEndian.Uint16(input[i*bfloatBytes:])
		if bits&0x7f80 == 0x7f80 {
			return 0, 0, fmt.Errorf("quantized group has a nonfinite weight")
		}
		value := fromBFloat(bits)
		values[i] = value
		low, high = min(low, value), max(high, value)
	}
	scale := max((high-low)/levels, minScale)
	edge := low
	if -low <= high {
		edge, scale = high, -scale
	}
	var bias float32
	if point := roundEven(edge / scale); point != 0 {
		scale, bias = edge/point, edge
	}
	for i := range packed {
		lowBits := quantIndex(values[2*i], scale, bias)
		highBits := quantIndex(values[2*i+1], scale, bias)
		packed[i] = lowBits | highBits<<4
	}
	return toBFloat(scale), toBFloat(bias), nil
}

// roundEven follows the native index tie behavior.
func roundEven(value float32) float32 {
	return float32(math.RoundToEven(float64(value)))
}

// quantIndex rounds and clamps an affine index to a nibble.
func quantIndex(value, scale, bias float32) byte {
	return byte(min(max(roundEven((value-bias)/scale), 0), levels))
}

type packingPlan struct {
	index map[string]tensor
	last  int64
	count int
}

// add appends one contiguous tensor to the output layout.
func (plan *packingPlan) add(name, dtype string, shape []int64, size int64) {
	plan.index[name] = tensor{Type: dtype, Shape: shape, Offsets: [2]int64{plan.last, plan.last + size}}
	plan.last += size
}

// quantizable selects BF16 matrices with complete groups.
func quantizable(name string, entry tensor) bool {
	return entry.Type == "BF16" && strings.HasSuffix(name, ".weight") &&
		len(entry.Shape) == 2 && entry.Shape[1]%groupSize == 0
}

// planPacking assigns output offsets before writing coefficients.
func planPacking(input *tensorFile) packingPlan {
	plan := packingPlan{index: make(map[string]tensor)}
	for _, name := range input.names {
		entry := input.index[name]
		if !quantizable(name, entry) {
			plan.add(name, entry.Type, entry.Shape, entry.bytes())
			continue
		}
		rows, columns := entry.Shape[0], entry.Shape[1]
		groupShape := []int64{rows, columns / groupSize}
		groupBytes := rows * columns / groupSize * bfloatBytes
		plan.add(name, "U32", []int64{rows, columns / 8}, entry.bytes()/4)
		prefix := strings.TrimSuffix(name, ".weight")
		plan.add(prefix+".scales", "BF16", groupShape, groupBytes)
		plan.add(prefix+".biases", "BF16", groupShape, groupBytes)
		plan.count++
	}
	return plan
}

// packFile writes the model with contiguous, bounded tensor extents.
func packFile(input *tensorFile, dst *os.File) (int, error) {
	plan := planPacking(input)
	if plan.count == 0 {
		return 0, fmt.Errorf("no BF16 matrices can be packed")
	}
	raw, err := json.Marshal(plan.index)
	if err != nil {
		return 0, err
	}
	raw = append(raw, strings.Repeat(" ", (8-len(raw)%8)%8)...)
	if err := binary.Write(dst, binary.LittleEndian, uint64(len(raw))); err != nil {
		return 0, err
	}
	if _, err := dst.Write(raw); err != nil {
		return 0, err
	}
	start := 8 + int64(len(raw))
	if err := dst.Truncate(start + plan.last); err != nil {
		return 0, err
	}
	packer := newMatrixPacker(dst, start, plan)
	for _, name := range input.names {
		entry := input.index[name]
		source := input.section(entry)
		if err := packer.write(name, entry, source); err != nil {
			return 0, fmt.Errorf("pack %s: %w", name, err)
		}
	}
	return plan.count, dst.Sync()
}

type matrixPacker struct {
	file    *os.File
	index   map[string]tensor
	start   int64
	weights []byte
	packed  []byte
	scales  []byte
	biases  []byte
}

// newMatrixPacker allocates reusable buffers for a small group of rows.
func newMatrixPacker(file *os.File, start int64, plan packingPlan) *matrixPacker {
	return &matrixPacker{
		file: file, index: plan.index, start: start,
		weights: make([]byte, batchGroups*groupSize*bfloatBytes),
		packed:  make([]byte, batchGroups*groupSize/2),
		scales:  make([]byte, batchGroups*bfloatBytes),
		biases:  make([]byte, batchGroups*bfloatBytes),
	}
}

// write copies an unchanged tensor or packs its selected matrix.
func (packer *matrixPacker) write(name string, entry tensor, source io.Reader) error {
	if !quantizable(name, entry) {
		writer := io.NewOffsetWriter(packer.file, packer.start+packer.index[name].Offsets[0])
		count, err := io.Copy(writer, source)
		if err == nil && count != entry.bytes() {
			err = io.ErrUnexpectedEOF
		}
		return err
	}
	return packer.matrix(name, entry, source)
}

// matrix reads groups in small batches and packs them in source order.
func (packer *matrixPacker) matrix(name string, entry tensor, source io.Reader) error {
	total := entry.bytes() / (groupSize * bfloatBytes)
	for group := int64(0); group < total; {
		count := min(int64(batchGroups), total-group)
		if _, err := io.ReadFull(source, packer.weights[:count*groupSize*bfloatBytes]); err != nil {
			return err
		}
		for i := int64(0); i < count; i++ {
			scale, bias, err := quantGroup(packer.weights[i*groupSize*bfloatBytes:],
				packer.packed[i*groupSize/2:(i+1)*groupSize/2])
			if err != nil {
				return err
			}
			binary.LittleEndian.PutUint16(packer.scales[i*bfloatBytes:], scale)
			binary.LittleEndian.PutUint16(packer.biases[i*bfloatBytes:], bias)
		}
		if err := packer.flush(name, group, count); err != nil {
			return err
		}
		group += count
	}
	return nil
}

// flush writes the three spans for a batch at their planned offsets.
func (packer *matrixPacker) flush(name string, group, count int64) error {
	prefix := strings.TrimSuffix(name, ".weight")
	writes := []struct {
		target string
		width  int64
		data   []byte
	}{
		{name, groupSize / 2, packer.packed},
		{prefix + ".scales", bfloatBytes, packer.scales},
		{prefix + ".biases", bfloatBytes, packer.biases},
	}
	for _, write := range writes {
		offset := packer.start + packer.index[write.target].Offsets[0] + group*write.width
		if _, err := packer.file.WriteAt(write.data[:count*write.width], offset); err != nil {
			return err
		}
	}
	return nil
}
