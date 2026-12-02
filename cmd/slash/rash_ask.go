package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// What a request to a local server is made of.
const (
	// askTimeout is the longest rash waits for one answer; a large
	// model on this machine can take minutes.
	askTimeout = 10 * time.Minute
	// askTemperature keeps the model to the format and the request.
	askTemperature = 0.2
	// longestReply is the most of a server's refusal that rash says.
	longestReply = 300
	// openAIPath and ollamaPath are the chat endpoints, after the base
	// URL and the server's address.
	openAIPath = "/chat/completions"
	ollamaPath = "/api/chat"
	versionTag = "/v1"
)

// httpModeller asks a model server on this machine over HTTP.
type httpModeller struct {
	client *http.Client
	target rashTarget
}

// newModeller is a modeller for the target.
func newModeller(target rashTarget) httpModeller {
	return httpModeller{client: &http.Client{Timeout: askTimeout},
		target: target}
}

// message is one turn of a chat.
type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatRequest is the address and the body of a chat request: for
// llama.cpp's server and others that speak OpenAI's protocol, the
// chat completions endpoint; for Ollama, its native chat endpoint. No
// schema is sent to either; the instruction carries it as text, and
// slayer's reader judges the answer.
func chatRequest(target rashTarget, instruction, request string) (string,
	[]byte, error) {
	turns := []message{{"system", instruction}, {"user", request}}
	if target.ollama {
		address, err := ollamaAddress(target.endpoint)
		body, marshalled := json.Marshal(map[string]any{
			"model": target.model, "messages": turns, "stream": false,
			"think":   false,
			"options": map[string]any{"temperature": askTemperature},
		})
		return address, body, errors.Join(err, marshalled)
	}
	base := strings.TrimRight(target.endpoint, "/")
	if !strings.HasSuffix(base, versionTag) {
		base += versionTag
	}
	body, err := json.Marshal(map[string]any{
		"model": target.model, "messages": turns, "stream": false,
		"temperature": askTemperature,
	})
	return base + openAIPath, body, err
}

// ollamaAddress is Ollama's native chat address at the server's own
// address, whatever path its base URL has.
func ollamaAddress(endpoint string) (string, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	return parsed.Scheme + "://" + parsed.Host + ollamaPath, nil
}

// Complete is the model's answer to the request: the text of its message,
// which holds one JSON object somewhere in it.
func (modeller httpModeller) Complete(ctx context.Context, instruction,
	request string) (string, error) {
	address, body, err := chatRequest(modeller.target, instruction,
		request)
	if err != nil {
		return "", err
	}
	asked, err := http.NewRequestWithContext(ctx, http.MethodPost, address,
		bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	asked.Header.Set("Content-Type", "application/json")
	reply, err := modeller.client.Do(asked)
	if err != nil {
		return "", fmt.Errorf("the model server did not answer: %w", err)
	}
	defer reply.Body.Close() //nolint:errcheck // nothing to do
	raw, err := io.ReadAll(reply.Body)
	if err != nil {
		return "", err
	}
	if reply.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the model server said %d: %s",
			reply.StatusCode, clip(string(raw), longestReply))
	}
	return answerText(raw)
}

// answerText is the text of the answer in a server's reply: the first
// choice's message for the OpenAI protocol, the message for Ollama.
func answerText(raw []byte) (string, error) {
	var reply struct {
		Choices []struct {
			Message message `json:"message"`
		} `json:"choices"`
		Message message `json:"message"`
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		return "", fmt.Errorf("the model server's reply is not JSON: %w", err)
	}
	if len(reply.Choices) > nothing {
		return reply.Choices[nothing].Message.Content, nil
	}
	if reply.Message.Content == "" {
		return "", errors.New("the model server's reply holds no answer")
	}
	return reply.Message.Content, nil
}

// clip is text cut to at most length bytes.
func clip(text string, length int) string {
	if len(text) <= length {
		return text
	}
	return text[:length]
}
