package manufacture

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/janearc/slayer/gadgets/assembly"
	yaml "gopkg.in/yaml.v3"
)

// TurbineExhibit describes the visible rows on a slow-turning display shaft.
type TurbineExhibit struct {
	RotorBlades  []int  `json:"rotor_blades"`
	StatorVanes  []int  `json:"stator_vanes"`
	Finish       string `json:"finish"`
	RowSpacingMM int    `json:"row_spacing_mm"`
}

// Mechanism builds and checks a new gadget-assembly/v1 exhibit.
func (d TurbineExhibit) Mechanism() ([]byte, error) {
	if len(d.RotorBlades) < 1 || len(d.RotorBlades) > 4 || len(d.StatorVanes) != len(d.RotorBlades) {
		return nil, fmt.Errorf("choose 1 to 4 stages and give each one a rotor blade count and a stator vane count")
	}
	for _, row := range [][]int{d.RotorBlades, d.StatorVanes} {
		for _, count := range row {
			if count < 5 || count > 32 {
				return nil, fmt.Errorf("choose 5 to 32 visible blades or vanes for each row")
			}
		}
	}
	if !slices.Contains([]string{"copper", "steel", "fin"}, d.Finish) || d.RowSpacingMM < 120 || d.RowSpacingMM > 300 {
		return nil, fmt.Errorf("choose copper, steel, or fin and a stage spacing of 120 to 300 millimetres")
	}
	spec := mechanismSpec{
		Version: mechanismVersion, Name: "studio-turbine", Title: "Turbine inspection exhibit",
		Sources:       []string{"https://github.com/janearc/slayer"},
		GeometryNotes: "Original display proportions. Separate stationary vane rows and exposed rotor rows share an axis. The shaft turns slowly for inspection.",
		Drives:        map[string]assembly.Drive{"inspection": {Hertz: 0.25}},
	}
	spacing := float64(d.RowSpacingMM) / 1000
	length := spacing * float64(len(d.RotorBlades))
	ratio := 1.0
	rotor := mechanismNode{ID: "rotor", Joint: &mechanismJoint{Kind: "spin", Drive: "inspection", Ratio: &ratio},
		Parts: []mechanismNode{{ID: "shaft", Solid: &mechanismSolid{Kind: "cylinder", Finish: "steel", Radius: 0.061, Length: length + 0.20}}}}
	stator := mechanismNode{ID: "stator", Cover: true, Spread: [3]float64{0, 0.15, 0}}
	for i, blades := range d.RotorBlades {
		z := -length/2 + (float64(i)+0.25)*spacing
		hub := mechanismNode{ID: "hub", Solid: &mechanismSolid{Kind: "cylinder", Finish: "steel", Radius: 0.125, Length: 0.05}}
		row := mechanismNode{ID: fmt.Sprintf("stage-%d", i+1), At: [3]float64{0, 0, z},
			Parts: []mechanismNode{hub, turbineExhibitRow("blade", blades, d.Finish, 33, 0.115, 0.195)}}
		rotor.Parts = append(rotor.Parts, row)
		ring := mechanismNode{ID: "carrier", Solid: &mechanismSolid{Kind: "ring", Finish: "casting",
			Radius: 0.347, Bore: 0.321, Length: 0.040}}
		stator.Parts = append(stator.Parts, mechanismNode{ID: row.ID, At: [3]float64{0, 0, z + spacing/2},
			Parts: []mechanismNode{ring, turbineExhibitRow("vane", d.StatorVanes[i], "dark", -29, 0.154, 0.175)}})
	}
	spec.Parts = []mechanismNode{rotor, stator}
	raw, err := yaml.Marshal(spec)
	if err == nil {
		err = d.checkPose(raw)
	}
	return raw, err
}

// turbineExhibitRow constructs a repeated blade row using its authored pitch, root and span.
func turbineExhibitRow(id string, count int, finish string, pitch, root, span float64) mechanismNode {
	return mechanismNode{ID: id, At: [3]float64{0, root, 0}, Rotate: [3]float64{0, pitch, 0},
		Repeat: &mechanismRepeat{Count: count, TurnDeg: 360 / float64(count)},
		Solid:  &mechanismSolid{Kind: "blade", Finish: finish, Size: [3]float64{0.018, span, 0.070}, Taper: 0.68}}
}

// Check every requested blade by its solved identity at two inspection poses.
func (d TurbineExhibit) checkPose(raw []byte) error {
	kind, err := ReadGadgetAssembly("engine.mechanism.yaml", raw, "assembled")
	if err != nil {
		return err
	}
	provider, known, err := gadgetAssemblyView(kind)
	if err != nil || !known {
		return fmt.Errorf("open the assembled turbine geometry: %v", err)
	}
	if err := d.checkBladeSeats(provider); err != nil {
		return err
	}
	start, err := provider.PoseAt(0)
	if err != nil {
		return err
	}
	turn, err := provider.PoseAt(time.Second)
	if err != nil {
		return err
	}
	poses := func(solved assembly.SolvedPose) map[string]assembly.PosedPart {
		result := make(map[string]assembly.PosedPart, len(solved.Parts))
		for _, part := range solved.Parts {
			result[part.MeshID] = part
		}
		return result
	}
	first, next := poses(start), poses(turn)
	for _, row := range []struct {
		parent, leaf string
		counts       []int
		turns        bool
	}{{"rotor", "blade", d.RotorBlades, true}, {"stator", "vane", d.StatorVanes, false}} {
		for i, count := range row.counts {
			for j := range count {
				id := fmt.Sprintf("%s/stage-%d/%s-%d", row.parent, i+1, row.leaf, j+1)
				before, ok := first[id]
				after, found := next[id]
				if !ok || !found || (before.Pose.Origin != after.Pose.Origin) != row.turns {
					return fmt.Errorf("unexpected solved inspection motion for %s", id)
				}
			}
		}
	}
	return nil
}

// The blade constructor measures span from its root. Inspect the meshed
// radial extent at each stage so a row cannot float off its hub or ring.
func (d TurbineExhibit) checkBladeSeats(view mechanismView) error {
	parts := make(map[string]mechanismPart, len(view.parts))
	for _, part := range view.parts {
		parts[part.path] = part
	}
	radii := func(part mechanismPart) (float64, float64) {
		near, far := math.Inf(1), 0.0
		frame := part.motion.At(0)
		for _, triangle := range part.solid.skin(cut{around: 24}) {
			for _, vertex := range triangle {
				p := frame.Out(vertex)
				r := math.Hypot(p.X, p.Y)
				near, far = min(near, r), max(far, r)
			}
		}
		return near, far
	}
	for i := range d.RotorBlades {
		rotor := fmt.Sprintf("rotor/stage-%d/", i+1)
		stator := fmt.Sprintf("stator/stage-%d/", i+1)
		hub, ring := parts[rotor+"hub"].solid, parts[stator+"carrier"].solid
		blade, bladeOK := parts[rotor+"blade-1"]
		vane, vaneOK := parts[stator+"vane-1"]
		if !bladeOK || !vaneOK {
			return fmt.Errorf("stage %d lacks a rotor blade or a stator vane", i+1)
		}
		root, tip := radii(blade)
		inside, outside := radii(vane)
		if root >= hub.Radius || tip <= hub.Radius || tip >= ring.Bore ||
			inside <= hub.Radius || outside <= ring.Bore || outside >= ring.Radius {
			return fmt.Errorf("stage %d blade roots or vane tips miss their seats", i+1)
		}
	}
	return nil
}
