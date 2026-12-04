package manufacture

import (
	"fmt"

	"github.com/janearc/slayer/gadgets/assembly"
	yaml "gopkg.in/yaml.v3"
)

// MaxRotaryStudyRotors is the largest checked axial cutaway layout.
const MaxRotaryStudyRotors = 36

const (
	rotaryStudyDrive  = "display-drive"
	rotaryStudyPitch  = .126
	rotaryEndOffset   = .102
	rotaryEndBearing  = .030
	rotaryShaftRadius = .019
)

// BuildRotaryStudy encodes a single native axial Wankel-inspired cutaway
// sharing one display shaft. The display phasing is illustrative.
func BuildRotaryStudy(count int) ([]byte, error) {
	if count < 1 || count > MaxRotaryStudyRotors {
		return nil, fmt.Errorf("the rotary study supports 1 to %d rotors", MaxRotaryStudyRotors)
	}
	last := rotaryStation(count-1, count)
	ends := last + rotaryEndOffset
	length := 2 * (ends + .04)
	shaft := mechanismNode{ID: "shared-shaft",
		Joint: &mechanismJoint{Kind: "spin", Drive: rotaryStudyDrive},
		Solid: &mechanismSolid{Kind: "cylinder", Finish: "steel", Radius: rotaryShaftRadius, Length: length}}
	parts := []mechanismNode{
		rotaryStudyBox("base-skid", "dark", [3]float64{0, -.204, 0}, [3]float64{.310, .035, length + .018}),
		rotaryStudyBox("skid-rail-left", "fin", [3]float64{-.119, -.178, 0}, [3]float64{.033, .032, length}),
		rotaryStudyBox("skid-rail-right", "fin", [3]float64{.119, -.178, 0}, [3]float64{.033, .032, length}),
		shaft, rotaryStudyEnd("front-end-support", -ends), rotaryStudyEnd("rear-end-support", ends),
	}
	for i := range count {
		parts = append(parts, rotaryStudyModule(i, count))
	}
	return yaml.Marshal(mechanismSpec{
		Version: mechanismVersion, Name: "rotary-study",
		Title:   fmt.Sprintf("%d-rotor axial Wankel cutaway concept", count),
		Sources: []string{"https://github.com/janearc/slayer"},
		GeometryNotes: "One axial visual assembly from Slayer's three-apex rotors and sectioned epitrochoid housings. " +
			"A common shaft carries eccentric display journals between two end supports. The spaces between housings and the open casing are for inspection. " +
			"Display motion is illustrative. The layout carries no clearance, combustion, fabrication or operating qualification.",
		Drives: map[string]assembly.Drive{rotaryStudyDrive: {Hertz: .45}},
		Parts:  parts,
	})
}

// rotaryStation centres the array of rotary modules on the display axis.
func rotaryStation(i, count int) float64 {
	return (float64(i) - float64(count-1)/2) * rotaryStudyPitch
}

// rotaryStudyBox encodes a placed display box using the named finish.
func rotaryStudyBox(id, finish string, at, size [3]float64) mechanismNode {
	return mechanismNode{ID: id, At: at, Solid: &mechanismSolid{Kind: "box", Finish: finish, Size: size}}
}

// rotaryStudyEnd places the stand end at its axial position.
func rotaryStudyEnd(id string, z float64) mechanismNode {
	return mechanismNode{ID: id, At: [3]float64{0, 0, z}, Parts: []mechanismNode{
		{ID: "bearing", Solid: &mechanismSolid{Kind: "ring", Finish: "brass", Radius: .052, Bore: .020, Length: rotaryEndBearing}},
		rotaryStudyBox("foot", "casting", [3]float64{0, -.112, 0}, [3]float64{.111, .155, .048}),
	}}
}

// rotaryStudyModule builds one station of the repeated rotary mechanism.
func rotaryStudyModule(index, count int) mechanismNode {
	const (
		rotorRadius, eccentric = .105, .015
		rotorBore              = .029
	)
	phase := 360 * float64(index) / float64(count)
	counter := -2.0 / 3
	housing := mechanismNode{ID: "housing", Solid: &mechanismSolid{
		Kind: "rotary-housing", Finish: "copper", Radius: rotorRadius + .001,
		Eccentric: eccentric, Wall: .016, Length: .065, SweepDeg: 220,
	}}
	seat := rotaryStudyBox("pedestal", "casting", [3]float64{-.023, -.146, 0}, [3]float64{.126, .090, .063})
	rotor := mechanismNode{ID: "rotor", Solid: &mechanismSolid{
		Kind: "rotary-rotor", Finish: "steel", Radius: rotorRadius, Bore: rotorBore, Length: .047,
	}}
	turn := mechanismNode{ID: "rotor-turn", At: [3]float64{eccentric, 0, 0},
		Joint: &mechanismJoint{Kind: "spin", Drive: rotaryStudyDrive, Ratio: &counter, PhaseDeg: counter * phase},
		Parts: []mechanismNode{rotor}}
	journal := mechanismNode{ID: "eccentric-journal", At: [3]float64{eccentric, 0, 0}, Solid: &mechanismSolid{
		Kind: "cylinder", Finish: "brass", Radius: .028, Length: .066,
	}}
	orbit := mechanismNode{ID: "eccentric-orbit",
		Joint: &mechanismJoint{Kind: "spin", Drive: rotaryStudyDrive, PhaseDeg: phase}, Parts: []mechanismNode{turn, journal}}
	return mechanismNode{ID: fmt.Sprintf("module-%d", index+1), At: [3]float64{0, 0, rotaryStation(index, count)},
		Parts: []mechanismNode{housing, seat, orbit}}
}
