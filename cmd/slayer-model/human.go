package main

import (
	"context"

	"github.com/janearc/slayer/rash/contract/humanpatch"
)

// humanPrompt preserves the extraction prompt, which only sees the request.
func humanPrompt(request requestInput) string {
	return rawChat(humanpatch.Editor{}.Instruction(), request.Request)
}

// humanResult parses the closed absolute patch before Rash resolves it.
func humanResult(raw []byte) ([]byte, error) {
	return actionJSON(humanpatch.Editor{}.Parse(raw, nil))
}

// runHuman generates and checks one absolute patch.
func (config options) runHuman(ctx context.Context, request requestInput) ([]byte, error) {
	stdout, err := config.generate(ctx, humanPrompt(request))
	if err != nil {
		return nil, err
	}
	payload, err := generatedPayload(stdout)
	if err != nil {
		return nil, err
	}
	return humanResult(payload)
}
