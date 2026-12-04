// Command convert-jlens repackages one pinned Jacobian lens without executing pickle.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

var build, built, who, sessions string

type lensContract struct {
	metadataHash  string
	layers, width int
}
type tensor struct {
	Dtype   string `json:"dtype"`
	Shape   []int  `json:"shape"`
	Offsets []int  `json:"data_offsets"`
}

// main registers and runs the pinned lens conversion command.
func main() {
	tool := pzm.New("convert-jlens", "convert the pinned Qwen3.5-4B lens into Safetensors", pzm.Build(build), pzm.Built(built), pzm.Who(who), pzm.Sessions(sessions))
	tool.Verb("convert", verb.NoShort, "repackage known tensor storages",
		"convert ARCHIVE OUTPUT\nChecks the exact published pickle metadata digest, then copies the 31 contiguous FP16 Jacobian matrices into a new Safetensors file. Refuses existing outputs and different layouts. No pickle operation is executed.",
		"Example_convert", verb.NewFacts(verb.WritesTo("one new Safetensors file"), verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light),
		func(call pzm.Call) error {
			args := call.Args()
			if len(args) != 2 {
				return fmt.Errorf("supply ARCHIVE OUTPUT")
			}
			contract := lensContract{"4e5f9b53f8018fc614e46bbaa3811616416c8e0b7a8cb40b96f46650ba9d653d", 31, 2560}
			return convert(args[0], args[1], contract)
		})
	os.Exit(tool.Run(os.Args[1:], os.Stdout, os.Stderr))
}

// convert validates the source archive and writes the contracted Safetensors representation.
func convert(source, destination string, contract lensContract) error {
	archive, err := zip.OpenReader(source)
	if err != nil {
		return err
	}
	defer archive.Close()
	files := map[string]*zip.File{}
	prefix := ""
	for _, file := range archive.File {
		if _, duplicate := files[file.Name]; duplicate {
			return fmt.Errorf("duplicate archive member")
		}
		files[file.Name] = file
		if strings.HasSuffix(file.Name, "/data.pkl") {
			if prefix != "" {
				return fmt.Errorf("multiple metadata files")
			}
			prefix = strings.TrimSuffix(file.Name, "data.pkl")
		}
	}
	if prefix == "" {
		return fmt.Errorf("missing metadata")
	}
	metadata, err := readMember(files[prefix+"data.pkl"], 1<<20)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(metadata)
	if hex.EncodeToString(sum[:]) != contract.metadataHash {
		return fmt.Errorf("unsupported pickle layout")
	}
	order, err := readMember(files[prefix+"byteorder"], 16)
	if err != nil || string(order) != "little" {
		return fmt.Errorf("expected little endian storage")
	}
	size := contract.width * contract.width * 2
	header := map[string]tensor{}
	for index := 0; index < contract.layers; index++ {
		name := fmt.Sprintf("%sdata/%d", prefix, index)
		file := files[name]
		if file == nil || file.UncompressedSize64 != uint64(size) {
			return fmt.Errorf("invalid storage %d", index)
		}
		header[fmt.Sprintf("J.%d", index)] = tensor{"F16", []int{contract.width, contract.width}, []int{index * size, (index + 1) * size}}
	}
	encoded, err := json.Marshal(header)
	if err != nil {
		return err
	}
	encoded = append(encoded, []byte(strings.Repeat(" ", (8-len(encoded)%8)%8))...)
	output, err := os.CreateTemp(filepath.Dir(destination), ".lens-conversion-")
	if err != nil {
		return err
	}
	defer os.Remove(output.Name())
	defer output.Close()
	if err = binary.Write(output, binary.LittleEndian, uint64(len(encoded))); err != nil {
		return err
	}
	if _, err = output.Write(encoded); err != nil {
		return err
	}
	for index := 0; index < contract.layers; index++ {
		file := files[fmt.Sprintf("%sdata/%d", prefix, index)]
		member, openErr := file.Open()
		if openErr != nil {
			return openErr
		}
		count, copyErr := io.Copy(output, io.LimitReader(member, int64(size)+1))
		closeErr := member.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if count != int64(size) {
			return fmt.Errorf("storage length mismatch")
		}
	}
	if err = output.Close(); err != nil {
		return err
	}
	// Linking provides an atomic refusal if a destination already exists.
	return os.Link(output.Name(), destination)
}

// readMember reads an archive member within the declared size limit.
func readMember(file *zip.File, limit int64) ([]byte, error) {
	if file == nil || file.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("invalid archive member")
	}
	member, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer member.Close()
	content, err := io.ReadAll(io.LimitReader(member, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > limit {
		return nil, fmt.Errorf("archive member too large")
	}
	return content, nil
}
