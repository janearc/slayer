package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/janearc/slayer/slayerconfig"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// These digests cover every runtime model input in each published pack.
// Unknown packs can be configured separately with rash-checkpoint.
var releasePacks = map[string]string{
	"e3f630884bb0ce2fb534a33f4689f451ced6ff04fcbf9a5f5e236e95be803c3e": "camera-film",
	"dcc2529b6bc4c9a69a7dda26b824c3da49d6cc4acddf5abb50fa98c005e38e05": "human-patch",
}

type localPin struct {
	File string `json:"file"`
	SHA  string `json:"sha256"`
}

// registerInstall exposes release registration through the model tool.
func registerInstall(made *pzm.Tool) {
	facts := verb.NewFacts(verb.WritesTo("the local Slayer model registry"), verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("install", verb.NoShort, "verify a downloaded local model and register it with Rash",
		"# install\n\nUse slayer-model install DIRECTORY --runtime /absolute/path/to/llm-tool.\n"+
			"Slayer copies the verified model files into its local registry for inference.",
		"Example_install", facts, installPack, pzm.Value("runtime", verb.NoShort, "native llm-tool executable"))
}

// hashFile streams the file to record its exact SHA-256.
func hashFile(path string) (localPin, error) {
	file, err := os.Open(path)
	if err != nil {
		return localPin{}, err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err = io.Copy(hash, file); err != nil {
		return localPin{}, err
	}
	return localPin{path, fmt.Sprintf("%x", hash.Sum(nil))}, nil
}

// verifiedPack checks the runtime input list against the downloaded files.
func verifiedPack(dir string, index []byte) ([]localPin, error) {
	var pins []localPin
	names := map[string]bool{}
	scanner := bufio.NewScanner(bytes.NewReader(index))
	for scanner.Scan() {
		digest, name, ok := strings.Cut(scanner.Text(), "  ")
		if !ok || !filepath.IsLocal(name) || filepath.Base(name) != name || names[name] {
			return nil, fmt.Errorf("invalid pack file %q", name)
		}
		pin, err := hashFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		if pin.SHA != digest {
			return nil, fmt.Errorf("checksum mismatch for %s", name)
		}
		pins = append(pins, pin)
		names[name] = true
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		switch entry.Name() {
		case "README.md", "INSTALL.md", "LICENSE", "NOTICE", "SHA256SUMS", ".cache", ".gitattributes", ".git", "native-runtime":
			continue
		}
		if !names[entry.Name()] {
			return nil, fmt.Errorf("unexpected file in model directory: %s", entry.Name())
		}
	}
	return pins, nil
}

// installPack verifies a supported distribution and registers its native command.
func installPack(call pzm.Call) error {
	if len(call.Args()) != 1 {
		return fmt.Errorf("install needs the downloaded model directory")
	}
	dir, err := filepath.Abs(call.Args()[0])
	if err != nil {
		return err
	}
	index, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		return err
	}
	role, ok := releasePacks[fmt.Sprintf("%x", sha256.Sum256(index))]
	if !ok {
		return fmt.Errorf("this Slayer version does not recognize the model checksum list")
	}
	runtimePath := call.Value("runtime")
	if !filepath.IsAbs(runtimePath) {
		return fmt.Errorf("give the absolute native executable with --runtime")
	}
	game, err := exec.LookPath("game")
	if err != nil {
		return err
	}
	wrapper, err := os.Executable()
	if err != nil {
		return err
	}
	config, err := slayerconfig.Path()
	if err != nil {
		return err
	}
	destination := filepath.Join(filepath.Dir(config), "models", role+".yaml")
	if call.DryRun() {
		fmt.Fprintln(call.Out(), "Would verify", dir, "and register", destination)
		return nil
	}
	pins, err := verifiedPack(dir, index)
	if err != nil {
		return err
	}
	dir, pins, err = installInputs(filepath.Join(filepath.Dir(destination), "weights"), fmt.Sprintf("%x", sha256.Sum256(index)), pins)
	if err != nil {
		return err
	}
	for _, binary := range []string{wrapper, runtimePath, game} {
		stat, err := os.Stat(binary)
		if err != nil {
			return err
		}
		if !stat.Mode().IsRegular() || stat.Mode().Perm()&0111 == 0 {
			return fmt.Errorf("%s is not executable", binary)
		}
		pin, err := hashFile(binary)
		if err != nil {
			return err
		}
		pins = append(pins, pin)
	}
	command := []string{wrapper, "answer", "--contract", role, "--game", game, "--runtime", runtimePath, "--model", dir}
	descriptor := map[string]any{"name": "slayer-" + role, "contract": role, "version": 1, "directory": dir, "command": command, "pins": pins}
	data, err := json.MarshalIndent(descriptor, "", "  ")
	if err != nil {
		return err
	}
	if err := writeManifest(destination, append(data, '\n')); err != nil {
		return err
	}
	fmt.Fprintln(call.Out(), "Registered", role, "at", destination)
	return nil
}

// writeManifest publishes the finished local descriptor in a single rename.
func writeManifest(destination string, data []byte) error {
	dir := filepath.Dir(destination)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".install-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closed := tmp.Close()
	if err != nil {
		return err
	}
	if closed != nil {
		return closed
	}
	return os.Rename(tmp.Name(), destination)
}

// A native loader may recursively open weight files. Give it a private
// flat directory containing only verified assets, even for a download
// directory that includes Hub cache or Git metadata.
func installInputs(root, edition string, pins []localPin) (string, []localPin, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", nil, err
	}
	final := filepath.Join(root, edition)
	if _, err := os.Stat(final); os.IsNotExist(err) {
		tmp, err := os.MkdirTemp(root, ".pack-*")
		if err != nil {
			return "", nil, err
		}
		defer os.RemoveAll(tmp)
		for _, pin := range pins {
			destination := filepath.Join(tmp, filepath.Base(pin.File))
			if err := copyInput(pin.File, destination); err != nil {
				return "", nil, err
			}
		}
		if err = os.Rename(tmp, final); err != nil {
			if _, published := os.Stat(final); published != nil {
				return "", nil, err
			}
		}
	} else if err != nil {
		return "", nil, err
	}
	actual, err := os.ReadDir(final)
	if err != nil {
		return "", nil, err
	}
	if len(actual) != len(pins) {
		return "", nil, fmt.Errorf("registered model has unexpected files in %s", final)
	}
	var installed []localPin
	for _, pin := range pins {
		path := filepath.Join(final, filepath.Base(pin.File))
		stat, err := os.Lstat(path)
		if err != nil {
			return "", nil, err
		}
		if !stat.Mode().IsRegular() {
			return "", nil, fmt.Errorf("expected regular installed input %s", path)
		}
		result, err := hashFile(path)
		if err != nil {
			return "", nil, err
		}
		if result.SHA != pin.SHA {
			return "", nil, fmt.Errorf("registered model checksum mismatch: %s", path)
		}
		installed = append(installed, result)
	}
	return final, installed, nil
}

// copyInput copies a verified release input into a new private file.
func copyInput(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_EXCL|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closed := out.Close()
	if err != nil {
		return err
	}
	return closed
}
