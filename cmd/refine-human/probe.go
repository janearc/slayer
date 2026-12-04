package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

type probeRequest struct {
	Model   string           `json:"model"`
	Adapter *string          `json:"adapter"`
	Lens    string           `json:"lens"`
	Prompt  string           `json:"prompt"`
	Layers  []int            `json:"layers"`
	SkipMLP []int            `json:"skipMLP,omitempty"`
	Neurons []neuronAblation `json:"neurons,omitempty"`
}
type tokenScore struct {
	ID    int     `json:"id"`
	Text  string  `json:"text"`
	Logit float64 `json:"logit"`
}
type layerResult struct {
	Layer    int          `json:"layer"`
	Jacobian []tokenScore `json:"jacobian"`
	Direct   []tokenScore `json:"direct"`
}
type probeResponse struct {
	TokenCount        int              `json:"tokenCount"`
	ForwardDifference float64          `json:"forwardDifference"`
	Final             []tokenScore     `json:"final"`
	Layers            []layerResult    `json:"layers"`
	SkipMLP           []int            `json:"skipMLP,omitempty"`
	Neurons           []neuronAblation `json:"neurons,omitempty"`
}

// registerProbe registers the command that reads a lens on native model activations.
func registerProbe(tool *pzm.Tool) {
	tool.Verb("probe", verb.NoShort, "read a fitted lens on native Qwen activations",
		"probe --backend BINARY --base MODEL --lens SAFETENSORS --prompt FILE --out NEWFILE [--adapter ADAPTER]\nCompares the Jacobian and direct readouts at all 31 fitted layers, at the final input token. Requires the native backend's captured and ordinary forward passes to agree exactly.",
		"Example_probe", verb.NewFacts(verb.WritesTo("one new probe result"), verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.FullGPU), probe,
		pzm.Value("backend", verb.NoShort, "native MLX backend binary"), pzm.Value("base", verb.NoShort, "local Qwen3.5-4B directory"),
		pzm.Value("lens", verb.NoShort, "converted pinned lens"), pzm.Value("prompt", verb.NoShort, "formatted input prompt file"),
		pzm.Value("out", verb.NoShort, "new probe JSON file"), pzm.Value("adapter", verb.NoShort, "optional adapter directory"), pzm.Value("bypass", verb.NoShort, "optional typed bypass checkpoint JSON"))
}

// probe checks the requested model, lens and prompt before running the probe.
func probe(call pzm.Call) error {
	for _, key := range []string{"backend", "base", "lens", "prompt", "out"} {
		if !filepath.IsAbs(call.Value(key)) {
			return fmt.Errorf("--%s requires an absolute path", key)
		}
	}
	if _, err := os.Stat(call.Value("out")); !os.IsNotExist(err) {
		return fmt.Errorf("output must be new")
	}
	prompt, err := os.ReadFile(call.Value("prompt"))
	if err != nil {
		return err
	}
	request := probeRequest{Model: call.Value("base"), Lens: call.Value("lens"), Prompt: string(prompt), Layers: make([]int, 31)}
	for index := range request.Layers {
		request.Layers[index] = index
	}
	if path := call.Value("bypass"); path != "" {
		if !filepath.IsAbs(path) {
			return fmt.Errorf("--bypass requires an absolute path")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var variant ablationVariant
		if err = readJSON(data, &variant); err != nil {
			return err
		}
		check := ablationSpec{Variants: []ablationVariant{{Name: "control"}, variant}, Cases: []ablationCase{{ID: "probe", Prompt: string(prompt), MaxTokens: 1}}}
		if err = validateAblationSpec(check); err != nil {
			return err
		}
		request.SkipMLP = variant.SkipMLP
		request.Neurons = variant.Neurons
	}
	if call.Value("adapter") != "" {
		adapter := call.Value("adapter")
		if !filepath.IsAbs(adapter) {
			return fmt.Errorf("--adapter requires an absolute path")
		}
		request.Adapter = &adapter
	}
	input, err := json.Marshal(request)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, call.Value("backend"))
	command.Stdin = bytes.NewReader(input)
	command.Env = append(os.Environ(), "SWIFT_BACKTRACE=enable=no")
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("native probe: %w: %s", err, output)
	}
	var response probeResponse
	if err = readJSON(output, &response); err != nil {
		return fmt.Errorf("native response: %w: %s", err, output)
	}
	if err = validateProbeAgainst(request, response); err != nil {
		return err
	}
	file, err := os.OpenFile(call.Value("out"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		file.Close()
		return err
	}
	_, writeErr := file.Write(append(encoded, '\n'))
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

// validateProbe checks the shape and numerical invariants of a probe result.
func validateProbe(response probeResponse) error {
	if response.ForwardDifference != 0 || response.TokenCount < 1 || response.TokenCount > 1024 || len(response.Final) != 10 || len(response.Layers) != 31 {
		return fmt.Errorf("invalid native conformance result")
	}
	for index, layer := range response.Layers {
		if layer.Layer != index || len(layer.Jacobian) != 10 || len(layer.Direct) != 10 {
			return fmt.Errorf("incomplete native layer result")
		}
	}
	return nil
}

// validateProbeAgainst checks the returned result against the exact probe request.
func validateProbeAgainst(request probeRequest, response probeResponse) error {
	if err := validateProbe(response); err != nil {
		return err
	}
	if !slices.Equal(response.SkipMLP, request.SkipMLP) || !slices.Equal(response.Neurons, request.Neurons) {
		return fmt.Errorf("native probe bypass differs from request")
	}
	return nil
}
