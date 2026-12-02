package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPinnedConversion(t *testing.T) {
	directory := t.TempDir()
	archive := filepath.Join(directory, "lens.pt")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for name, contents := range map[string]string{"lens/data.pkl": "fixture metadata", "lens/byteorder": "little", "lens/data/0": "12345678"} {
		member, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = member.Write([]byte(contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("fixture metadata"))
	contract := lensContract{hex.EncodeToString(digest[:]), 1, 2}
	destination := filepath.Join(directory, "lens.safetensors")
	if err = convert(archive, destination, contract); err != nil {
		t.Fatal(err)
	}
	output, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	size := binary.LittleEndian.Uint64(output[:8])
	var header map[string]tensor
	if err = json.Unmarshal(output[8:8+size], &header); err != nil {
		t.Fatal(err)
	}
	if string(output[8+size:]) != "12345678" || header["J.0"].Shape[0] != 2 {
		t.Fatal("storage changed")
	}
	if err = convert(archive, destination, contract); err == nil {
		t.Fatal("overwrote existing output")
	}
	contract.metadataHash = "different"
	if err = convert(archive, filepath.Join(directory, "bad.safetensors"), contract); err == nil {
		t.Fatal("accepted different pickle layout")
	}
}
