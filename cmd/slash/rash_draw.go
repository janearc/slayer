package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
)

// The preview's size, and how much of a failed draw's output is said.
const (
	// previewWidth and previewHeight are the preview's size in pixels,
	// small enough to draw in seconds.
	previewWidth  = 320
	previewHeight = 180
	// previewRays is the rays along each side of a pixel in the preview.
	previewRays = 2
	// longestDrawOutput is the most of a failed draw's output said.
	longestDrawOutput = 600
	laneQueue         = "gpu"
)

// laneDrawer draws with the checkout's bin/slayer through game's gpu
// lane, as other draws go.
type laneDrawer struct {
	root string
}

// Draw draws the set at setPath into the picture at picturePath, small.
func (drawer laneDrawer) Draw(ctx context.Context, setPath,
	picturePath string) error {
	binary := filepath.Join(drawer.root, "bin", slayerCommand)
	command := exec.CommandContext(ctx, "game", "lane", laneQueue, "--",
		binary, "draw", setPath, "--out", picturePath,
		"--width", strconv.Itoa(previewWidth),
		"--height", strconv.Itoa(previewHeight),
		"--rays", strconv.Itoa(previewRays))
	command.Dir = drawer.root
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("the draw failed: %w\n%s", err,
			clip(string(output), longestDrawOutput))
	}
	return nil
}
