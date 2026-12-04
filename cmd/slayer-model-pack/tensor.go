package main

import (
	"cmp"
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
)

const maxHeader = 16 << 20

type tensor struct {
	Type    string   `json:"dtype"`
	Shape   []int64  `json:"shape"`
	Offsets [2]int64 `json:"data_offsets"`
}

// bytes is the size of the tensor’s addressed data span.
func (entry tensor) bytes() int64 { return entry.Offsets[1] - entry.Offsets[0] }

type tensorFile struct {
	file  *os.File
	start int64
	index map[string]tensor
	names []string
}

// openTensorFile reads and checks the SafeTensors tensor layout.
func openTensorFile(path string) (*tensorFile, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	result, err := readTensorFile(file)
	if err != nil {
		file.Close()
		return nil, err
	}
	return result, nil
}

// readTensorFile decodes the header and checks complete data coverage.
func readTensorFile(file *os.File) (*tensorFile, error) {
	var headerSize uint64
	if err := binary.Read(file, binary.LittleEndian, &headerSize); err != nil {
		return nil, err
	}
	if headerSize == 0 || headerSize > maxHeader {
		return nil, fmt.Errorf("invalid Safetensors header size")
	}
	raw := make([]byte, headerSize)
	if _, err := io.ReadFull(file, raw); err != nil {
		return nil, err
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	delete(fields, "__metadata__")
	index := make(map[string]tensor, len(fields))
	names := make([]string, 0, len(fields))
	for name, value := range fields {
		var entry tensor
		if err := json.Unmarshal(value, &entry, json.RejectUnknownMembers(true)); err != nil {
			return nil, err
		}
		if err := entry.validateSize(); err != nil {
			return nil, fmt.Errorf("tensor %s: %w", name, err)
		}
		names = append(names, name)
		index[name] = entry
	}
	slices.SortFunc(names, func(left, right string) int {
		return cmp.Compare(index[left].Offsets[0], index[right].Offsets[0])
	})
	result := &tensorFile{file: file, start: 8 + int64(headerSize), index: index, names: names}
	return result, result.checkExtent()
}

// validateSize checks offsets against the shape and scalar storage width.
func (entry tensor) validateSize() error {
	sizes := map[string]int64{"BF16": 2, "F16": 2, "F32": 4, "U32": 4, "I32": 4}
	size := sizes[entry.Type]
	if size == 0 || entry.Offsets[0] < 0 || entry.Offsets[1] < entry.Offsets[0] {
		return fmt.Errorf("unknown dtype or invalid offsets")
	}
	for _, dimension := range entry.Shape {
		if dimension <= 0 || dimension > math.MaxInt64/size {
			return fmt.Errorf("invalid shape")
		}
		size *= dimension
	}
	if size != entry.bytes() {
		return fmt.Errorf("shape and byte range disagree")
	}
	return nil
}

// checkExtent requires adjacent spans that consume the entire payload.
func (input *tensorFile) checkExtent() error {
	var cursor int64
	for _, name := range input.names {
		entry := input.index[name]
		if entry.Offsets[0] != cursor {
			return fmt.Errorf("noncontiguous tensor at %s", name)
		}
		cursor = entry.Offsets[1]
	}
	stored, err := input.file.Stat()
	if err != nil {
		return err
	}
	if cursor == 0 || cursor != stored.Size()-input.start {
		return fmt.Errorf("tensor byte ranges do not cover the file")
	}
	return nil
}

// section restricts reads to one tensor span.
func (input *tensorFile) section(entry tensor) *io.SectionReader {
	return io.NewSectionReader(input.file, input.start+entry.Offsets[0], entry.bytes())
}

// inspect counts storage types and reads Float32 values for finiteness.
func (input *tensorFile) inspect() (inspection, error) {
	out := inspection{Tensors: make(map[string]int), Bytes: 0, FiniteFloat32: true}
	buffer := make([]byte, 64<<10)
	for name, entry := range input.index {
		out.Tensors[entry.Type]++
		out.Bytes += entry.bytes()
		if entry.Type != "F32" {
			continue
		}
		source := input.section(entry)
		for remaining := entry.bytes(); remaining > 0; {
			count := min(int64(len(buffer)), remaining)
			if _, err := io.ReadFull(source, buffer[:count]); err != nil {
				return out, fmt.Errorf("read %s: %w", name, err)
			}
			for offset := int64(0); offset < count; offset += 4 {
				bits := binary.LittleEndian.Uint32(buffer[offset:])
				out.FiniteFloat32 = out.FiniteFloat32 && bits&0x7f800000 != 0x7f800000
			}
			remaining -= count
		}
	}
	return out, nil
}

type inspection struct {
	Tensors       map[string]int `json:"tensor_dtypes"`
	Bytes         int64          `json:"tensor_bytes"`
	FiniteFloat32 bool           `json:"finite_float32"`
}
