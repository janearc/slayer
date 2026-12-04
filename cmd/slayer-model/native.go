package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/janearc/slayer/rash/contract"
	"github.com/janearc/slayer/rash/contract/bodyratio"
	"github.com/janearc/slayer/rash/contract/camerafilm"
)

const (
	tokenLimit     = 96
	nativeCase     = "rash"
	streamDeadline = 300
	streamCache    = 512 << 20
	outputLimit    = 64 << 10
)

type streamSetup struct {
	Model      string `json:"model"`
	Adapter    string `json:"adapter"`
	Head       string `json:"head"`
	HeadSHA    string `json:"headSHA256"`
	CacheBytes int    `json:"cacheBytes"`
	MaxCases   int    `json:"maxCases"`
	Deadline   int    `json:"deadlineSeconds"`
}

type streamCase struct {
	ID        string `json:"caseID"`
	Prompt    string `json:"prompt"`
	MaxTokens int    `json:"maxTokens"`
}

type streamReady struct {
	Event    string `json:"event"`
	HeadSHA  string `json:"headSHA256"`
	MaxCases int    `json:"maxCases"`
}

type streamReply struct {
	ID        string `json:"caseID"`
	Variant   string `json:"variant"`
	HeadSHA   string `json:"headSHA256"`
	Completed bool   `json:"completed"`
	Text      string `json:"text"`
	Kind      string `json:"completionKind"`
	Tokens    []int  `json:"tokens"`
	Generated []int  `json:"modelGeneratedTokens"`
	Routed    *bool  `json:"routedToNoop"`
}

type streamFinish struct {
	Event   string `json:"event"`
	Records int    `json:"records"`
	Reason  string `json:"reason"`
}

// cameraResult removes the pinned runtime preamble and parses the action.
func cameraResult(raw []byte) ([]byte, error) {
	payload, err := generatedPayload(raw)
	if err != nil {
		return nil, err
	}
	return actionJSON(camerafilm.Editor{}.Parse(payload, nil))
}

// generatedPayload returns the text after the patched runtime preamble.
func generatedPayload(raw []byte) ([]byte, error) {
	const preamble = "\nTrainable parameters: "
	_, parameterLine, found := bytes.Cut(raw, []byte(preamble))
	_, payload, terminated := bytes.Cut(parameterLine, []byte("\n"))
	if !found || !terminated {
		return nil, fmt.Errorf("missing llm-tool parameter preamble")
	}
	return payload, nil
}

// bodyResult checks the readout identity and native completion evidence.
func bodyResult(raw []byte, expectedHead string, state *contract.State) ([]byte, error) {
	lines := bytes.Split(bytes.TrimSpace(raw), []byte("\n"))
	if len(lines) != 3 {
		return nil, fmt.Errorf("expected three bounded-stream events")
	}
	var ready streamReady
	var reply streamReply
	var finish streamFinish
	if json.Unmarshal(lines[0], &ready) != nil || json.Unmarshal(lines[1], &reply) != nil ||
		json.Unmarshal(lines[2], &finish) != nil {
		return nil, fmt.Errorf("malformed bounded-stream event")
	}
	if ready.Event != "ready" || ready.HeadSHA != expectedHead || ready.MaxCases != 1 ||
		finish != (streamFinish{Event: "finished", Records: 1, Reason: "case-limit"}) {
		return nil, fmt.Errorf("bounded-stream identity or case limit changed")
	}
	if reply.ID != nativeCase || reply.Variant != "operator" || reply.HeadSHA != expectedHead ||
		!reply.Completed || reply.Routed == nil || !reply.validCompletion() {
		return nil, fmt.Errorf("native record did not carry a complete identified generation")
	}
	return actionJSON(bodyratio.NewEditor().Parse([]byte(reply.Text), state))
}

// actionJSON returns the wire form of a successfully parsed action.
func actionJSON(action contract.Action, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	return action.JSON(), nil
}

// validCompletion checks EOS or a readout decline against its token record.
func (reply streamReply) validCompletion() bool {
	if *reply.Routed {
		return reply.Kind == "task-head-noop" && reply.Text == "{}" &&
			reply.Generated != nil && len(reply.Generated) == 0 && len(reply.Tokens) > 0
	}
	return reply.Kind == "model-eos" && len(reply.Generated) > 0 &&
		len(reply.Generated) < tokenLimit && slices.Equal(reply.Generated, reply.Tokens)
}

// runCamera gives llm-tool a private raw prompt file.
func (config options) runCamera(ctx context.Context, request requestInput) ([]byte, error) {
	prompt, err := cameraPrompt(request)
	if err != nil {
		return nil, err
	}
	stdout, err := config.generate(ctx, prompt)
	if err != nil {
		return nil, err
	}
	return cameraResult(stdout)
}

// generate submits a raw Qwen prompt with an optional LoRA adapter.
func (config options) generate(ctx context.Context, prompt string) ([]byte, error) {
	staging, err := os.MkdirTemp("", "slayer-model-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(staging)
	promptPath := filepath.Join(staging, "prompt.txt")
	if err := os.WriteFile(promptPath, []byte(prompt), 0600); err != nil {
		return nil, err
	}
	adapter := config.adapter
	if adapter == "" {
		adapter = filepath.Join(staging, "no-adapter")
	}
	args := []string{"lora", "eval", "--model", config.model, "--adapter", adapter,
		"--prompt", "@" + promptPath, "--temperature", "0", "--max-tokens", "96", "--quiet"}
	return config.invoke(ctx, nil, args)
}

// runBody gives bounded-stream its setup and one case.
func (config options) runBody(ctx context.Context, request requestInput) ([]byte, error) {
	instruction, err := os.ReadFile(config.instruction)
	if err != nil {
		return nil, err
	}
	if len(instruction) > requestLimit || strings.TrimSpace(string(instruction)) == "" {
		return nil, fmt.Errorf("body-ratio instruction is empty or too large")
	}
	prompt, err := bodyPrompt(request, string(instruction))
	if err != nil {
		return nil, err
	}
	var input bytes.Buffer
	setup := streamSetup{Model: config.model, Adapter: config.adapter, Head: config.head,
		HeadSHA: config.headSHA, CacheBytes: streamCache, MaxCases: 1, Deadline: streamDeadline}
	if err := json.MarshalWrite(&input, setup); err != nil {
		return nil, err
	}
	input.WriteByte('\n')
	if err := json.MarshalWrite(&input, streamCase{ID: nativeCase, Prompt: prompt, MaxTokens: tokenLimit}); err != nil {
		return nil, err
	}
	input.WriteByte('\n')
	stdout, err := config.invoke(ctx, &input, nil)
	if err != nil {
		return nil, err
	}
	state, err := contract.NewState(request.Source)
	if err != nil {
		return nil, err
	}
	return bodyResult(stdout, config.headSHA, state)
}

type limitedOutput struct{ buffer bytes.Buffer }

// Write retains a bounded record of native output.
func (output *limitedOutput) Write(data []byte) (int, error) {
	if len(data) > outputLimit-output.buffer.Len() {
		return 0, fmt.Errorf("native output exceeded %d bytes", outputLimit)
	}
	return output.buffer.Write(data)
}

// invoke runs the native process under Game’s shared GPU lane.
func (config options) invoke(ctx context.Context, input *bytes.Buffer, args []string) ([]byte, error) {
	argv := append([]string{"lane", "gpu", "--", config.runtime}, args...)
	process := exec.CommandContext(ctx, config.game, argv...)
	if input != nil {
		process.Stdin = input
	}
	process.Env = append(os.Environ(), "SWIFT_BACKTRACE=enable=no")
	var output, stderr limitedOutput
	process.Stdout, process.Stderr = &output, &stderr
	process.WaitDelay = 5 * time.Second
	ownProcessGroup(process)
	if err := process.Run(); err != nil {
		return nil, fmt.Errorf("native %s inference failed: %w: %s", config.contract, err,
			strings.TrimSpace(stderr.buffer.String()))
	}
	return output.buffer.Bytes(), nil
}
