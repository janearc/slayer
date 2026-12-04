package main

import (
	"strings"
	"testing"
)

func TestHumanPatchPromptUsesExactExtractionInstruction(t *testing.T) {
	request, err := readRequest(strings.NewReader(
		`{"source":{"stature_m":1.6},"request":"Set stature to 1.78 metres."}`))
	if err != nil {
		t.Fatal(err)
	}
	prompt := humanPrompt(request)
	if strings.Contains(prompt, "1.6") || !strings.Contains(prompt, "Do not convert diameter to radius.") ||
		!strings.Contains(prompt, "<|im_start|>user\nSet stature to 1.78 metres.<|im_end|>") {
		t.Fatalf("wrong extraction prompt %q", prompt)
	}
}

func TestHumanPatchAllowsOnlyTypedAbsoluteFields(t *testing.T) {
	accepted := []string{`{}`, `{"stature_m":1.78,"hip_breadth_ratio":1.04}`}
	refused := []string{
		`{"value":1.78}`, `{"stature_m":"1.78"}`, `{"stature_m":null}`,
		`{"stature_m":1e500}`, `{"stature_m":1.78,"stature_m":1.7}`,
		`{"reference_chart_radius_mm":17}`, `null`, `{} {}`,
	}
	for _, wire := range accepted {
		if _, err := humanResult([]byte(wire)); err != nil {
			t.Fatalf("refused %s: %v", wire, err)
		}
	}
	for _, wire := range refused {
		if _, err := humanResult([]byte(wire)); err == nil {
			t.Fatalf("accepted %s", wire)
		}
	}
}
