package door

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/slayer/job"
	"github.com/janearc/slayer/vaults/authoring"
	"github.com/janearc/slayer/vaults/caprica"
)

// isVaultDocument reports whether the path names a Vaults document.
func isVaultDocument(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".yaz")
}

// vaultStill reads a Vaults document into a still job and its camera name.
func vaultStill(path string, call pzm.Call) (job.Job, string, error) {
	for _, flag := range []string{"source-path", "still-camera", fetchTerrainFlag, refreshTerrainFlag} {
		if call.Given(flag) {
			return job.Job{}, "", fmt.Errorf("Vaults draw does not support --%s", flag)
		}
	}
	view := call.Value("camera")
	if view == "" {
		return job.Job{}, "", fmt.Errorf("Vaults draw requires --camera with a named Vaults view")
	}
	if call.Given("at") {
		at, err := time.ParseDuration(call.Value("at"))
		if err != nil || at != 0 {
			return job.Job{}, "", fmt.Errorf("Vaults draw supports only the authored scene epoch (--at 0s)")
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return job.Job{}, "", err
	}
	defer file.Close()
	var bundle bytes.Buffer
	doc, err := authoring.DecodeYAZ(io.TeeReader(file, &bundle))
	if err != nil {
		return job.Job{}, "", fmt.Errorf("%s: %w", path, err)
	}
	scene, data, camera, err := caprica.RenderSource(doc, view)
	if err != nil {
		return job.Job{}, "", fmt.Errorf("%s: %w", path, err)
	}
	wanted, err := job.StillFromBundle(path, scene, data, bundle.Bytes())
	return wanted, camera, err
}

// refuseVaultOverwrite fails if an output would overwrite the source document.
func refuseVaultOverwrite(run runner) error {
	archive, _ := os.Stat(run.given)
	for _, output := range []string{run.at.picture, run.at.raw, run.at.stood} {
		if output == "" {
			continue
		}
		if info, err := os.Stat(output); filepath.Clean(output) == filepath.Clean(run.given) ||
			(err == nil && archive != nil && os.SameFile(info, archive)) {
			return fmt.Errorf("Vaults draw output would overwrite its input archive %s", run.given)
		}
	}
	return nil
}
