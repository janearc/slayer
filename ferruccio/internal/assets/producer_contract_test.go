package assets

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestProducerContractsMatchSlayer prevents a stale frontend contract copy.
func TestProducerContractsMatchSlayer(t *testing.T) {
	contracts := map[string]string{
		"native-larson.yaml":         "manufacture/saucer-choices.yaml",
		"native-larson-landed.yaml":  "manufacture/saucer-landed.yaml",
		"native-human.yaml":          "manufacture/human-scale.yaml",
		"job-presets.yaml":           "job/presets.yaml",
		"job.schema.json":            "job/job.schema.json",
		"ecosystem.schema.json":      "set/ecosystem.schema.json",
		"ecosystem-v2.schema.json":   "set/ecosystem-v2.schema.json",
		"catalogue.schema.json":      "catalogue/plan.schema.json",
		"catalogue-menu.schema.json": "catalogue/menu.schema.json",
		"catalogue-menu.yaml":        "catalogue/menu.yaml",
	}
	for asset, source := range contracts {
		t.Run(asset, func(t *testing.T) {
			bundled, err := Read(asset)
			if err != nil {
				t.Fatal(err)
			}
			producer, err := os.ReadFile(filepath.Join("..", "..", "..", source))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(bundled, producer) {
				t.Fatalf("%s differs from Slayer %s", asset, source)
			}
		})
	}
}

func TestBundledChecksumsMatch(t *testing.T) {
	checksums, err := os.ReadFile("SHA256SUMS")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(checksums)), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			t.Fatalf("invalid checksum line %q", line)
		}
		raw, err := Read(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != fields[0] {
			t.Errorf("%s: checksum %s, want %s", fields[1], got, fields[0])
		}
	}
}
