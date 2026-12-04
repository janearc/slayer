//go:build cgo

package workspace

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAsCompanionPreservesSourceManifest(t *testing.T) {
	work, manifest := companionGroundDraft(t)
	target := filepath.Join(t.TempDir(), "copy.yaml")
	if !work.saveAt(target) {
		t.Fatal(work.diagnostic)
	}
	got, err := os.ReadFile(filepath.Join(filepath.Dir(target), "sources.yaml"))
	if err != nil || !bytes.Equal(got, manifest) {
		t.Fatalf("saved manifest differs: %v", err)
	}
	if _, err := StageSnapshot(context.Background(), target, work.state.document.Text(), "set"); err != nil {
		t.Fatalf("stage the saved copy: %v", err)
	}
}

func TestSaveAsCompanionSourceConflictAndRollback(t *testing.T) {
	for _, conflict := range []bool{true, false} {
		name := "scene write failure"
		if conflict {
			name = "manifest conflict"
		}
		t.Run(name, func(t *testing.T) {
			work, _ := companionGroundDraft(t)
			destination := t.TempDir()
			target := filepath.Join(destination, "copy.yaml")
			pins := filepath.Join(destination, "sources.yaml")
			const existing = "destination pins"
			if conflict {
				if err := os.WriteFile(pins, []byte(existing), 0600); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Mkdir(target, 0700); err != nil {
				t.Fatal(err)
			}
			before := work.state.path
			if work.saveAt(target) || work.state.path != before {
				t.Fatal("failed save replaced the active draft")
			}
			raw, err := os.ReadFile(pins)
			if conflict {
				if err != nil || string(raw) != existing {
					t.Fatalf("destination manifest changed: %q, %v", raw, err)
				}
				if _, err := os.Stat(target); !os.IsNotExist(err) {
					t.Fatalf("failed save left a scene: %v", err)
				}
			} else if !os.IsNotExist(err) {
				t.Fatalf("failed save left a manifest: %v", err)
			}
		})
	}
}

// companionGroundDraft opens a set with a pinned terrain in an isolated library.
func companionGroundDraft(t *testing.T) (*Workspace, []byte) {
	t.Helper()
	root := t.TempDir()
	for _, folder := range []string{".git", "scenes"} {
		if err := os.Mkdir(filepath.Join(root, folder), 0700); err != nil {
			t.Fatal(err)
		}
	}
	shelf := t.TempDir()
	terrain, err := os.ReadFile("../../../../terrain/testdata/fixture-plain.tif")
	if err != nil {
		t.Fatal(err)
	}
	manifest := []byte(fmt.Sprintf("sources:\n  - key: fixture\n    from: https://x.test/fixture.tif\n    licence: test\n    sha256: %x\n", sha256.Sum256(terrain)))
	for path, raw := range map[string][]byte{
		filepath.Join(root, "sources.yaml"):       manifest,
		filepath.Join(root, "scenes/ground.yaml"): []byte(groundEditFixture),
		filepath.Join(shelf, "fixture-plain.tif"): terrain,
		filepath.Join(shelf, "fixture.tif"):       terrain,
	} {
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SLAYER_SHELF", shelf)
	t.Setenv("SLAYER_CACHE", t.TempDir())
	work := playWorkspace(t)
	if err := work.loadLibraryEntry(sceneEntry{name: "scenes/ground.yaml", directory: root}); err != nil {
		t.Fatal(err)
	}
	work.editor.SetText(work.state.document.Text())
	return work, manifest
}
