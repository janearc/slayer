package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestVerifyPackFiles(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "weights.safetensors")
	if err := os.WriteFile(file, []byte("model"), 0600); err != nil {
		t.Fatal(err)
	}
	index := []byte(fmt.Sprintf("%x  weights.safetensors\n", sha256.Sum256([]byte("model"))))
	if _, err := verifiedPack(dir, index); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := verifiedPack(dir, index); err == nil {
		t.Fatal("accepted changed bytes")
	}
	if _, err := verifiedPack(dir, []byte(fmt.Sprintf("%x  ../weights.safetensors\n", sha256.Sum256(nil)))); err == nil {
		t.Fatal("accepted traversal")
	}
}

// TestInstallExcludesNestedDownloadWeights checks the directory Rash
// will give to a native loader that can discover weights recursively.
func TestInstallExcludesNestedDownloadWeights(t *testing.T) {
	download, registry := t.TempDir(), t.TempDir()
	cache := filepath.Join(download, ".cache", "huggingface", "download")
	if err := os.MkdirAll(cache, 0700); err != nil {
		t.Fatal(err)
	}
	const weights = "weights.safetensors"
	modelBytes := []byte("verified camera model")
	index := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(modelBytes), weights))
	edition := fmt.Sprintf("%x", sha256.Sum256(index))
	releasePacks[edition] = "camera-film"
	t.Cleanup(func() { delete(releasePacks, edition) })
	for path, data := range map[string][]byte{
		filepath.Join(download, weights):      modelBytes,
		filepath.Join(download, "SHA256SUMS"): index,
		filepath.Join(cache, weights):         []byte("unlisted cached weights"),
		filepath.Join(registry, "game"):       []byte("executable fixture"),
	} {
		if err := os.WriteFile(path, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", registry)
	t.Setenv("SLAYER_CONFIG", filepath.Join(registry, "config"))
	runtime, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	args := []string{"install", download, "--runtime", runtime}
	if code := tool(context.Background()).RunWith(args, nil, &bytes.Buffer{}, &stderr); code != 0 {
		t.Fatalf("install exited %d: %s", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(registry, "models", "camera-film.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Directory string
		Command   []string
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(registry, "models", "weights", edition)
	modelFlag := slices.Index(manifest.Command, "--model")
	if manifest.Directory != model || modelFlag < 0 || modelFlag+1 >= len(manifest.Command) ||
		manifest.Command[modelFlag+1] != model {
		t.Fatalf("manifest does not point both model paths at %s: %+v", model, manifest)
	}
	entries, err := os.ReadDir(model)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != weights {
		t.Fatalf("model directory must contain only verified weights: %v", entries)
	}
}
