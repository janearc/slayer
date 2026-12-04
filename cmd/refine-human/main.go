// Command refine-human records bounded editor and repair attempts on adult scenes.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"gopkg.in/yaml.v3"
)

var build, built, who, sessions string

type turn struct {
	Request   string   `json:"request"`
	Field     string   `json:"field"`
	Direction float64  `json:"direction"`
	Target    *float64 `json:"target,omitempty"`
}
type workload struct {
	Turns []turn `json:"turns"`
}
type attempt struct {
	Turn                   int                `json:"turn"`
	Role                   string             `json:"role"`
	Request                string             `json:"request"`
	Source                 map[string]float64 `json:"source"`
	Raw                    string             `json:"raw"`
	Patch                  map[string]float64 `json:"patch,omitempty"`
	Failure                string             `json:"failure,omitempty"`
	Accepted               bool               `json:"accepted"`
	Visual                 string             `json:"visual"`
	Prompt                 string             `json:"prompt"`
	InferenceMilliseconds  int64              `json:"inference_milliseconds"`
	AssessmentMilliseconds int64              `json:"assessment_milliseconds"`
}
type runner struct {
	tool, base, adapter, slayer, out string
	reasonedRepair                   bool
	percentageRule                   bool
	actions                          bool
}

var fields = map[string]string{"shoulder_breadth_ratio": "shoulder-breadth", "hip_breadth_ratio": "hip-breadth"}
var bounds = map[string][2]float64{"shoulder_breadth_ratio": {0.91, 1.10}, "hip_breadth_ratio": {0.94, 1.12}}

// main registers the edit, probe and ablation commands for the human controls tool.
func main() {
	tool := pzm.New("refine-human", "verify and repair local human scene edits", pzm.Build(build), pzm.Built(built), pzm.Who(who), pzm.Sessions(sessions))
	tool.Verb("run", verb.NoShort, "record one edit sequence from stdin",
		"Read a JSON workload with turns containing request, field, direction, and optional target. Write to a new output directory. Each turn permits one shoulder or hip edit and one feedback repair.",
		"Example_run", verb.NewFacts(verb.WritesTo("the new output directory"), verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.FullGPU), run,
		pzm.Value("tool", verb.NoShort, "local llm-tool binary"), pzm.Value("base", verb.NoShort, "base checkpoint directory"),
		pzm.Value("adapter", verb.NoShort, "frozen adapter directory"), pzm.Value("scene", verb.NoShort, "source scene"),
		pzm.Value("slayer", verb.NoShort, "Slayer binary"), pzm.Value("out", verb.NoShort, "new output directory"), pzm.Switch("reasoned-repair", verb.NoShort, "allow up to 1024 tokens for repair reasoning"), pzm.Switch("percentage-rule", verb.NoShort, "explain how percentages act on stored ratios"), pzm.Switch("actions", verb.NoShort, "use the field/op/value relative edit protocol"))
	registerProbe(tool)
	registerAblation(tool)
	os.Exit(tool.Run(os.Args[1:], os.Stdout, os.Stderr))
}

// readJSON decodes one JSON value with strict field handling.
func readJSON(data []byte, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON value")
	}
	return nil
}

// verify checks a predicted patch against the requested edit and source controls.
func verify(raw string, asked turn, source map[string]float64) (map[string]float64, error) {
	patch, err := decodePatch(raw)
	if err != nil {
		return nil, err
	}
	if len(patch) != 1 {
		return nil, fmt.Errorf("emit only %s", asked.Field)
	}
	value, exists := patch[asked.Field]
	if !exists {
		return nil, fmt.Errorf("missing requested field %s", asked.Field)
	}
	limits, exists := bounds[asked.Field]
	if !exists || value < limits[0] || value > limits[1] {
		return nil, fmt.Errorf("value outside supported bounds")
	}
	if asked.Target != nil && value != *asked.Target {
		return nil, fmt.Errorf("requested exact value was omitted or changed")
	}
	if asked.Target == nil && (value-source[asked.Field])*asked.Direction <= 0 {
		return nil, fmt.Errorf("requested direction was not satisfied")
	}
	return patch, nil
}

// writeJSON encodes a result with consistent indentation and a trailing newline.
func writeJSON(name string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(name, append(data, '\n'), 0600)
}

// execute runs a backend command with a bounded execution time.
func execute(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, name, args...)
	command.Env = append(os.Environ(), "GOMAXPROCS=2", "SLAYER_CPU_WORKERS=2")
	output, err := command.CombinedOutput()
	return string(output), err
}

// predict writes model input and captures the prediction for one edit attempt.
func (run runner) predict(prompt, stem string, reasoning bool) (string, error) {
	filename := filepath.Join(run.out, stem+".prompt.txt")
	if err := os.WriteFile(filename, []byte(prompt), 0600); err != nil {
		return "", err
	}
	budget := "192"
	if reasoning {
		budget = "1024"
	}
	raw, err := execute(run.tool, "lora", "eval", "--model", run.base, "--adapter", run.adapter, "--prompt", "@"+filename, "--temperature", "0", "--seed", "0", "--max-tokens", budget, "--quiet")
	if saveErr := os.WriteFile(filepath.Join(run.out, stem+".raw.txt"), []byte(raw), 0600); saveErr != nil {
		return "", saveErr
	}
	if err != nil {
		return "", fmt.Errorf("inference: %w", err)
	}
	position := strings.Index(raw, "Trainable parameters:")
	if position < 0 {
		return "", fmt.Errorf("missing llm-tool output marker")
	}
	tail := raw[position:]
	newline := strings.IndexByte(tail, '\n')
	if newline < 0 {
		return "", fmt.Errorf("truncated llm-tool output")
	}
	return finalReply(tail[newline+1:], reasoning)
}

// promptFor builds the model prompt from current controls, the request and feedback.
func promptFor(source map[string]float64, request, feedback string) string {
	controls, _ := json.Marshal(source)
	limits, _ := json.Marshal(bounds)
	return "<|im_start|>system\nEdit adult human dimensions as one JSON object. Allowed fields are shoulder_breadth_ratio and hip_breadth_ratio. Return only changed fields as absolute factors relative to the reference. Preserve all other scene state. Current controls and supported bounds are supplied. Choose the magnitude for qualitative requests.\n<|im_end|>\n<|im_start|>user\nCurrent controls: " + string(controls) + "\nBounds: " + string(limits) + "\nRequest: " + request + feedback + "<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n"
}

// human locates the human controls mapping in a checked scene.
func human(scene map[string]any) map[string]any {
	return scene["scene"].(map[string]any)["recipes"].(map[string]any)["specimen"].(map[string]any)["human"].(map[string]any)
}

// clone copies the scene mapping before applying edits.
func clone(scene map[string]any) map[string]any {
	data, _ := json.Marshal(scene)
	var copied map[string]any
	_ = json.Unmarshal(data, &copied)
	return copied
}

// assess writes and checks the proposed scene with the Slayer executable.
func (run runner) assess(scene map[string]any, stem string) error {
	name := filepath.Join(run.out, stem+".set.yaml")
	data, err := yaml.Marshal(scene)
	if err != nil {
		return err
	}
	if err = os.WriteFile(name, data, 0600); err != nil {
		return err
	}
	for _, view := range []string{"front", "three-quarter"} {
		job := map[string]any{"$schema": "https://github.com/janearc/slayer/schemas/job-v1.json", "scene": map[string]string{"set": name}, "camera": map[string]string{"name": view}, "film": map[string]any{"width": 480, "height": 640, "rays": 1, "wide": 31, "exposure": 1}, "renderer": "cpu"}
		jobPath := filepath.Join(run.out, stem+"-"+view+".yaml")
		if err = writeJSON(jobPath, job); err != nil {
			return err
		}
		output, assessErr := execute(run.slayer, "assess", jobPath)
		if err = os.WriteFile(jobPath+".assess.log", []byte(output), 0600); err != nil {
			return err
		}
		if assessErr != nil {
			return fmt.Errorf("slayer assess %s: %s", view, output)
		}
	}
	return nil
}

// edit runs an edit attempt and uses validation feedback for a bounded retry.
func (run runner) edit(scene map[string]any, asked turn, index int) (map[string]any, []attempt, error) {
	source := map[string]float64{}
	proportions := human(scene)["proportions"].(map[string]any)
	for key, path := range fields {
		source[key] = proportions[path].(float64)
	}
	feedback := ""
	records := []attempt{}
	for _, role := range []string{"editor", "repairer"} {
		stem := fmt.Sprintf("turn-%02d-%s", index, role)
		prompt := promptFor(source, asked.Request, feedback)
		if run.actions {
			begin := strings.Index(prompt, "\n") + 1
			end := strings.Index(prompt, "<|im_end|>")
			prompt = prompt[:begin] + actionInstruction + "\n" + prompt[end:]
		}
		if run.percentageRule {
			prompt = strings.Replace(prompt, "Current controls:", percentageRule+"\nCurrent controls:", 1)
		}
		reasoning := role == "repairer" && run.reasonedRepair
		if reasoning {
			prompt = strings.TrimSuffix(prompt, "<think>\n\n</think>\n\n") + "<think>\n"
		}
		inferenceStarted := time.Now()
		raw, err := run.predict(prompt, stem, reasoning)
		inferenceMilliseconds := time.Since(inferenceStarted).Milliseconds()
		if err != nil && !errors.Is(err, errUnfinishedReasoning) {
			return nil, records, err
		}
		resolved := raw
		var resolutionErr error
		if run.actions {
			patch, actionErr := resolveAction(raw, source)
			resolutionErr = actionErr
			if actionErr == nil {
				encoded, _ := json.Marshal(patch)
				resolved = string(encoded)
			}
		}
		patch, failure := verify(resolved, asked, source)
		if resolutionErr != nil {
			failure = resolutionErr
		}
		if errors.Is(err, errUnfinishedReasoning) {
			failure = err
		}
		next := clone(scene)
		var assessmentMilliseconds int64
		if failure == nil {
			human(next)["proportions"].(map[string]any)[fields[asked.Field]] = patch[asked.Field]
			restored := clone(next)
			human(restored)["proportions"].(map[string]any)[fields[asked.Field]] = source[asked.Field]
			if !reflect.DeepEqual(restored, scene) {
				return nil, records, fmt.Errorf("protected state changed")
			}
			assessmentStarted := time.Now()
			failure = run.assess(next, stem)
			assessmentMilliseconds = time.Since(assessmentStarted).Milliseconds()
		}
		record := attempt{Turn: index, Role: role, Request: asked.Request, Source: source, Raw: raw, Patch: patch, Accepted: failure == nil, Visual: "pending", Prompt: prompt}
		record.InferenceMilliseconds = inferenceMilliseconds
		record.AssessmentMilliseconds = assessmentMilliseconds
		if failure != nil {
			record.Failure = failure.Error()
		}
		records = append(records, record)
		if err = writeJSON(filepath.Join(run.out, stem+".json"), record); err != nil {
			return nil, records, err
		}
		if failure == nil {
			return next, records, nil
		}
		feedback = "\nPrevious failed patch: " + raw + "\nVerifier feedback: " + failure.Error() + "\nRepair the patch using the original controls."
	}
	return nil, records, nil
}

// run parses refinement settings and runs the requested scene edits.
func run(call pzm.Call) error {
	for _, key := range []string{"tool", "base", "adapter", "scene", "slayer", "out"} {
		if !filepath.IsAbs(call.Value(key)) {
			return fmt.Errorf("--%s requires an absolute path", key)
		}
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	if err != nil {
		return err
	}
	var workload workload
	if err = readJSON(data, &workload); err != nil {
		return err
	}
	if len(workload.Turns) == 0 {
		return fmt.Errorf("empty sequence")
	}
	for _, asked := range workload.Turns {
		if _, ok := fields[asked.Field]; !ok || asked.Request == "" || (asked.Target == nil && asked.Direction != 1 && asked.Direction != -1) {
			return fmt.Errorf("invalid turn contract")
		}
	}
	run := runner{call.Value("tool"), call.Value("base"), call.Value("adapter"), call.Value("slayer"), call.Value("out"), call.On("reasoned-repair"), call.On("percentage-rule"), call.On("actions")}
	if err = os.Mkdir(run.out, 0700); err != nil {
		return err
	}
	input, err := os.ReadFile(call.Value("scene"))
	if err != nil {
		return err
	}
	var scene map[string]any
	if err = yaml.Unmarshal(input, &scene); err != nil {
		return err
	}
	scene = clone(scene)
	// Check the expected trusted fixture shape before generating any model output.
	if err = checkScene(scene); err != nil {
		return err
	}
	if err = run.assess(scene, "initial"); err != nil {
		return err
	}
	hashes := map[string]string{}
	for _, filename := range []string{call.Value("scene"), run.tool, run.slayer, filepath.Join(run.adapter, "adapters.safetensors"), filepath.Join(run.base, "config.json")} {
		content, readErr := os.ReadFile(filename)
		if readErr != nil {
			return readErr
		}
		hashes[filename] = fmt.Sprintf("%x", sha256.Sum256(content))
	}
	if err = writeJSON(filepath.Join(run.out, "inputs.json"), map[string]any{"hashes": hashes, "workload": workload, "base": run.base, "adapter": run.adapter}); err != nil {
		return err
	}
	records := []attempt{}
	completed := 0
	for index, asked := range workload.Turns {
		next, attempts, editErr := run.edit(scene, asked, index+1)
		records = append(records, attempts...)
		if editErr != nil {
			return editErr
		}
		if next == nil {
			break
		}
		scene = next
		completed++
	}
	return writeJSON(filepath.Join(run.out, "result.json"), map[string]any{"completed": completed, "total": len(workload.Turns), "attempts": records, "visual": "pending"})
}

// checkScene checks the source structure before direct access to its controls.
func checkScene(scene map[string]any) (err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("expected specimen human proportions in source scene")
		}
	}()
	proportions := human(scene)["proportions"].(map[string]any)
	for key, path := range fields {
		value := proportions[path].(float64)
		limits := bounds[key]
		if value < limits[0] || value > limits[1] {
			return fmt.Errorf("initial %s outside pilot bounds", key)
		}
	}
	return nil
}

// finalReply requires completed reasoning before exposing a patch to verification.
func finalReply(raw string, reasoning bool) (string, error) {
	if !reasoning {
		return strings.TrimSpace(raw), nil
	}
	_, reply, complete := strings.Cut(raw, "</think>")
	if !complete {
		return "", errUnfinishedReasoning
	}
	return strings.TrimSpace(reply), nil
}

var errUnfinishedReasoning = errors.New("repair exhausted its budget before a final answer")

const percentageRule = "A stored breadth ratio equals dimension divided by a fixed reference dimension. For an increase of p percent, return new_ratio = current_ratio * (1 + p/100). For a decrease use current_ratio * (1 - p/100). Carry the full precision through the calculation. Output the new stored ratio."
