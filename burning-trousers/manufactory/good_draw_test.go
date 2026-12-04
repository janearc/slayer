//go:build draw

package manufactory_test

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/janearc/slayer/burning-trousers/specimens"
	"github.com/janearc/slayer/manufacture"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

// allSpecimens includes both registered kinds and checked profile recipes.
func allSpecimens(t *testing.T) []specimens.Specimen {
	t.Helper()
	profiled, err := specimens.Profiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range manufacture.KindNames() {
		kind, err := manufacture.KindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		profiled = append(profiled, specimens.Specimen{Name: name, Kind: kind})
	}
	return profiled
}

// TestSpecimenContracts shares construction between checks for the same
// specimen and seed. The second build tests determinism independently.
func TestSpecimenContracts(t *testing.T) {
	for _, specimen := range allSpecimens(t) {
		t.Run(specimen.Name, func(t *testing.T) {
			for seed := range uint64(seeds) {
				t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
					first := standingKind(t, specimen.Name, specimen.Kind, seed)
					// Compare before inspecting mesh bounds, which may build caches.
					t.Run("determinism", func(t *testing.T) {
						again := standingKind(t, specimen.Name, specimen.Kind, seed)
						if !reflect.DeepEqual(first, again) {
							t.Error("the same seed made two different specimens")
						}
					})
					t.Run("mesh", func(t *testing.T) {
						skins := readSkins(t, specimen.Name, seed, first)
						t.Run("finite-coordinates", func(t *testing.T) {
							checkFiniteCorners(t, skins)
						})
						t.Run("closed-outward", func(t *testing.T) {
							checkClosedSurfaces(t, skins)
						})
					})
				})
			}
		})
	}
}

// Different seeds make different spruces, stones and ferns: the seed
// does the work hand-set numbers did. Each is told by the middle of its
// corners where they stand: a shared prototype is the same mesh from
// every seed, so its corners count where each member places them.
func TestSeedsMakeDifferentThings(t *testing.T) {
	for _, name := range []string{"spruce", "boulder", "fern"} {
		seen := map[maths.Vec]uint64{}
		for seed := range uint64(seeds) {
			middle := middleStanding(t, standing(t, name, seed))
			if earlier, twice := seen[middle]; twice {
				t.Errorf("%s from seeds %d and %d are the same", name,
					earlier, seed)
			}
			seen[middle] = seed
		}
	}
}

// middleStanding is the average of every corner of some standing
// things, a group's prototypes taken out through each member's space.
func middleStanding(t *testing.T, things []thing.Thing) maths.Vec {
	t.Helper()
	var sum maths.Vec
	corners := 0
	for _, one := range things {
		switch held := one.Shape.(type) {
		case *mesh.Mesh:
			for _, point := range held.Points() {
				sum = sum.Add(point)
				corners++
			}
		case *shape.MeshGroup:
			for _, member := range held.Members() {
				prototype, ok := member.Mesh.(*mesh.Mesh)
				if !ok {
					t.Fatalf("unexpected group prototype %T", member.Mesh)
				}
				for _, point := range prototype.Points() {
					sum = sum.Add(member.Space.Out(point))
					corners++
				}
			}
		default:
			t.Fatalf("unexpected standing shape %T", one.Shape)
		}
	}
	if corners == 0 {
		t.Fatal("nothing stands")
	}
	return sum.Scale(1 / float64(corners))
}

// checkFiniteCorners reports the first nonfinite corner of each mesh.
func checkFiniteCorners(t *testing.T, skins []skin) {
	t.Helper()
	for part, read := range skins {
		for _, corner := range read.points {
			if !finite(corner) {
				t.Errorf("part %d has a nonfinite corner at %v", part, corner)
				break
			}
		}
	}
}

// checkClosedSurfaces verifies shared edges and positive signed volume
// for every mesh that declares itself closed.
func checkClosedSurfaces(t *testing.T, skins []skin) {
	t.Helper()
	for part, read := range skins {
		if !read.closed {
			continue
		}
		if err := read.unclosed(); err != nil {
			t.Errorf("part %d: %v", part, err)
		} else if held := read.volume(); held <= 0 {
			t.Errorf("part %d holds %g: it faces in", part, held)
		}
	}
}
