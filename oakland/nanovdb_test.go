//go:build nanovdb && cgo

package oakland

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
)

func TestNanoVDBExportRoundTripKeepsLocalMetres(t *testing.T) {
	centre := maths.V(.5, -.25, .3)
	radius := maths.V(.8, .8, .8)
	var encoded bytes.Buffer
	err := WriteNanoVDB(&encoded, "sphere", func(p maths.Vec) (float64, voxel.Voxel) {
		return p.Sub(centre).Len() - .8, 1
	}, maths.NewBox(centre.Sub(radius), centre.Add(radius)), .075)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	filename := filepath.Join(root, "test.nvdb")
	if err := os.WriteFile(filename, encoded.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	asset, err := Read("test.nvdb", Policy{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	part := asset.Instances()[0]
	geom := part.Geometry()
	bounds := geom.Bounds()
	if !geom.Closed() || !bounds.Min.Near(centre.Sub(radius), .02) || !bounds.Max.Near(centre.Add(radius), .02) {
		t.Fatalf("round trip yielded closed=%t, bounds=%v", geom.Closed(), bounds)
	}
	if part.MaterialSlot() != "default" || len(asset.SourceClosure()) != 1 {
		t.Fatal("missing material slot or source closure")
	}
	if err := os.WriteFile(filename, encoded.Bytes()[:encoded.Len()-1], 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read("test.nvdb", Policy{Root: root}); err == nil {
		t.Fatal("truncated volume was accepted")
	}
}
