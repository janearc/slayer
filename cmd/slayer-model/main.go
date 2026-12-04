// Command slayer-model translates one Rash request for a pinned native model.
package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

const (
	cameraContract = "camera-film"
	bodyContract   = "body-ratio"
	humanContract  = "human-patch"
	requestTimeout = 330 * time.Second
)

var build, built, who, sessions string

type options struct {
	contract    string
	game        string
	runtime     string
	model       string
	adapter     string
	head        string
	headSHA     string
	instruction string
}

// main runs the CLI with cancellation for the owned runtime.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := tool(ctx).Run(os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// tool describes the single request verb and its local artifacts.
func tool(ctx context.Context) *pzm.Tool {
	made := pzm.New("slayer-model", "run one local Slayer model request",
		pzm.Build(build), pzm.Built(built), pzm.Who(who), pzm.Sessions(sessions))
	facts := verb.NewFacts(verb.WritesTo("private camera prompt"),
		verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("answer", verb.NoShort, "return a model action",
		"Read one bounded JSON request from stdin. Write its proposed action to stdout.",
		"Example_answer", facts, func(call pzm.Call) error { return answer(ctx, call) },
		pzm.Value("contract", verb.NoShort, "camera-film, body-ratio or human-patch"),
		pzm.Value("game", verb.NoShort, "absolute path to Game"),
		pzm.Value("runtime", verb.NoShort, "absolute path to the pinned native executable"),
		pzm.Value("model", verb.NoShort, "absolute path to the pinned model directory"),
		pzm.Value("adapter", verb.NoShort, "absolute path to the pinned adapter directory"),
		pzm.Value("head", verb.NoShort, "absolute path to the body-ratio readout"),
		pzm.Value("head-sha256", verb.NoShort, "SHA-256 of the body-ratio readout"),
		pzm.Value("instruction", verb.NoShort, "absolute path to the body-ratio instruction"))
	registerInstall(made)
	made.Bare("answer")
	return made
}

// answer validates one request and writes its proposed action.
func answer(parent context.Context, call pzm.Call) error {
	if len(call.Args()) != 0 {
		return fmt.Errorf("slayer-model reads its request on standard input")
	}
	config := options{
		contract: call.Value("contract"), game: call.Value("game"),
		runtime: call.Value("runtime"), model: call.Value("model"),
		adapter: call.Value("adapter"), head: call.Value("head"),
		headSHA: call.Value("head-sha256"), instruction: call.Value("instruction"),
	}
	if err := config.validate(); err != nil {
		return err
	}
	request, err := readRequest(call.In())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, requestTimeout)
	defer cancel()
	var action []byte
	switch config.contract {
	case cameraContract:
		action, err = config.runCamera(ctx, request)
	case humanContract:
		action, err = config.runHuman(ctx, request)
	case bodyContract:
		action, err = config.runBody(ctx, request)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(call.Out(), string(action))
	return err
}

// validate checks local paths and the artifacts each contract requires.
func (config options) validate() error {
	if config.contract != cameraContract && config.contract != bodyContract && config.contract != humanContract {
		return fmt.Errorf("unsupported model contract %q", config.contract)
	}
	if !filepath.IsAbs(config.game) || !filepath.IsAbs(config.runtime) || !filepath.IsAbs(config.model) {
		return fmt.Errorf("game, runtime and model need absolute local paths")
	}
	if err := checkLocalFile(filepath.Join(config.model, "config.json")); err != nil {
		return err
	}
	if config.adapter != "" {
		if err := checkAdapter(config.adapter); err != nil {
			return err
		}
	}
	if config.contract != bodyContract {
		if config.head != "" || config.headSHA != "" || config.instruction != "" {
			return fmt.Errorf("this contract uses a built-in instruction and no readout")
		}
		return nil
	}
	digest, err := hex.DecodeString(config.headSHA)
	if config.adapter == "" || !filepath.IsAbs(config.head) ||
		!filepath.IsAbs(config.instruction) || err != nil || len(digest) != 32 {
		return fmt.Errorf("body-ratio requires a pinned adapter, head, head SHA-256 and instruction")
	}
	return nil
}

// checkAdapter keeps a missing adapter from becoming a base-only run.
func checkAdapter(path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("the adapter needs an absolute local path")
	}
	for _, name := range []string{"adapter_config.json", "adapters.safetensors"} {
		if err := checkLocalFile(filepath.Join(path, name)); err != nil {
			return err
		}
	}
	return nil
}

// checkLocalFile refuses paths that do not name regular local files.
func checkLocalFile(path string) error {
	file, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !file.Mode().IsRegular() {
		return fmt.Errorf("%s needs to be a regular file", path)
	}
	return nil
}
