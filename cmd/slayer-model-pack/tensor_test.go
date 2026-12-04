package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestTensorFileChecksContiguousData(t *testing.T) {
	valid := `{"weight":{"dtype":"BF16","shape":[2],"data_offsets":[0,4]}}`
	for name, header := range map[string]string{
		"valid":        valid,
		"gap":          `{"weight":{"dtype":"BF16","shape":[2],"data_offsets":[1,5]}}`,
		"wrong shape":  `{"weight":{"dtype":"BF16","shape":[3],"data_offsets":[0,4]}}`,
		"extra offset": `{"weight":{"dtype":"BF16","shape":[2],"data_offsets":[0,4,5]}}`,
		"duplicate":    `{"weight":{"dtype":"BF16","shape":[2],"data_offsets":[0,4]},"weight":{"dtype":"BF16","shape":[2],"data_offsets":[0,4]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.safetensors")
			raw := binary.LittleEndian.AppendUint64(nil, uint64(len(header)))
			raw = append(raw, header...)
			raw = append(raw, 0, 0, 0, 0)
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			weights, err := openTensorFile(path)
			if name != "valid" {
				if err == nil {
					weights.file.Close()
					t.Fatalf("accepted %s: %s", name, header)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer weights.file.Close()
			inspection, err := weights.inspect()
			if err != nil || inspection.Bytes != 4 || inspection.Tensors["BF16"] != 1 {
				t.Fatalf("got %+v, %v", inspection, err)
			}
		})
	}
}
