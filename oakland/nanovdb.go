package oakland

import (
	"fmt"
	"io"
	"strings"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
)

// WriteNanoVDB samples a metre-space field into one uncompressed float level set.
// The grid preserves distances and placement. Material and assembly metadata
// belong to the containing scene.
func WriteNanoVDB(out io.Writer, name string, field voxel.SurfaceField, bounds maths.Box, pitch float64) error {
	if field == nil || len(name) == 0 || len(name) > 255 || strings.ContainsRune(name, '\x00') ||
		!validNumber(pitch) || pitch <= 0 {
		return fmt.Errorf("oakland: NanoVDB needs an asset name, field, and positive finite pitch")
	}
	data, err := encodeNanoVDB(name, field, bounds, pitch)
	if err != nil {
		return err
	}
	_, err = out.Write(data)
	return err
}

// readNanoVDB reads a bounded NanoVDB asset under the supported import policy.
func readNanoVDB(path string, policy Policy) (*Asset, error) {
	if policy.Scene != nil || policy.TargetHeight != 0 || policy.HeightUnit != "" {
		return nil, fmt.Errorf("oakland: NanoVDB uses its authored metre transform without scene selection or height normalization")
	}
	reader, err := sourceReaderFor(policy)
	if err != nil {
		return nil, err
	}
	canonical, raw, err := reader.read(path)
	if err != nil {
		return nil, err
	}
	geometry, err := decodeNanoVDB(raw, policy.Limits)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", canonical, err)
	}
	sources := reader.sourceRecords()
	key, err := optionsKey(sources, policy, 0)
	if err != nil {
		return nil, err
	}
	const slot = "default"
	return &Asset{sources: sources, options: key, slots: []string{slot},
		instances: []Instance{{geometry: geometry, materialSlot: slot, placement: maths.Local()}}}, nil
}
