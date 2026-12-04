package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

type ablationVariant struct {
	Name    string           `json:"name"`
	SkipMLP []int            `json:"skipMLP"`
	Neurons []neuronAblation `json:"neurons,omitempty"`
}
type neuronAblation struct {
	Layer int `json:"layer"`
	Index int `json:"index"`
}
type neuronAudit struct {
	Layer               int     `json:"layer"`
	NaturalMaximum      float64 `json:"naturalMaximum"`
	ZeroedMaximum       float64 `json:"zeroedMaximum"`
	ProtectedDifference float64 `json:"protectedDifference"`
}
type ablationCase struct {
	ID        string `json:"id"`
	Prompt    string `json:"prompt"`
	MaxTokens int    `json:"maxTokens"`
}
type ablationSpec struct {
	Variants   []ablationVariant `json:"variants"`
	Cases      []ablationCase    `json:"cases"`
	CacheBytes *int64            `json:"cacheBytes,omitempty"`
}
type ablationRequest struct {
	Model   string `json:"model"`
	Adapter string `json:"adapter"`
	ablationSpec
}
type ablationRecord struct {
	Variant             string           `json:"variant"`
	CaseID              string           `json:"caseID"`
	InputTokens         int              `json:"inputTokens"`
	Tokens              []int            `json:"tokens"`
	Text                string           `json:"text"`
	Terminated          bool             `json:"terminated"`
	PrefillMilliseconds float64          `json:"prefillMilliseconds"`
	DecodeMilliseconds  float64          `json:"decodeMilliseconds"`
	ActiveMemoryBytes   int64            `json:"activeMemoryBytes,omitempty"`
	CacheMemoryBytes    int64            `json:"cacheMemoryBytes,omitempty"`
	PeakMemoryBytes     int64            `json:"peakMemoryBytes,omitempty"`
	SkipMLP             []int            `json:"skipMLP,omitempty"`
	Neurons             []neuronAblation `json:"neurons,omitempty"`
	NeuronAudit         []neuronAudit    `json:"neuronAudit,omitempty"`
}

// registerAblation registers the command for comparing native model ablations.
func registerAblation(tool *pzm.Tool) {
	tool.Verb("ablate", verb.NoShort, "compare checkpointed feed-forward bypasses",
		"ablate --backend BINARY --base MODEL --adapter ADAPTER --spec JSON --out NEWDIRECTORY [--status FILE]\nRun the manifest's control and bypass variants with fresh caches. Shared weights stay unchanged. Record warm inference timing, tokens and completions for independent scoring.",
		"Example_ablate", verb.NewFacts(verb.WritesTo("a new experiment directory and optional status file"), verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.FullGPU), ablate,
		pzm.Value("backend", verb.NoShort, "native ablation backend"), pzm.Value("base", verb.NoShort, "Qwen3.5-4B directory"),
		pzm.Value("adapter", verb.NoShort, "frozen adapter"), pzm.Value("spec", verb.NoShort, "typed experiment manifest"),
		pzm.Value("out", verb.NoShort, "new output directory"), pzm.Value("status", verb.NoShort, "optional shared progress JSON"))
}

// validateAblationSpec checks the requested ablation limits and selected model interventions.
func validateAblationSpec(spec ablationSpec) error {
	if spec.CacheBytes != nil && (*spec.CacheBytes < 0 || *spec.CacheBytes > 2<<30) {
		return fmt.Errorf("cacheBytes must be between zero and 2 GiB")
	}
	if len(spec.Variants) < 1 || len(spec.Variants) > 40 || len(spec.Cases) < 1 || len(spec.Cases) > 256 {
		return fmt.Errorf("require 1..40 variants and 1..256 cases")
	}
	if spec.Variants[0].Name != "control" || len(spec.Variants[0].SkipMLP) != 0 || len(spec.Variants[0].Neurons) != 0 {
		return fmt.Errorf("first variant must be the unchanged control")
	}
	names := map[string]bool{}
	for _, variant := range spec.Variants {
		if variant.Name == "" || names[variant.Name] {
			return fmt.Errorf("variant names must be nonempty and unique")
		}
		names[variant.Name] = true
		layers := map[int]bool{}
		for _, layer := range variant.SkipMLP {
			if layer < 0 || layer >= 32 || layers[layer] {
				return fmt.Errorf("invalid or duplicate bypass layer")
			}
			layers[layer] = true
		}
		if len(variant.Neurons) > 128 {
			return fmt.Errorf("at most 128 individual neurons per variant")
		}
		seen := map[neuronAblation]bool{}
		for _, unit := range variant.Neurons {
			if unit.Layer < 0 || unit.Layer >= 32 || unit.Index < 0 || unit.Index >= 9216 || seen[unit] || layers[unit.Layer] {
				return fmt.Errorf("invalid, duplicate or shadowed neuron ablation")
			}
			seen[unit] = true
		}
	}
	ids := map[string]bool{}
	for _, item := range spec.Cases {
		if item.ID == "" || ids[item.ID] || item.Prompt == "" || len(item.Prompt) > 65536 || item.MaxTokens < 1 || item.MaxTokens > 192 {
			return fmt.Errorf("invalid or duplicate case")
		}
		ids[item.ID] = true
	}
	return nil
}

// validateAblationRecord checks one response against its expected trial and resource limits.
func validateAblationRecord(record ablationRecord, spec ablationSpec, index int) error {
	if record.ActiveMemoryBytes < 0 || record.CacheMemoryBytes < 0 || record.PeakMemoryBytes < 0 {
		return fmt.Errorf("invalid memory accounting")
	}
	if index < 0 || index >= len(spec.Variants)*len(spec.Cases) {
		return fmt.Errorf("unexpected extra result")
	}
	want := spec.Cases[index%len(spec.Cases)]
	variant := spec.Variants[index/len(spec.Cases)]
	if !slices.Equal(record.SkipMLP, variant.SkipMLP) || !slices.Equal(record.Neurons, variant.Neurons) {
		return fmt.Errorf("native intervention differs from manifest")
	}
	if err := validateNeuronAudit(record.NeuronAudit, variant.Neurons); err != nil {
		return err
	}
	if record.Variant != spec.Variants[index/len(spec.Cases)].Name || record.CaseID != want.ID {
		return fmt.Errorf("case ordering or identity mismatch")
	}
	if record.InputTokens < 1 || record.InputTokens > 1024 || len(record.Tokens) > want.MaxTokens || (!record.Terminated && len(record.Tokens) != want.MaxTokens) {
		return fmt.Errorf("invalid token bounds or termination")
	}
	for _, token := range record.Tokens {
		if token < 0 || token >= 248320 {
			return fmt.Errorf("invalid vocabulary token")
		}
	}
	for _, duration := range []float64{record.PrefillMilliseconds, record.DecodeMilliseconds} {
		if math.IsNaN(duration) || math.IsInf(duration, 0) || duration < 0 {
			return fmt.Errorf("invalid timing")
		}
	}
	return nil
}

// validateNeuronAudit checks audit rows against the requested layers and neuron indices.
func validateNeuronAudit(audits []neuronAudit, units []neuronAblation) error {
	layers := map[int]bool{}
	for _, unit := range units {
		layers[unit.Layer] = true
	}
	if len(audits) != len(layers) {
		return fmt.Errorf("missing native neuron audit")
	}
	for _, audit := range audits {
		if !layers[audit.Layer] || audit.ZeroedMaximum != 0 || audit.ProtectedDifference != 0 || math.IsNaN(audit.NaturalMaximum) || math.IsInf(audit.NaturalMaximum, 0) || audit.NaturalMaximum < 0 {
			return fmt.Errorf("neuron ablation changed protected channels or failed to zero targets")
		}
		delete(layers, audit.Layer)
	}
	return nil
}

// ablate validates command inputs and launches the selected ablation backend.
func ablate(call pzm.Call) error {
	for _, key := range []string{"backend", "base", "adapter", "spec", "out"} {
		if !filepath.IsAbs(call.Value(key)) {
			return fmt.Errorf("--%s requires an absolute path", key)
		}
	}
	if value := call.Value("status"); value != "" && !filepath.IsAbs(value) {
		return fmt.Errorf("--status requires an absolute path")
	}
	data, err := os.ReadFile(call.Value("spec"))
	if err != nil {
		return err
	}
	var spec ablationSpec
	if err = readJSON(data, &spec); err != nil {
		return err
	}
	if err = validateAblationSpec(spec); err != nil {
		return err
	}
	request := ablationRequest{Model: call.Value("base"), Adapter: call.Value("adapter"), ablationSpec: spec}
	if err = os.Mkdir(call.Value("out"), 0700); err != nil {
		return err
	}
	if err = saveAblationInputs(call, request); err != nil {
		return err
	}
	return streamAblation(call, request)
}

// saveAblationInputs records input hashes for reproducible ablation runs.
func saveAblationInputs(call pzm.Call, request ablationRequest) error {
	hashes := map[string]string{}
	for _, filename := range []string{call.Value("backend"), call.Value("spec"), filepath.Join(request.Model, "config.json"), filepath.Join(request.Adapter, "adapters.safetensors")} {
		content, err := os.ReadFile(filename)
		if err != nil {
			return err
		}
		hashes[filename] = fmt.Sprintf("%x", sha256.Sum256(content))
	}
	return writeJSON(filepath.Join(call.Value("out"), "inputs.json"), map[string]any{"request": request, "hashes": hashes, "runner_build": build})
}

// ablationProgress writes completed and total trial counts to the optional progress file.
func ablationProgress(path string, done, total int) error {
	if path == "" {
		return nil
	}
	value := map[string]any{"name": "Qwen contrastive ablation", "phase": "eval", "done": done, "total": total, "updated_at": time.Now().Unix()}
	temporary := path + ".ablation.tmp"
	if err := writeJSON(temporary, value); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// streamAblation submits a request and validates the backend’s streamed trial responses.
func streamAblation(call pzm.Call, request ablationRequest) error {
	input, err := json.Marshal(request)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	command := exec.CommandContext(ctx, call.Value("backend"))
	command.Stdin = bytes.NewReader(input)
	command.Env = append(os.Environ(), "SWIFT_BACKTRACE=enable=no")
	stderr, err := os.Create(filepath.Join(call.Value("out"), "backend.log"))
	if err != nil {
		return err
	}
	defer stderr.Close()
	command.Stderr = stderr
	output, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	file, err := os.Create(filepath.Join(call.Value("out"), "results.jsonl"))
	if err != nil {
		return err
	}
	defer file.Close()
	total := len(request.Variants) * len(request.Cases)
	if err = ablationProgress(call.Value("status"), 0, total); err != nil {
		return err
	}
	if err = command.Start(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(output)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	completed := 0
	for scanner.Scan() {
		var record ablationRecord
		if err = readJSON(scanner.Bytes(), &record); err == nil {
			err = validateAblationRecord(record, request.ablationSpec, completed)
		}
		if err == nil {
			err = json.NewEncoder(file).Encode(record)
		}
		if err == nil {
			completed++
			err = ablationProgress(call.Value("status"), completed, total)
		}
		if err != nil {
			cancel()
			command.Wait()
			return err
		}
	}
	if err = scanner.Err(); err != nil {
		cancel()
		command.Wait()
		return err
	}
	if err = command.Wait(); err != nil {
		return fmt.Errorf("native ablation: %w; see backend.log", err)
	}
	if completed != total {
		return fmt.Errorf("incomplete run: %d of %d", completed, total)
	}
	return writeJSON(filepath.Join(call.Value("out"), "completed.json"), map[string]any{"completed": completed, "total": total})
}
