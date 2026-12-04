package main

import (
	"crypto/sha256"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/janearc/slayer/rash/contract/camerafilm"
)

const (
	requestLimit = 4096
	wireLimit    = 8192
	bodyBounds   = `{"hip_breadth_ratio":[0.94,1.12],"shoulder_breadth_ratio":[0.91,1.1]}`
)

type requestInput struct {
	Source  jsontext.Value `json:"source"`
	Request string         `json:"request"`
}

type filmState struct {
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Rays     int     `json:"rays"`
	Wide     float64 `json:"wide"`
	Exposure float64 `json:"exposure"`
}

type bodyState struct {
	Hip      float64 `json:"hip_breadth_ratio"`
	Shoulder float64 `json:"shoulder_breadth_ratio"`
}

// readRequest checks the closed Rash envelope before building a prompt.
func readRequest(input io.Reader) (requestInput, error) {
	var request requestInput
	raw, err := io.ReadAll(io.LimitReader(input, wireLimit+1))
	if err != nil {
		return request, err
	}
	if len(raw) > wireLimit || json.Unmarshal(raw, &request, json.RejectUnknownMembers(true)) != nil {
		return request, fmt.Errorf("expected a bounded JSON object with source and request")
	}
	if request.Source.Kind() != '{' || strings.TrimSpace(request.Request) == "" ||
		len(request.Request) > requestLimit || strings.Contains(request.Request, "<|") {
		return request, fmt.Errorf("expected a source object and plain request text up to %d bytes", requestLimit)
	}
	return request, nil
}

// rawChat writes the native raw-chat delimiters and empty thinking block.
func rawChat(system, user string) string {
	return "<|im_start|>system\n" + system + "<|im_end|>\n" +
		"<|im_start|>user\n" + user + "<|im_end|>\n" +
		"<|im_start|>assistant\n<think>\n\n</think>\n\n"
}

// cameraPrompt presents film settings in their training order.
func cameraPrompt(request requestInput) (string, error) {
	var state filmState
	if err := json.Unmarshal(request.Source, &state, json.RejectUnknownMembers(true)); err != nil {
		return "", fmt.Errorf("read camera-film source: %w", err)
	}
	if state.Width <= 0 || state.Height <= 0 || state.Rays <= 0 || state.Wide <= 0 || state.Exposure <= 0 {
		return "", fmt.Errorf("camera-film source requires five positive numbers")
	}
	exposure := strconv.FormatFloat(state.Exposure, 'g', -1, 64)
	if !strings.ContainsAny(exposure, ".eE") {
		exposure += ".0"
	}
	film := fmt.Sprintf(`{"width":%d,"height":%d,"rays":%d,"wide":%s,"exposure":%s}`,
		state.Width, state.Height, state.Rays, strconv.FormatFloat(state.Wide, 'g', -1, 64), exposure)
	digest := sha256.Sum256([]byte(film))
	user := fmt.Sprintf("Scene scene-%x. Current film: %s. %s", digest[:5], film, request.Request)
	return rawChat(camerafilm.Editor{}.Instruction(), user), nil
}

// bodyPrompt preserves the qualified instruction and pilot control bounds.
func bodyPrompt(request requestInput, instruction string) (string, error) {
	var state bodyState
	if err := json.Unmarshal(request.Source, &state, json.RejectUnknownMembers(true)); err != nil {
		return "", fmt.Errorf("read body-ratio source: %w", err)
	}
	if state.Hip < 0.94 || state.Hip > 1.12 || state.Shoulder < 0.91 || state.Shoulder > 1.10 {
		return "", fmt.Errorf("body-ratio source is outside the qualified pilot bounds")
	}
	controls, err := json.Marshal(state)
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(instruction, "\n") {
		instruction += "\n"
	}
	user := "Current controls: " + string(controls) + "\nBounds: " + bodyBounds +
		"\nRequest: " + request.Request
	return rawChat(instruction, user), nil
}
