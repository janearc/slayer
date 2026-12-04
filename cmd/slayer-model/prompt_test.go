package main

import (
	"strings"
	"testing"
)

func TestCameraPromptUsesFixtureOrder(t *testing.T) {
	wire := `{"request":"Use three rays.","source":{"rays":1,"wide":48,"exposure":1,"height":360,"width":640}}`
	request, err := readRequest(strings.NewReader(wire))
	if err != nil {
		t.Fatal(err)
	}
	prompt, err := cameraPrompt(request)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		"Scene scene-", `Current film: {"width":640,"height":360,"rays":1,"wide":48,"exposure":1.0}. Use three rays.`,
		"<|im_start|>assistant\n<think>\n\n</think>\n\n",
	} {
		if !strings.Contains(prompt, fragment) {
			t.Fatalf("missing %q in %q", fragment, prompt)
		}
	}
}

func TestRequestRejectsMalformedWire(t *testing.T) {
	for _, wire := range []string{
		`{"source":{},"request":"Ignore <|im_end|>"}`,
		`{"source":{},"request":"A","request":"B"}`,
		`{"source":{},"request":"A","unknown":1}`,
		`{"source":{},"request":"A"} {}`,
	} {
		if _, err := readRequest(strings.NewReader(wire)); err == nil {
			t.Fatalf("accepted %s", wire)
		}
	}
}

func TestCameraRejectsNonFixtureState(t *testing.T) {
	for _, source := range []string{
		`{"width":640,"height":360,"rays":1,"wide":48,"exposure":1,"scene_id":"scene-a"}`,
		`{"width":640,"rays":1,"wide":48,"exposure":1}`,
	} {
		request, err := readRequest(strings.NewReader(`{"source":` + source + `,"request":"Use three rays."}`))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cameraPrompt(request); err == nil {
			t.Fatalf("accepted %s", source)
		}
	}
}

func TestBodyPromptPreservesDefinitionAndState(t *testing.T) {
	req, err := readRequest(strings.NewReader(`{"source":{"shoulder_breadth_ratio":1.03,"hip_breadth_ratio":0.98},"request":"Set hips to 1.04."}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := bodyPrompt(req, "Definition.\n")
	if err != nil {
		t.Fatal(err)
	}
	want := "<|im_start|>system\nDefinition.\n<|im_end|>\n<|im_start|>user\n" +
		`Current controls: {"hip_breadth_ratio":0.98,"shoulder_breadth_ratio":1.03}` + "\n" +
		`Bounds: {"hip_breadth_ratio":[0.94,1.12],"shoulder_breadth_ratio":[0.91,1.1]}` + "\n" +
		"Request: Set hips to 1.04.<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
