package oakland

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestGLBExportRoundTripKeepsSharedGeometryAndMetres(t *testing.T) {
	face := ExportMesh{
		Name: "brace", Material: "cedar", Colour: maths.RGB(.3, .1, .06),
		Positions: []maths.Vec{maths.V(0, 0, 0), maths.V(1.1, 0, 0), maths.V(0, 1, 0)},
		Normals:   []maths.Vec{maths.ZAxis, maths.ZAxis, maths.ZAxis},
		Indices:   []uint32{0, 1, 2},
		Places: []maths.Subspace{
			maths.NewSubspace(maths.V(3, 0, 0), maths.Rotation(maths.ZAxis, math.Pi/2), 1),
			maths.NewSubspace(maths.V(6, 0, 0), maths.Rotation(maths.ZAxis, math.Pi/2), 1),
		},
	}
	var encoded bytes.Buffer
	if err := WriteGLB(&encoded, "yard", []ExportMesh{face}, .5); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "test.glb"), encoded.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Read("test.glb", Policy{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	parts := got.Instances()
	if len(parts) != 2 || parts[0].Geometry() != parts[1].Geometry() {
		t.Fatalf("want two placements of one mesh, got %d", len(parts))
	}
	if parts[0].MaterialSlot() != "material/0/cedar" {
		t.Fatalf("got slot %q", parts[0].MaterialSlot())
	}
	a, b, _ := parts[0].Geometry().Corners(0)
	at := parts[0].Placement()
	if !at.Out(a).Near(maths.V(1.5, 0, 0), 1e-7) || !at.Out(b).Near(maths.V(1.5, .55, 0), 1e-7) {
		t.Fatalf("placement or scale changed: %v %v", at.Out(a), at.Out(b))
	}
}
