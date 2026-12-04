package manufacture

import (
	"fmt"

	"math"
	"strings"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/texture"
)

// The reasons a display assembly sits below the Webb floor. Each is what
// the assembly's own geometry-notes say it is.
const (
	// symbolicDiscs is a casing with a few painted discs that turn.
	symbolicDiscs = "casing and symbolic discs, drawn for illustration"
	// flywheelDemo is an engine's exterior with a flywheel that turns.
	flywheelDemo = "exterior and a flywheel, drawn for illustration"
	// truckDisplay is a truck engine's dressed exterior.
	truckDisplay = "dressed truck engine exterior, display geometry"
	// inertCasing is a museum casing with nothing that turns.
	inertCasing = "inert museum casing, nothing turns"
)

// simpleDisplays are the display assemblies that are simple by design:
// they have fewer parts than Webb's quick build, and the census does not
// hold them to its floor. Each says why. A test below fails when a name
// here no longer sits under the floor.
var simpleDisplays = map[string]string{
	"auto-union-type-c-v16-display": flywheelDemo,
	"caterpillar-c15-hemtt-display": truckDisplay,
	"dobrynin-vd-7-display":         symbolicDiscs,
	"fiat-s76-four-display":         flywheelDemo,
	"ge-f404-display":               symbolicDiscs,
	"ge-genx-2b-display":            symbolicDiscs,
	"ge-j79-display":                symbolicDiscs,
	"ge-t64-sea-dragon-display":     symbolicDiscs,
	"ge-t700-401c-display":          symbolicDiscs,
	"honda-k20c1-atom-display":      flywheelDemo,
	"klimov-rd-33-display":          symbolicDiscs,
	"klimov-tv3-117vma-display":     symbolicDiscs,
	"mercedes-f3-power-display":     flywheelDemo,
	"mercedes-om934-display":        truckDisplay,
	"paccar-mx13-display":           truckDisplay,
	"packard-mavis-v12-display":     flywheelDemo,
	"pwa-f100-eagle-display":        symbolicDiscs,
	"pwa-tf30-tomcat-display":       symbolicDiscs,
	"pwa-yf119-display":             symbolicDiscs,
	"rolls-royce-trent-900-display": symbolicDiscs,
	"saturn-al-31f-display":         symbolicDiscs,
	"saturn-al-41f1-display":        symbolicDiscs,
	"scania-dc13-display":           truckDisplay,
	"shadow-chevrolet-v8-display":   flywheelDemo,
	"soloviev-d30f6-display":        symbolicDiscs,
	"tumansky-r15b-300-display":     symbolicDiscs,
	"williams-f107-exhibit":         inertCasing,
	"xlr11-display":                 inertCasing,
	"xlr99-display":                 inertCasing,
}

// webbFloor is the parts and pieces of Webb built quick, which is the
// least a propulsion assembly that is not a simple display may have.
func webbFloor(t *testing.T) Maturity {
	t.Helper()
	webb, err := KindNamed("webb")
	if err != nil {
		t.Fatal(err)
	}
	reference, err := MakeWithComplexity(webb, sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	var measured Maturity
	measured.measure(reference)
	return measured
}

// TestSimpleDisplaysSitBelowTheFloor checks that every name in
// simpleDisplays is a propulsion assembly with fewer parts than Webb. A
// display that has grown to the floor leaves the list.
func TestSimpleDisplaysSitBelowTheFloor(t *testing.T) {
	floor := webbFloor(t)
	for name, reason := range simpleDisplays {
		row, found := propulsionBook()[name]
		if !found {
			t.Errorf("%s is listed as simple (%s) and is no assembly", name, reason)
			continue
		}
		made, err := MakeWithComplexity(kind{name: name, how: row}, sow(1), "quick")
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var receipt Maturity
		receipt.measure(made)
		if receipt.Parts >= floor.Parts {
			t.Errorf("%s has %d parts, which meets the floor of %d; take it off the list",
				name, receipt.Parts, floor.Parts)
		}
	}
}

func TestGadgetMechanismCensus(t *testing.T) {
	measured := webbFloor(t)
	t.Logf("Webb quick: %d parts, %d connected pieces", measured.Parts, measured.Pieces)
	for name, row := range propulsionBook() {
		reason, simple := simpleDisplays[name]
		t.Run(name, func(t *testing.T) {
			view, err := row.load()
			if err != nil {
				t.Fatal(err)
			}
			made, err := MakeWithComplexity(kind{name: name, how: row}, sow(1), "quick")
			if err != nil {
				t.Fatal(err)
			}
			var receipt Maturity
			receipt.measure(made)
			if simple {
				t.Logf("simple display, %s", reason)
			}
			if (receipt.Parts < measured.Parts && !simple) || receipt.Pieces != receipt.Parts {
				t.Fatalf("below Webb floor: %d parts %d pieces", receipt.Parts, receipt.Pieces)
			}
			var moving int
			poses := []time.Duration{0, 113 * time.Millisecond, -440 * time.Millisecond}
			for frame := range 48 {
				poses = append(poses, time.Duration(frame)*time.Second/24)
			}
			for i, part := range made.native {
				base := part.Motion.At(0)
				piece := view.parts[i]
				move := false
				for _, at := range poses {
					pose := part.Motion.At(at)
					move = move || pose != base
					for _, corner := range mechanismBoxCorners(part.Shape.Bounds()) {
						point := pose.Out(corner)
						if !insideMechanismBound(view.bounds, point) {
							t.Fatalf("%s escaped at %v: %v %v", piece.path, at, point, view.bounds)
						}
					}
				}
				if part.Motion.At(0) != base || move != piece.animated {
					t.Fatalf("%s replay or motion mismatch", piece.path)
				}
				if move {
					moving++
				}
			}
			if (moving == 0 && reason != inertCasing) || moving == receipt.Parts {
				t.Fatal("expected stationary housings and driven parts")
			}
			spec, err := readEmbeddedMechanism(row.file)
			if err != nil {
				t.Fatal(err)
			}
			for _, component := range []string{"cutaway", "exploded", spec.Parts[0].ID} {
				chosen, err := mechanismSelection(spec, component)
				if err != nil {
					t.Fatal(err)
				}
				built, err := chosen.madeAt(sow(1), "quick")
				if err != nil {
					t.Fatal(err)
				}
				if len(built.native) == 0 {
					t.Fatal("empty selected assembly")
				}
			}
			t.Logf("%d parts, %d pieces, %d motion-driven", receipt.Parts, receipt.Pieces, moving)
		})
	}
}

func insideMechanismBound(box maths.Box, p maths.Vec) bool {
	const slack = 1e-8
	return p.X >= box.Min.X-slack && p.X <= box.Max.X+slack &&
		p.Y >= box.Min.Y-slack && p.Y <= box.Max.Y+slack &&
		p.Z >= box.Min.Z-slack && p.Z <= box.Max.Z+slack
}

func TestGadgetMechanismCrankpinAndWristPinShareTheirSeats(t *testing.T) {
	for _, name := range []string{"toyota-2jz-gte", "nissan-l28et", "nissan-vr38dett-nismo", "nhra-top-fuel-500"} {
		t.Run(name, func(t *testing.T) {
			view, err := propulsionBook()[name].load()
			if err != nil {
				t.Fatal(err)
			}
			parts := map[string]mechanismPart{}
			for _, part := range view.parts {
				parts[part.path] = part
			}
			for path, big := range parts {
				root, ok := strings.CutSuffix(path, "/connecting-rod/big-end")
				if !ok {
					continue
				}
				label := strings.TrimPrefix(root, "cranktrain/")
				bank, station, _ := strings.Cut(label, "-cylinder-")
				journal, ok := parts["cranktrain/crankshaft/"+bank+"-pin-"+station]
				if !ok {
					t.Fatal("missing crankpin", path)
				}
				little := parts[root+"/connecting-rod/little-end"]
				wrist := parts[root+"/piston/wrist-pin"]
				length := little.frames[len(little.frames)-1].trans.Origin.Z
				for _, at := range []time.Duration{-370 * time.Millisecond, 0, 198 * time.Millisecond, 831 * time.Millisecond} {
					b, p, s, w := big.motion.At(at), journal.motion.At(at), little.motion.At(at), wrist.motion.At(at)
					if b.Origin.Sub(p.Origin).Len() > 1e-8 || s.Origin.Sub(w.Origin).Len() > 1e-8 ||
						math.Abs(b.Origin.Sub(s.Origin).Len()-length) > 1e-8 ||
						math.Abs(math.Abs(b.Orientation.Z.Dot(p.Orientation.Z))-1) > 1e-8 ||
						math.Abs(math.Abs(s.Orientation.Z.Dot(w.Orientation.Z))-1) > 1e-8 ||
						big.solid.Bore <= journal.solid.Radius || little.solid.Bore <= wrist.solid.Radius {
						t.Fatal("opened joint at", at, "for", path, b, p, s, w)
					}
				}
			}
		})
	}
}

func TestGadgetMechanismRejectsBrokenDeclarations(t *testing.T) {
	raw, err := propulsionProfiles.ReadFile("propulsion/toyota-2jz-gte.yaml")
	if err != nil {
		t.Fatal(err)
	}
	load := func(file string) ([]byte, error) { return propulsionProfiles.ReadFile("propulsion/" + file) }
	for _, no := range []struct{ old, new, reason string }{
		{"crank: {hz: 1}", "crank: {hz: 0}", "invalid drive"},
		{"kind: spin, drive: crank, ratio: 1", "kind: spin, drive: missing, ratio: 1", "unknown drive"},
		{"kind: spin, drive: crank, ratio: 1", "kind: spin, drive: crank, ratio: 0", "invalid spin"},
		{"kind: spin, drive: crank, ratio: 1", "kind: spin, drive: crank, rate: 1", "field rate not found"},
		{"id: crankshaft", "id: Crank/Shaft", "valid id"},
		{"on: cranktrain/crankshaft/flywheel", "on: cranktrain/no-such-shaft", "unknown instance"},
	} {
		changed := strings.Replace(string(raw), no.old, no.new, 1)
		if changed == string(raw) {
			t.Fatal("invalid test case", no.old)
		}
		if _, err := ReadGadgetAssemblyWithLibraries("test.yaml", []byte(changed), "cutaway", load); err == nil || !strings.Contains(err.Error(), no.reason) {
			t.Fatalf("expected %q, got %v", no.reason, err)
		}
	}
	if _, err := ReadGadgetAssemblyWithLibraries("test.yaml", raw, "cranktrain/no-such-shaft", load); err == nil {
		t.Fatal("accepted absent component")
	}
}

// stillAssembly is a structure with nothing that turns: a frame of posts.
const stillAssembly = `version: gadget-assembly/v1
name: still-frame
title: "A frame of posts"
sources: ["https://en.wikipedia.org/wiki/Pergola"]
geometry-notes: "Two posts and a beam, picked."
parts:
  - {id: post, at: [0, 1, 0], repeat: {count: 2, step: [2, 0, 0]}, solid: {kind: box, finish: board, size: [0.1, 2, 0.1]}}
  - {id: beam, at: [1, 2.05, 0], solid: {kind: box, finish: board, size: [2.2, 0.1, 0.1]}}
`

func TestGadgetAssemblyStandsStillWithoutDrives(t *testing.T) {
	if _, err := ReadGadgetAssemblyWithLibraries("still.yaml", []byte(stillAssembly), "assembled", nil); err != nil {
		t.Fatalf("a still assembly with no drives was refused: %v", err)
	}
	turning := strings.Replace(stillAssembly, "{id: beam,", "{id: beam, joint: {kind: spin, drive: wind, ratio: 1},", 1)
	if _, err := ReadGadgetAssemblyWithLibraries("still.yaml", []byte(turning), "assembled", nil); err == nil || !strings.Contains(err.Error(), "unknown drive") {
		t.Fatalf("a joint on a drive the profile does not have: want unknown drive, got %v", err)
	}
}

func TestOakIsSawnAlongEachSolidsLongestSide(t *testing.T) {
	for _, each := range []struct {
		solid mechanismSolid
		along maths.Vec
	}{
		{mechanismSolid{Kind: "box", Finish: "oak", Size: [3]float64{0.15, 2.6, 0.15}}, maths.V(0, 1, 0)},
		{mechanismSolid{Kind: "box", Finish: "weathered-oak", Size: [3]float64{60, 0.16, 0.1}}, maths.V(1, 0, 0)},
		{mechanismSolid{Kind: "box", Finish: "oak", Size: [3]float64{0.06, 0.12, 3.8}}, maths.V(0, 0, 1)},
		{mechanismSolid{Kind: "cylinder", Finish: "oak", Radius: 0.3, Length: 0.9}, maths.V(0, 0, 1)},
	} {
		worn := oaks[each.solid.Finish].sawn(each.solid)
		wood, ok := worn.Texture.(texture.Wood)
		if !ok {
			t.Fatalf("%v: no wood texture", each.solid)
		}
		if wood.Along != each.along {
			t.Fatalf("%v: grain along %v, want %v", each.solid, wood.Along, each.along)
		}
		if wood.Pith.Dot(each.along) != 0 || wood.Pith.Len() == 0 {
			t.Fatalf("%v: pith %v should sit off the piece, across its grain", each.solid, wood.Pith)
		}
	}
	if _, err := ReadGadgetAssemblyWithLibraries("still.yaml",
		[]byte(strings.ReplaceAll(stillAssembly, "finish: board", "finish: weathered-oak")), "assembled", nil); err != nil {
		t.Fatalf("weathered oak refused: %v", err)
	}
}

func TestGadgetMechanismMountsAndProvisionedPoses(t *testing.T) {
	raw, err := propulsionProfiles.ReadFile("propulsion/nissan-l28et.yaml")
	if err != nil {
		t.Fatal(err)
	}
	mounted := []byte(strings.Replace(string(raw), "\nmounts:\n", "\nmounts:\n  bench: {at: [1, 2, 3], rotate-deg: [90, 0, 0]}\n", 1))
	row, err := ReadGadgetAssemblyWithLibraries("checked.yaml", mounted, "cranktrain", func(file string) ([]byte, error) {
		return propulsionProfiles.ReadFile("propulsion/" + file)
	})
	if err != nil {
		t.Fatal(err)
	}
	provider, err := GadgetAssemblyProvider(row)
	if err != nil {
		t.Fatal(err)
	}
	first, err := provider.MountsAndBounds(-time.Second, time.Second)
	if err != nil || !first.BoundKnown || first.Mounts["bench"].Origin != maths.V(1, 2, 3) {
		t.Fatalf("missing mount: %+v %v", first, err)
	}
	delete(first.Mounts, "bench")
	second, err := provider.MountsAndBounds(0, 0)
	if err != nil || second.Mounts["bench"].Origin != maths.V(1, 2, 3) {
		t.Fatal("mounts leaked mutable state")
	}
	pose, err := provider.PoseAt(-time.Second / 8)
	if err != nil || len(pose.Parts) < 35 || !strings.HasPrefix(pose.Parts[0].MeshID, "cranktrain/") {
		t.Fatalf("unavailable leaf poses, %v", err)
	}
}

func TestGadgetMechanismPowerUnitShaftFrames(t *testing.T) {
	studies := map[string]string{
		"nissan-l28et":          "crank-output",
		"nissan-vr30ddtt":       "crank-output",
		"toyota-2jz-fse":        "crank-output",
		"nissan-vr38dett-nismo": "crank-output",
		"ge-lm2500":             "power-output",
		"pwc-pt6a-68":           "propeller-output",
		"double-mamba":          "aft-propeller-output",
		"ns-savannah":           "shaft-output-1",
		"arktika-ritm200":       "shaft-output-3",
	}
	for name, mount := range studies {
		t.Run(name, func(t *testing.T) {
			spec, err := readEmbeddedMechanism(propulsionBook()[name].file)
			if err != nil {
				t.Fatal(err)
			}
			whole, err := mechanismSelection(spec, "assembled")
			if err != nil {
				t.Fatal(err)
			}
			spread, err := mechanismSelection(spec, "exploded")
			if err != nil {
				t.Fatal(err)
			}
			const at = -173 * time.Millisecond
			start, err := whole.MountsAndBounds(0, 0)
			if err != nil {
				t.Fatal(err)
			}
			pose, err := whole.MountsAndBounds(at, 0)
			if err != nil {
				t.Fatal(err)
			}
			alternate, err := spread.MountsAndBounds(at, 0)
			if err != nil {
				t.Fatal(err)
			}
			shaft, found := pose.Mounts[mount]
			if !found || shaft.Scale != 1 || shaft.Origin.Sub(start.Mounts[mount].Origin).Len() > 1e-8 ||
				shaft.Orientation == start.Mounts[mount].Orientation || shaft.Origin.Sub(alternate.Mounts[mount].Origin).Len() > 1e-8 ||
				shaft.Orientation != alternate.Mounts[mount].Orientation {
				t.Fatalf("shaft %q must rotate in place and keep its installed reference across views", mount)
			}
		})
	}
}

func TestGadgetMechanismRotaryApexesFollowHousing(t *testing.T) {
	for name, chambers := range map[string]int{"mazda-13b-power-unit": 2, "mazda-20b-power-unit": 3} {
		t.Run(name, func(t *testing.T) {
			view, err := propulsionBook()[name].load()
			if err != nil {
				t.Fatal(err)
			}
			parts := make(map[string]mechanismPart, len(view.parts))
			for _, part := range view.parts {
				parts[part.path] = part
			}
			for chamber := 1; chamber <= chambers; chamber++ {
				prefix := fmt.Sprintf("chamber-%d/", chamber)
				housing := parts[prefix+"working-surface"]
				rotor := parts[prefix+"eccentric-orbit/rotor/body"]
				if housing.motion == nil || rotor.motion == nil {
					t.Fatal("missing housing or rotor", prefix)
				}
				for frame := -31; frame <= 31; frame++ {
					at := time.Duration(frame) * 57 * time.Millisecond
					fixed, moving := housing.motion.At(at), rotor.motion.At(at)
					for apex := range 3 {
						local := rotaryRadial(fullTurn * float64(apex) / 3)
						axis := fixed.Orientation.In(moving.Orientation.Out(local))
						angle := math.Atan2(axis.Y, axis.X)
						trace := axis.Scale(housing.solid.Radius).Add(rotaryRadial(3 * angle).Scale(housing.solid.Eccentric))
						point := fixed.In(moving.Out(local.Scale(rotor.solid.Radius)))
						clearance := axis.Scale(housing.solid.Radius - rotor.solid.Radius)
						if err := trace.Sub(point).Sub(clearance).Len(); err > 1e-8 {
							t.Fatalf("%sapex %d at %v differs from the housing trace by %g m", prefix, apex+1, at, err)
						}
					}
				}
			}
		})
	}
}

func TestGadgetMechanismRadialRodsFollowTheirInstalledPins(t *testing.T) {
	view, err := propulsionBook()["shvetsov-ash-73tk-power-unit"].load()
	if err != nil {
		t.Fatal(err)
	}
	parts := make(map[string]mechanismPart, len(view.parts))
	for _, part := range view.parts {
		parts[part.path] = part
	}
	for _, row := range []string{"front", "rear"} {
		crank := parts["crank-and-accessory-drive/shaft/"+row+"-crankpin"]
		for station := 1; station <= 9; station++ {
			prefix := row + "-row/"
			centre := crank
			if station > 1 {
				centre = parts[fmt.Sprintf("%smaster-pivot-%d/pin", prefix, station)]
			}
			wrist := parts[fmt.Sprintf("%sconnecting-rod-%d/wrist-eye", prefix, station)]
			piston := parts[fmt.Sprintf("%spiston-%d/wrist-pin", prefix, station)]
			eye := "articulation-eye"
			if station == 1 {
				eye = "crankpin-eye"
			}
			bigEnd := parts[fmt.Sprintf("%sconnecting-rod-%d/%s", prefix, station, eye)]
			if centre.motion == nil || wrist.motion == nil || piston.motion == nil || bigEnd.motion == nil {
				t.Fatalf("missing radial linkage at %s station %d", row, station)
			}
			for sample := -24; sample <= 24; sample++ {
				at := time.Duration(sample) * time.Second / 24
				if centre.motion.At(at).Origin.Sub(bigEnd.motion.At(at).Origin).Len() > 1e-7 ||
					wrist.motion.At(at).Origin.Sub(piston.motion.At(at).Origin).Len() > 1e-7 {
					t.Fatalf("%s station %d lost a rod end at %v", row, station, at)
				}
			}
		}
	}
}

func TestGadgetMechanismCrankWebsMeetJournals(t *testing.T) {
	const crank = "cranktrain/crankshaft/"
	for _, row := range propulsionBook() {
		view, err := row.load()
		if err != nil {
			t.Fatal(err)
		}
		parts := map[string]mechanismPart{}
		var mains []mechanismPart
		for _, part := range view.parts {
			parts[part.path] = part
			if strings.HasPrefix(part.path, crank+"main-journal-") {
				mains = append(mains, part)
			}
		}
		for _, pin := range view.parts {
			suffix, ok := strings.CutPrefix(pin.path, crank)
			bank, station, isPin := strings.Cut(suffix, "-pin-")
			if !ok || !isPin || bank == "shared" {
				continue
			}
			web, ok := parts[crank+bank+"-web-"+station]
			if !ok {
				t.Fatal("no outer web for", row.name, pin.path)
			}
			at := pin.motion.At(0)
			side := math.Copysign(1, web.motion.At(0).Origin.Z-at.Origin.Z)
			w := web.motion.At(0)
			contact := at.Out(maths.V(0, 0, side*pin.solid.Length*.49))
			local := w.In(contact)
			half := mechanismVec(web.solid.Size).Scale(.5)
			if !insideMechanismBound(maths.NewBox(half.Scale(-1), half), local) {
				t.Fatal(row.name, pin.path, "crankpin has no web overlap", local, half)
			}
			connected := false
			for _, main := range mains {
				placed := main.motion.At(0)
				lo := max(placed.Origin.Z-main.solid.Length/2, w.Origin.Z-half.Z)
				hi := min(placed.Origin.Z+main.solid.Length/2, w.Origin.Z+half.Z)
				if hi <= lo {
					continue
				}
				c := placed.Origin
				c.Z = (lo + hi) / 2
				connected = connected || insideMechanismBound(maths.NewBox(half.Scale(-1), half), w.In(c))
			}
			if !connected {
				t.Fatal(row.name, web.path, "does not reach a main journal")
			}
		}
	}
}

func TestGadgetMechanismNestedSpoolsHaveRadialClearance(t *testing.T) {
	var multiSpool int
	for _, row := range propulsionBook() {
		view, err := row.load()
		if err != nil {
			t.Fatal(err)
		}
		var shafts []mechanismPart
		for _, part := range view.parts {
			if strings.Count(part.path, "/") == 1 && strings.HasSuffix(part.path, "/drive-shaft") {
				shafts = append(shafts, part)
			}
		}
		if len(shafts) < 2 {
			continue
		}
		multiSpool++
		for _, outer := range shafts {
			op := outer.motion.At(0)
			for _, inner := range shafts {
				if outer.solid.Radius <= inner.solid.Radius {
					continue
				}
				ip := inner.motion.At(0)
				if math.Hypot(op.Origin.X-ip.Origin.X, op.Origin.Y-ip.Origin.Y) > 1e-9 ||
					outer.solid.Kind != "ring" || outer.solid.Bore <= inner.solid.Radius {
					t.Fatalf("%s: %s does not clear coaxial %s", row.name, outer.path, inner.path)
				}
				branch, _ := strings.CutSuffix(outer.path, "drive-shaft")
				for _, part := range view.parts {
					if !strings.HasPrefix(part.path, branch) || !strings.HasSuffix(part.path, "/disc") {
						continue
					}
					if part.solid.Kind != "ring" || part.solid.Bore <= inner.solid.Radius || part.solid.Bore >= outer.solid.Radius {
						t.Fatalf("%s: %s does not mount to its own spool around %s", row.name, part.path, inner.path)
					}
				}
			}
		}
	}
	if multiSpool == 0 {
		t.Fatal("no multi-spool assembly was checked")
	}
}
