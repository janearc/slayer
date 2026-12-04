package main

import (
	"strings"
	"testing"

	"github.com/janearc/slayer/rash/contract"
)

const testHead = "1234567890abcdef"

func TestBodyResultChecksHeadAndCompletion(t *testing.T) {
	ready := `{"event":"ready","headSHA256":"` + testHead + `","maxCases":1}`
	result := `{"caseID":"rash","variant":"operator","headSHA256":"` + testHead +
		`","completed":true,"text":"{}","tokens":[1],"modelGeneratedTokens":[],"routedToNoop":true,"completionKind":"task-head-noop"}`
	finish := `{"event":"finished","records":1,"reason":"case-limit"}`
	stdout := ready + "\n" + result + "\n" + finish
	state, err := contract.NewState(bodyState{Hip: 1, Shoulder: 1})
	if err != nil {
		t.Fatal(err)
	}
	got, err := bodyResult([]byte(stdout), testHead, state)
	if err != nil || string(got) != "{}" {
		t.Fatalf("got %s, %v", got, err)
	}
	for _, malformed := range []string{
		strings.Replace(stdout, `"routedToNoop":true`, `"routedToNoop":false`, 1),
		strings.Replace(stdout, testHead, "wrong", 1),
		ready + "\n" + result,
		stdout + "\n" + finish,
	} {
		if _, err := bodyResult([]byte(malformed), testHead, state); err == nil {
			t.Fatalf("accepted %q", malformed)
		}
	}
}

func TestCameraResultRemovesOnlyRuntimePreamble(t *testing.T) {
	preamble := "Loading model\nTrainable parameters: 1.442M\n"
	action := `{"field":"rays","op":"set","value":3}`
	got, err := cameraResult([]byte(preamble + action))
	if err != nil || string(got) != action {
		t.Fatalf("got %s, %v", got, err)
	}
	if _, err := cameraResult([]byte(action)); err == nil {
		t.Fatal("accepted generation without the known preamble")
	}
}
