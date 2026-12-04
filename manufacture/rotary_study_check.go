package manufacture

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/janearc/slayer/maths"
)

// RotaryStudyBounds checks the counted axial assembly using the same native
// geometry, poses and extents that drawing uses.
func RotaryStudyBounds(raw []byte, count int) (maths.Box, error) {
	kind, err := ReadGadgetAssembly("rotary-study", raw, "assembled")
	if err != nil {
		return maths.Box{}, err
	}
	view, _, err := gadgetAssemblyView(kind)
	if err != nil {
		return maths.Box{}, err
	}
	parts := make(map[string]mechanismPart, len(view.parts))
	var rotors, housings, cylinders int
	for _, part := range view.parts {
		parts[part.path] = part
		switch {
		case strings.HasSuffix(part.path, "/rotor"):
			rotors++
		case strings.HasSuffix(part.path, "/housing"):
			housings++
		case part.path == "shared-shaft":
			cylinders++
		}
	}
	if rotors != count || housings != count || cylinders != 1 {
		return maths.Box{}, fmt.Errorf("native rotary assembly has %d rotors, %d housings and %d shared shafts, want %d rotors and housings and one shaft", rotors, housings, cylinders, count)
	}
	shaft := parts["shared-shaft"]
	if shaft.solid.Kind != "cylinder" || shaft.solid.Radius <= 0 || shaft.solid.Length <= 0 {
		return maths.Box{}, fmt.Errorf("the shared shaft is not one continuous native cylinder")
	}
	for _, at := range [...]time.Duration{0, time.Second / 4} {
		if err := checkRotaryConnections(parts, shaft, count, at); err != nil {
			return maths.Box{}, err
		}
	}
	return view.bounds, nil
}

// checkRotaryConnections checks the assembled station connections against the sampled common shaft.
func checkRotaryConnections(parts map[string]mechanismPart, shaft mechanismPart, count int, at time.Duration) error {
	const tol = 1e-8
	axis := shaft.motion.At(at)
	if axis.Origin.Len() > tol || axis.Orientation.Z.Sub(maths.ZAxis).Len() > tol {
		return fmt.Errorf("the shared shaft does not follow the centre of the axial stack")
	}
	endZ := rotaryStation(count-1, count) + rotaryEndOffset
	for i, name := range []string{"front-end-support/bearing", "rear-end-support/bearing"} {
		bearing, ok := parts[name]
		expected := maths.V(0, 0, float64(2*i-1)*endZ)
		if !ok || bearing.solid.Kind != "ring" || bearing.solid.Bore < shaft.solid.Radius ||
			bearing.motion.At(at).Origin.Sub(expected).Len() > tol || !rotaryOnShaft(bearing, shaft, axis, at) {
			return fmt.Errorf("the shared shaft does not pass through its %s", name)
		}
	}
	for index := range count {
		if err := checkRotaryStation(parts, shaft, axis, index, count, at); err != nil {
			return err
		}
	}
	return nil
}

// rotaryOnShaft checks whether the part lies on the referenced shaft axis.
func rotaryOnShaft(part, shaft mechanismPart, axis maths.Subspace, at time.Duration) bool {
	const tol = 1e-8
	pose := part.motion.At(at)
	return pose.Orientation.Z.Sub(axis.Orientation.Z).Len() < tol &&
		math.Abs(axis.In(pose.Origin).Z)+part.solid.Length/2 <= shaft.solid.Length/2+tol
}

// checkRotaryStation verifies the parts and alignment of one sampled rotary station.
func checkRotaryStation(parts map[string]mechanismPart, shaft mechanismPart, axis maths.Subspace,
	index, count int, at time.Duration) error {
	const tol = 1e-8
	stem := fmt.Sprintf("module-%d/", index+1)
	housing, housingOK := parts[stem+"housing"]
	journal, journalOK := parts[stem+"eccentric-orbit/eccentric-journal"]
	rotor, rotorOK := parts[stem+"eccentric-orbit/rotor-turn/rotor"]
	if !housingOK || !journalOK || !rotorOK || housing.solid.Kind != "rotary-housing" || housing.solid.SweepDeg == 0 ||
		journal.solid.Kind != "cylinder" || rotor.solid.Kind != "rotary-rotor" {
		return fmt.Errorf("rotary station %d is missing its sectioned housing, journal or rotor", index+1)
	}
	p, q := journal.motion.At(at), rotor.motion.At(at)
	offset := axis.In(p.Origin)
	expected := maths.V(0, 0, rotaryStation(index, count))
	if housing.motion.At(at).Origin.Sub(expected).Len() > tol || math.Abs(offset.Z-expected.Z) > tol ||
		!rotaryOnShaft(housing, shaft, axis, at) || !rotaryOnShaft(journal, shaft, axis, at) ||
		math.Hypot(offset.X, offset.Y) >= shaft.solid.Radius+journal.solid.Radius ||
		p.Origin.Sub(q.Origin).Len() > tol || p.Orientation.Z.Sub(q.Orientation.Z).Len() > tol ||
		journal.solid.Radius > rotor.solid.Bore || journal.solid.Length < rotor.solid.Length {
		return fmt.Errorf("rotary station %d is not connected by its eccentric journal to the shared shaft at %s", index+1, at)
	}
	return nil
}
