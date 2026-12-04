package manufacture

import (
	"fmt"
	"slices"
	"sync/atomic"
	"time"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

const (
	rotatingAssembly = "rotating-assembly"
	shortBlock       = "short-block"
	longBlock        = "long-block"
	assembledEngine  = "assembled-engine"
	engineCutaway    = "assembly-cutaway"
)

// VEngineAssembly shares one crank and one scene clock across every cylinder.
// The view selects which stationary layers are fitted around the cranktrain.
type VEngineAssembly struct {
	layout vEngineLayout
	throw  VEngineThrow
	view   string
}

// NewVEngineAssembly makes a shared-crank assembly in the requested view.
func NewVEngineAssembly(spec VEngineDisplaySpec, view string) (VEngineAssembly, error) {
	switch view {
	case rotatingAssembly, shortBlock, longBlock, assembledEngine, engineCutaway:
	default:
		return VEngineAssembly{}, fmt.Errorf("unknown engine assembly %q", view)
	}
	mechanism, err := NewVEngineThrow(spec)
	if err != nil {
		return VEngineAssembly{}, err
	}
	fitSpec := *spec.RotatingThrow
	fitSpec.CrankPhasesDeg = slices.Clone(fitSpec.CrankPhasesDeg)
	fitSpec.FiringOrder = slices.Clone(fitSpec.FiringOrder)
	spec.RotatingThrow = &fitSpec
	spec.ExplodedCylinderBank = false
	layout := engineLayout(spec)
	layout.assembled = true
	if len(fitSpec.CrankPhasesDeg) != spec.Cylinders/2 {
		return VEngineAssembly{}, fmt.Errorf("engine assembly needs one crank phase for each throw")
	}
	for _, phase := range fitSpec.CrankPhasesDeg {
		if !(phase >= 0 && phase < crankRevolutionDeg) {
			return VEngineAssembly{}, fmt.Errorf("crank phase %g is outside [0, 360)", phase)
		}
	}
	if layout.pitch()/2-mechanism.cheekHalf < .23*layout.bore || layout.stroke > layout.bore {
		return VEngineAssembly{}, fmt.Errorf("engine assembly needs room for all main journals and a stroke within the liner layout")
	}
	if fitSpec.LeftCrankpinLeadDeg != 0 && mechanism.pitchHalf-mechanism.seatHalf <= .02*layout.bore {
		return VEngineAssembly{}, fmt.Errorf("split crankpins need space for the web between rod seats")
	}
	row := VEngineAssembly{layout: layout, throw: mechanism, view: view}
	if why := row.fit(row.sample(0)).FirstViolation(); why != "" {
		return VEngineAssembly{}, fmt.Errorf("engine assembly fit: %s", why)
	}
	return row, nil
}

// pinFrames locates both banks’ crank-pin reference frames at a cylinder station.
func (row VEngineAssembly) pinFrames(station int) [2]maths.Subspace {
	e := row.layout
	var pins [2]maths.Subspace
	for bank := range pins {
		phase := e.spec.RotatingThrow.pinPhaseDeg(station, bank) * maths.Degree
		pins[bank] = maths.NewSubspace(maths.V(0, 0, e.station(station)), maths.Rotation(maths.ZAxis, phase), 1)
	}
	return pins
}

// mainZ returns the axial position of a main bearing station.
func (row VEngineAssembly) mainZ(i int) float64 {
	return -row.layout.length()/2 + float64(i)*row.layout.pitch()
}

type vEngineSample struct {
	at     time.Duration
	crank  maths.Subspace
	throws [8]throwFrames
}

// sample evaluates the installed linkage frames at the supplied time.
func (row VEngineAssembly) sample(at time.Duration) vEngineSample {
	crank := maths.NewSubspace(maths.V(0, row.layout.crankAxisY(), 0), maths.Rotation(maths.ZAxis, throwAngle(at)), 1)
	frame := vEngineSample{at: at, crank: crank}
	for i := range row.layout.spec.Cylinders / 2 {
		frame.throws[i] = row.throw.framesUnder(crank, row.pinFrames(i))
	}
	return frame
}

// hasBlock reports whether this display includes the engine block.
func (row VEngineAssembly) hasBlock() bool { return row.view != rotatingAssembly }

// hasHeads reports whether the selected display includes the cylinder heads.
func (row VEngineAssembly) hasHeads() bool {
	return row.view == longBlock || row.view == assembledEngine || row.view == engineCutaway
}

// PoseAt returns the solved pose and fit across the selected engine assembly.
func (row VEngineAssembly) PoseAt(at time.Duration) (assembly.SolvedPose, error) {
	if row.throw.bore <= 0 {
		return assembly.SolvedPose{}, fmt.Errorf("engine assembly is uninitialized")
	}
	frame := row.sample(at)
	solved := assembly.SolvedPose{Time: at, Parts: []assembly.PosedPart{{MeshID: "crankshaft", Pose: frame.crank}}, Fit: row.fit(frame)}
	for i := range row.layout.spec.Cylinders / 2 {
		for bank, side := range []string{"left", "right"} {
			stem := fmt.Sprintf("%s-%d", side, i+1)
			solved.Parts = append(solved.Parts,
				assembly.PosedPart{MeshID: stem + "-rod", Pose: frame.throws[i][throwLeftRod+bank]},
				assembly.PosedPart{MeshID: stem + "-piston", Pose: frame.throws[i][throwLeftPiston+bank]})
		}
	}
	for _, group := range row.stationary() {
		solved.Parts = append(solved.Parts, assembly.PosedPart{MeshID: group.name, Pose: maths.Local()})
	}
	for _, rotor := range row.rotors() {
		solved.Parts = append(solved.Parts, assembly.PosedPart{MeshID: rotor.name, Pose: rotor.motion.At(at)})
	}
	if why := solved.Fit.FirstViolation(); why != "" {
		return solved, fmt.Errorf("engine assembly fit: %s", why)
	}
	return solved, nil
}

// MountsAndBounds gives an authored datum and an envelope that encloses
// the complete rotation, including samples spanning multiple cycles.
func (row VEngineAssembly) MountsAndBounds(t0, t1 time.Duration) (assembly.MountAndBounds, error) {
	e := row.layout
	if e.bore <= 0 || t1 < t0 {
		return assembly.MountAndBounds{}, fmt.Errorf("engine assembly needs a checked recipe and ordered interval")
	}
	b, end := e.bore, e.length()/2
	radial := row.throw.length + row.throw.radius + 1.18*b
	extent := maths.Box{
		Min: maths.V(-radial, e.crankAxisY()-radial, -end-.75*b),
		Max: maths.V(radial, e.crankAxisY()+radial, end+.8*b),
	}
	if row.hasBlock() {
		extraWidth, extraHeight, front, rear := 2.4*b, e.crankAxisY()+radial, .79*b, .83*b
		if row.view == assembledEngine {
			diameter := max(e.superchargerRadius(), e.superchargerOutletRadius(), e.turboCaseRadius())
			extraWidth = max(e.intakeX()+1.3*b, 2.3*b+2.6*diameter)
			extraHeight = max(5.7*b+e.stroke, 4.3*b+2.3*diameter)
			front, rear = 2.3*b+1.35*diameter, 1.9*b+diameter
		}
		extent = enclosing(extent, maths.Box{Min: maths.V(-extraWidth, 0, -end-front), Max: maths.V(extraWidth, extraHeight, end+rear)})
	}
	output := engineFrameAt(maths.V(0, 0, row.crankOutputZ())).Within(row.sample(t0).crank)
	mounts := map[string]maths.Subspace{"mount": maths.Local(), "crank-output": output}
	if row.hasBlock() {
		mounts["left-deck"], mounts["right-deck"] = e.headFrame(-1), e.headFrame(1)
	}
	return assembly.MountAndBounds{Mounts: mounts, Bounds: extent, BoundKnown: true}, nil
}

// extent uses the assembled mechanism’s conservative placement bounds.
func (row VEngineAssembly) extent(seed) (maths.Box, error) {
	bounds, err := row.MountsAndBounds(0, 0)
	return bounds.Bounds, err
}

// made builds the installed engine display at the default detail.
func (row VEngineAssembly) made(from seed) (good, error) { return row.madeAt(from, "quick") }

// madeAt builds the configured engine view with shared time-sampled motion.
func (row VEngineAssembly) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	bounds, err := row.extent(from)
	if err != nil {
		return good{}, err
	}
	output := good{extent: &bounds}
	makeLayer := func(name string, draw func(*gadgetAssembly)) ([]thing.Thing, error) {
		a := gadgetAssembly{instrumentAssembly: instrumentAssembly{
			fine: cut{around: int(spacecraftValue("sides-" + detail))}, object: good{dressed: gadgetFinishes()},
		}}
		dressThrow(&a)
		draw(&a)
		if a.trouble != nil {
			return nil, a.trouble
		}
		layers, err := a.object.things(maths.Local())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return layers, nil
	}
	crank, err := makeLayer("crankshaft", row.drawCrankshaft)
	if err != nil {
		return good{}, err
	}
	rod, err := makeLayer("connecting rod", row.throw.drawRod)
	if err != nil {
		return good{}, err
	}
	piston, err := makeLayer("piston", row.throw.drawPiston)
	if err != nil {
		return good{}, err
	}
	clock := &vEngineClock{engine: row}
	add := func(layers []thing.Thing, motion thing.Motion) {
		for _, layer := range layers {
			layer.Motion = motion
			output.native = append(output.native, layer)
		}
	}
	add(crank, vEngineMotion{clock: clock, part: throwCrank})
	for i := range row.layout.spec.Cylinders / 2 {
		for bank := range 2 {
			add(rod, vEngineMotion{clock: clock, station: i, part: throwLeftRod + bank})
			add(piston, vEngineMotion{clock: clock, station: i, part: throwLeftPiston + bank})
		}
	}
	for _, group := range row.stationary() {
		layers, err := makeLayer(group.name, group.draw)
		if err != nil {
			return good{}, err
		}
		output.native = append(output.native, layers...)
	}
	for _, rotor := range row.rotors() {
		layers, err := makeLayer(rotor.name, rotor.draw)
		if err != nil {
			return good{}, err
		}
		add(layers, rotor.motion)
	}
	return output, nil
}

type vEngineClock struct {
	engine VEngineAssembly
	last   atomic.Pointer[vEngineSample]
}

type vEngineMotion struct {
	clock         *vEngineClock
	station, part int
}

// At looks up a sampled part frame, recomputing the shared sample when time changes.
func (motion vEngineMotion) At(at time.Duration) maths.Subspace {
	frame := motion.clock.last.Load()
	if frame == nil || frame.at != at {
		sampled := motion.clock.engine.sample(at)
		frame = &sampled
		motion.clock.last.Store(frame)
	}
	if motion.part == throwCrank {
		return frame.crank
	}
	return frame.throws[motion.station][motion.part]
}
