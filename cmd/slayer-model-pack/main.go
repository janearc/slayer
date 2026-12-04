// Command slayer-model-pack inspects and exports local MLX Safetensors.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

const weightsName = "weights.safetensors"

var build, built, who, sessions string

// main runs the native weight packaging CLI.
func main() {
	os.Exit(tool().Run(os.Args[1:], os.Stdout, os.Stderr))
}

// tool declares the inspection and conversion verbs.
func tool() *pzm.Tool {
	made := pzm.New("slayer-model-pack", "inspect and convert native model weights",
		pzm.Build(build), pzm.Built(built), pzm.Who(who), pzm.Sessions(sessions))
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("inspect", verb.NoShort, "inspect a Safetensors file",
		"inspect FILE\nReport checked tensor types and byte ranges.",
		"Example_inspect", reads, inspect)
	writes := verb.NewFacts(verb.WritesTo("one new model folder"),
		verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("mlx4", verb.NoShort, "pack affine 4-bit MLX weights",
		"mlx4 SOURCE OUTPUT\nExport a fused BF16 text model to a new MLX model folder.",
		"Example_mlx4", writes, quantize)
	return made
}

// inspect reports tensor storage and finite Float32 coefficients.
func inspect(call pzm.Call) error {
	args := call.Args()
	if len(args) != 1 {
		return fmt.Errorf("supply one Safetensors file")
	}
	input, err := openTensorFile(args[0])
	if err != nil {
		return err
	}
	defer input.file.Close()
	result, err := input.inspect()
	if err != nil {
		return err
	}
	return json.NewEncoder(call.Out()).Encode(result)
}

// quantize writes a fresh standalone affine 4-bit package.
func quantize(call pzm.Call) error {
	args := call.Args()
	if len(args) != 2 {
		return fmt.Errorf("supply the BF16 source and new MLX output folders")
	}
	count, err := packDirectory(args[0], args[1])
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(call.Out(), "Quantized %d matrices into %s\n", count, args[1])
	return err
}

// packDirectory writes metadata and publishes completed weights together.
func packDirectory(source, output string) (count int, err error) {
	input, err := openTensorFile(filepath.Join(source, weightsName))
	if err != nil {
		return 0, err
	}
	defer input.file.Close()
	if err := os.Mkdir(output, 0700); err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(output)
		}
	}()
	if err := carryModelFiles(source, output); err != nil {
		return 0, err
	}
	dest, err := os.CreateTemp(output, ".packing-weights-")
	if err != nil {
		return 0, err
	}
	count, err = packFile(input, dest)
	closeErr := dest.Close()
	if err != nil {
		return 0, err
	}
	if closeErr != nil {
		return 0, closeErr
	}
	return count, os.Rename(dest.Name(), filepath.Join(output, weightsName))
}

// carryModelFiles applies the native quantization config and copies the tokenizer.
func carryModelFiles(source, output string) error {
	raw, err := os.ReadFile(filepath.Join(source, "config.json"))
	if err != nil {
		return err
	}
	var config map[string]json.RawMessage
	if err := json.Unmarshal(raw, &config); err != nil {
		return err
	}
	if config == nil || config["quantization"] != nil || config["quantization_config"] != nil {
		return fmt.Errorf("source configuration must describe an unquantized model")
	}
	quantization := json.RawMessage(`{"bits":4,"group_size":64,"mode":"affine"}`)
	config["quantization"], config["quantization_config"] = quantization, quantization
	updated, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(output, "config.json"), append(updated, '\n'), 0600); err != nil {
		return err
	}
	required := []string{"LICENSE", "tokenizer.json", "tokenizer_config.json"}
	optional := []string{"chat_template.jinja", "generation_config.json", "merges.txt",
		"vocab.json", "added_tokens.json", "special_tokens_map.json"}
	for _, name := range required {
		if err := carryFile(source, output, name); err != nil {
			return err
		}
	}
	for _, name := range optional {
		if err := carryFile(source, output, name); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// carryFile copies one named model file to an unused path.
func carryFile(source, output, name string) error {
	input, err := os.Open(filepath.Join(source, name))
	if err != nil {
		return err
	}
	defer input.Close()
	dest, err := os.OpenFile(filepath.Join(output, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(dest, input)
	closeErr := dest.Close()
	if err != nil {
		return err
	}
	return closeErr
}
