package manufacture

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
	yaml "gopkg.in/yaml.v3"
)

const (
	delticLibrary = "propulsion/libraries/opposed-diesel-hardware.yaml"
	delticChord   = .76
	delticWrist   = .30 // local wrist-eye offset in both native rod templates
)

// The distinct sides a polygonal Deltic study can show in the studio.
const (
	MinDelticStudySides = 3
	MaxDelticStudySides = 12
)

type delticParts struct {
	liner, piston, fork, blade []mechanismNode
}

// PolygonalDeltic makes a static, portable cutaway concept from the packaged
// Deltic liner, piston and rod parts, and returns its checked native bounds.
func PolygonalDeltic(count int) ([]byte, maths.Box, error) {
	if count < MinDelticStudySides || count > MaxDelticStudySides {
		return nil, maths.Box{}, fmt.Errorf("choose three to twelve sides for the opposed-piston concept")
	}
	parts, err := delticLibraryParts()
	if err != nil {
		return nil, maths.Box{}, err
	}
	profile := makeDelticPolygon(count, parts)
	raw, err := yaml.Marshal(profile)
	if err != nil {
		return nil, maths.Box{}, err
	}
	kind, err := ReadGadgetAssembly("polygonal-opposed-piston", raw, "assembled")
	if err != nil {
		return nil, maths.Box{}, err
	}
	bounds, err := checkDelticPolygon(kind, count)
	if err != nil {
		return nil, maths.Box{}, err
	}
	return raw, bounds, nil
}

// delticLibraryParts loads the shared authored parts for the polygonal engine displays.
func delticLibraryParts() (delticParts, error) {
	raw, err := propulsionProfiles.ReadFile(delticLibrary)
	if err != nil {
		return delticParts{}, err
	}
	library, err := readGadgetLibrary(raw)
	if err != nil {
		return delticParts{}, err
	}
	parts := delticParts{
		liner:  slices.DeleteFunc(library.Templates["opposed-diesel-wet-liner"], func(node mechanismNode) bool { return node.Cover }),
		piston: library.Templates["opposed-diesel-piston"],
		fork:   library.Templates["opposed-fork-rod"],
		blade:  library.Templates["opposed-blade-rod"],
	}
	if len(parts.liner) == 0 || len(parts.piston) == 0 || len(parts.fork) == 0 || len(parts.blade) == 0 {
		return delticParts{}, fmt.Errorf("the packaged Deltic cutaway templates are incomplete")
	}
	return parts, nil
}

// makeDelticPolygon assembles the repeated corner and bank modules around a polygon.
func makeDelticPolygon(count int, parts delticParts) mechanismSpec {
	profile := mechanismSpec{
		Version: mechanismVersion,
		Name:    "polygonal-opposed-piston",
		Title:   fmt.Sprintf("%d-sided opposed-piston concept inspired by the Napier Deltic", count),
		Sources: []string{"https://github.com/janearc/slayer/blob/main/" + delticLibrary},
		GeometryNotes: "Original polygonal opposed-piston concept composed from Slayer's Napier Deltic cutaway parts. " +
			"The banks and journals form a static display of the arrangement. No historical, working-mechanism or operating claim.",
		// The assembly format requires a drive declaration even for a fixed pose.
		Drives: map[string]assembly.Drive{"display": {Hertz: 1}},
	}
	spots := make([]maths.Vec, count)
	radius := delticChord / (2 * math.Sin(math.Pi/float64(count)))
	for i := range count {
		sin, cos := math.Sincos(math.Pi/2 + 2*math.Pi*float64(i)/float64(count))
		spots[i] = maths.V(radius*cos, radius*sin, 0)
		profile.Parts = append(profile.Parts, delticCorner(i, spots[i]))
	}
	for i, start := range spots {
		profile.Parts = append(profile.Parts, delticBank(i, start, spots[(i+1)%count], parts))
	}
	return profile
}

// delticCorner places one crank module at a polygon vertex.
func delticCorner(index int, at maths.Vec) mechanismNode {
	return mechanismNode{ID: fmt.Sprintf("vertex-%02d", index+1), At: delticXYZ(at), Parts: []mechanismNode{
		{ID: "journal", Solid: &mechanismSolid{Kind: "cylinder", Finish: "steel", Radius: .0311, Length: .185}},
		{ID: "rear-carrier", At: [3]float64{0, 0, -.074}, Solid: &mechanismSolid{
			Kind: "ring", Finish: "fin", Radius: .134, Bore: .034, Length: .07}},
		{ID: "front-cap", At: [3]float64{0, 0, .099}, Solid: &mechanismSolid{
			Kind: "ring", Finish: "brass", Radius: .087, Bore: .034, Length: .026}},
	}}
}

// delticXYZ converts a local vector to the mechanism profile’s coordinate triple.
func delticXYZ(v maths.Vec) [3]float64 { return [3]float64{v.X, v.Y, v.Z} }

// delticBank connects two polygon vertices with an engine bank.
func delticBank(index int, start, end maths.Vec, parts delticParts) mechanismNode {
	chord := end.Sub(start)
	yaw := math.Atan2(chord.Y, chord.X) / maths.Degree
	direction := chord.Unit()
	center := start.Add(end).Scale(.5)
	return mechanismNode{ID: fmt.Sprintf("bank-%02d", index+1), Parts: []mechanismNode{
		{ID: "liner", At: delticXYZ(center), Rotate: [3]float64{-90, 0, yaw - 90}, Parts: parts.liner},
		delticBankEnd("start", start, direction, yaw, parts.fork, parts.piston),
		delticBankEnd("end", end, direction.Scale(-1), yaw+180, parts.blade, parts.piston),
	}}
}

// delticBankEnd places the rod and piston components at one end of a bank.
func delticBankEnd(id string, vertex, direction maths.Vec, yaw float64, rod, piston []mechanismNode) mechanismNode {
	align := [3]float64{0, 90, yaw}
	wrist := vertex.Add(direction.Scale(delticWrist))
	return mechanismNode{ID: id, Parts: []mechanismNode{
		{ID: "rod", At: delticXYZ(vertex), Rotate: align, Parts: rod},
		{ID: "piston", At: delticXYZ(wrist), Rotate: align, Parts: piston},
	}}
}

// checkDelticPolygon checks the full polygon assembly and returns its measured bounds.
func checkDelticPolygon(kind Kind, count int) (maths.Box, error) {
	provider, err := GadgetAssemblyProvider(kind)
	if err != nil {
		return maths.Box{}, err
	}
	pose, err := provider.PoseAt(0)
	if err != nil {
		return maths.Box{}, err
	}
	leaves := make(map[string]maths.Subspace, len(pose.Parts))
	liners, crowns, journals := 0, 0, 0
	for _, part := range pose.Parts {
		leaves[part.MeshID] = part.Pose
		switch {
		case strings.HasSuffix(part.MeshID, "/liner/chamber-wall"):
			liners++
		case strings.HasSuffix(part.MeshID, "/piston/crown"):
			crowns++
		case strings.HasSuffix(part.MeshID, "/journal"):
			journals++
		}
	}
	if liners != count || crowns != 2*count || journals != count {
		return maths.Box{}, fmt.Errorf("native polygon has %d banks, %d piston crowns and %d journals, want %d banks", liners, crowns, journals, count)
	}
	for i := range count {
		if err := checkDelticBank(leaves, i, (i+1)%count); err != nil {
			return maths.Box{}, err
		}
	}
	fit, err := provider.MountsAndBounds(0, 0)
	if err != nil {
		return maths.Box{}, err
	}
	if !fit.BoundKnown || !mechanismVector(delticXYZ(fit.Bounds.Min)) || !mechanismVector(delticXYZ(fit.Bounds.Max)) {
		return maths.Box{}, fmt.Errorf("the native polygon has no finite framing bounds")
	}
	return fit.Bounds, nil
}

// checkDelticBank checks the fit between one bank’s opposing endpoints.
func checkDelticBank(leaves map[string]maths.Subspace, from, to int) error {
	const tol = 1e-8
	bank := fmt.Sprintf("bank-%02d/", from+1)
	a := leaves[fmt.Sprintf("vertex-%02d/journal", from+1)].Origin
	b := leaves[fmt.Sprintf("vertex-%02d/journal", to+1)].Origin
	direction := b.Sub(a).Unit()
	liner := leaves[bank+"liner/chamber-wall"]
	left, right := leaves[bank+"start/piston/crown"], leaves[bank+"end/piston/crown"]
	if math.Abs(b.Sub(a).Len()-delticChord) > tol || liner.Origin.Sub(a.Add(b).Scale(.5)).Len() > tol ||
		liner.Orientation.Z.Dot(direction) < 1-tol || left.Orientation.Z.Dot(direction) < 1-tol ||
		right.Orientation.Z.Dot(direction) > -1+tol || right.Origin.Sub(left.Origin).Dot(direction) < .01 {
		return fmt.Errorf("native bank %d failed its adjacent-journal, liner or opposed-crown check", from+1)
	}
	for _, end := range []string{"start", "end"} {
		pin, pinOK := leaves[bank+end+"/piston/wrist-pin"]
		eye, eyeOK := leaves[bank+end+"/rod/wrist-eye"]
		if !pinOK || !eyeOK || pin.Origin.Sub(eye.Origin).Len() > tol || math.Abs(pin.Orientation.Z.Dot(eye.Orientation.Z)) < 1-tol {
			return fmt.Errorf("native bank %d has an open %s wrist connection", from+1, end)
		}
	}
	return nil
}
