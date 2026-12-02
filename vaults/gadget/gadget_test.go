package gadget_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/janearc/slayer/manufacture"
	"github.com/janearc/slayer/vaults"
	"github.com/janearc/slayer/vaults/gadget"
)

func TestRotatingThrowLocket(t *testing.T) {
	const file = "../../manufacture/wide-v12.yaml"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := manufacture.ReadVEngineDisplay(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	one, err := manufacture.NewVEngineThrow(spec)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	root := vaults.Scope{World: "studio"}
	scope := vaults.Scope{World: root.World, Parent: vaults.Identify(root, "throw")}
	l, err := gadget.Open(ctx, scope, "display-v1", readOnly{}, one)
	if err != nil {
		t.Fatal(err)
	}
	bounds, err := l.MountsAndBounds(ctx, 0, time.Second)
	if err != nil || !bounds.BoundKnown || len(bounds.Mounts) != 1 {
		t.Fatalf("mount query: %+v, %v", bounds, err)
	}
	const later = time.Second / 4
	a, err := l.PoseAt(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.PoseAt(ctx, later)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Parts) != 6 || a.Parts[0].MeshID != b.Parts[0].MeshID ||
		a.Parts[0].Pose == b.Parts[0].Pose || b.Time != later {
		t.Fatalf("unexpected posed parts: %+v, %+v", a.Parts, b.Parts)
	}
	if err := l.Vault().Evict(); err != nil {
		t.Fatal(err)
	}
	if _, err := l.PoseAt(ctx, later); !errors.Is(err, vaults.ErrEvicted) {
		t.Fatalf("evicted locket still resolves: %v", err)
	}
}

type readOnly struct{}

func (readOnly) Load(context.Context, vaults.Scope) (vaults.Snapshot, error) {
	return vaults.Snapshot{}, nil
}

func (readOnly) Commit(context.Context, vaults.Scope, string, map[string]vaults.Record) (string, error) {
	return "", errors.New("read-only test store")
}
