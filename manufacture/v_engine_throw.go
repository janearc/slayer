package manufacture

import (
	"fmt"
	"math"
	"sync/atomic"
	"time"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

const (
	throwCrank = iota
	throwLeftRod
	throwRightRod
	throwLeftPiston
	throwRightPiston
	throwFixture
	throwPartCount
)

var throwMeshIDs = [throwPartCount]string{
	"crank", "left-rod", "right-rod", "left-piston", "right-piston", "fixture",
}

const (
	throwPinRadius   = .130
	throwBigBore     = .136
	throwWristRadius = .066
	throwSmallBore   = .071
	throwSmallHalf   = .057
	throwWristHalf   = .287
	throwWristDepth  = .38
	throwBossRadius  = .073
	throwBossHalf    = .075
	throwBossOffset  = .205
	throwMainRadius  = .115
)

// VEngineThrow is a display of two crank-slider linkages sharing one throw.
// Its frame stays with the fixture; parts sample one turn per second.
type VEngineThrow struct {
	bore, radius, length, angle    float64
	cheekHalf, seatHalf, pitchHalf float64
}

// NewVEngineThrow makes the shared crank and two linkages from a display specification.
func NewVEngineThrow(spec VEngineDisplaySpec) (VEngineThrow, error) {
	if err := spec.check(); err != nil {
		return VEngineThrow{}, err
	}
	p := spec.RotatingThrow
	if p == nil {
		return VEngineThrow{}, fmt.Errorf("rotating throw needs a rotating-throw layout in the engine recipe")
	}
	b, r := spec.BoreMM/1000, spec.StrokeMM/2000
	one := VEngineThrow{bore: b, radius: r, length: r + 1.05*b, angle: spec.BankAngleDeg * maths.Degree / 2,
		cheekHalf: p.CheekSpacingMM / 2000, seatHalf: p.RodSeatWidthMM / 2000, pitchHalf: p.BankStaggerMM / 2000}
	// The rod exceeds the maximum transverse crank offset at every angle.
	// All cylindrical pairs remain coaxial and retain their axial seats.
	if failed := one.fit(one.frames(0)).FirstViolation(); failed != "" {
		return VEngineThrow{}, fmt.Errorf("rotating throw fit: %s", failed)
	}
	return one, nil
}

// centre sets the crank axis above the base with room for the throw.
func (one VEngineThrow) centre() maths.Vec { return maths.V(0, one.radius+.5*one.bore, 0) }

type throwFrames [throwPartCount]maths.Subspace

// frames places one crank and its two connected piston trains at the sampled time.
func (one VEngineThrow) frames(at time.Duration) throwFrames {
	crank := maths.NewSubspace(one.centre(), maths.Rotation(maths.ZAxis, throwAngle(at)), 1)
	return one.framesUnder(crank, [2]maths.Subspace{})
}

// throwAngle converts the drive’s one-second repeating phase into a signed angle.
func throwAngle(at time.Duration) float64 {
	// Reduce time before conversion to floating point, including for backwards
	// samples and long scenes. The display drive repeats exactly every second.
	phase := at % time.Second
	if phase < 0 {
		phase += time.Second
	}
	return fullTurn*float64(phase)/float64(time.Second) + .22
}

// framesUnder solves the two piston positions from their crank-pin frames.
func (one VEngineThrow) framesUnder(crank maths.Subspace, pins [2]maths.Subspace) throwFrames {
	frames := throwFrames{throwCrank: crank}
	for bank, side := range []float64{-1, 1} {
		pin := pins[bank].Within(crank)
		z := side * one.pitchHalf
		axis := maths.Rotation(maths.ZAxis, -side*one.angle)
		rail := pin.Origin.Add(maths.V(0, 0, z))
		big := pin.Out(maths.V(0, one.radius, z))
		dir := axis.Out(maths.YAxis)
		delta := big.Sub(rail)
		along := delta.Dot(dir)
		across := delta.Sub(dir.Scale(along)).Len()
		travel := along + math.Sqrt((one.length-across)*(one.length+across))
		wrist := rail.Add(dir.Scale(travel))
		rodAxis := wrist.Sub(big).Unit()
		rodTurn := maths.Orientation{X: rodAxis.Cross(maths.ZAxis), Y: rodAxis, Z: maths.ZAxis}
		frames[throwLeftRod+bank] = maths.NewSubspace(big, rodTurn, 1)
		frames[throwLeftPiston+bank] = maths.NewSubspace(wrist, axis, 1)
	}
	return frames
}

const engineFitPos, engineFitAngle = 1e-5, 1e-4

// engineFitTolerance returns the positional and angular limits used by the engine joints.
func engineFitTolerance() assembly.FrameTolerance {
	return assembly.FrameTolerance{MaxPosErrM: engineFitPos, MaxAngleRad: engineFitAngle}
}

type throwLinkage struct {
	rod, piston *assembly.Node
}

// addLinkage attaches both banks’ connecting rods and pistons to the crank assembly.
func (one VEngineThrow) addLinkage(train, crank *assembly.Node, frames throwFrames, pins [2]maths.Subspace, namePrefix string) [2]throwLinkage {
	tol := engineFitTolerance()
	var linkages [2]throwLinkage
	for bank, side := range []float64{-1, 1} {
		name, z := namePrefix+[]string{"left", "right"}[bank], side*one.pitchHalf
		seat := cylinderAttachment(maths.V(0, one.radius, z), assembly.Pin, throwPinRadius*one.bore, one.seatHalf)
		seat.Frame = seat.Frame.Within(pins[bank])
		crank.Attachments[name+"-seat"] = seat
		rod := &assembly.Node{Name: name + "-rod", Frame: frames[throwLeftRod+bank],
			Attachments: map[string]assembly.Attachment{
				"big-end":   cylinderAttachment(maths.Vec{}, assembly.Bore, throwBigBore*one.bore, one.seatHalf),
				"small-end": cylinderAttachment(maths.V(0, one.length, 0), assembly.Bore, throwSmallBore*one.bore, throwSmallHalf*one.bore),
			}}
		piston := one.pistonNode(name, frames[throwLeftPiston+bank], tol)
		linkages[bank] = throwLinkage{rod: rod, piston: piston}
		train.Children = append(train.Children, rod, piston)
		train.Mates = append(train.Mates,
			assembly.Mate{Name: name + "-crankpin", A: assembly.AttachmentRef{Child: crank.Name, Name: name + "-seat"},
				B: assembly.AttachmentRef{Child: rod.Name, Name: "big-end"}, Tolerance: tol, EngagementM: 2*one.seatHalf - engineFitPos/10},
			assembly.Mate{Name: name + "-wrist", A: assembly.AttachmentRef{Child: piston.Name, Name: "wrist"},
				B: assembly.AttachmentRef{Child: rod.Name, Name: "small-end"}, Tolerance: tol, EngagementM: 2*throwSmallHalf*one.bore - engineFitPos/10})
	}
	return linkages
}

// fit checks the rod and piston attachments in the solved frames.
func (one VEngineThrow) fit(frames throwFrames) assembly.FitReport {
	tol := engineFitTolerance()
	crank := &assembly.Node{Name: "crank", Frame: frames[throwCrank], Attachments: map[string]assembly.Attachment{}}
	train := &assembly.Node{Name: "cranktrain", Children: []*assembly.Node{crank},
		Attachments: map[string]assembly.Attachment{"datum": {}}}
	one.addLinkage(train, crank, frames, [2]maths.Subspace{}, "")
	fixture := &assembly.Node{Name: "fixture", Attachments: map[string]assembly.Attachment{"mount": {}}}
	root := &assembly.Node{Name: "throw", Children: []*assembly.Node{train, fixture},
		Exported: []assembly.ExportedAttachment{
			{Name: "mount", Child: assembly.AttachmentRef{Child: "fixture", Name: "mount"},
				Tolerance: assembly.Tolerance{FrameTolerance: tol}},
		},
		Mates: []assembly.Mate{
			{Name: "fixture-datum", A: assembly.AttachmentRef{Child: "fixture", Name: "mount"},
				B: assembly.AttachmentRef{Child: "cranktrain", Name: "datum"}, Tolerance: tol},
		},
	}
	return assembly.CheckReference(root)
}

// pistonNode gives a piston its wrist-pin seat and cylinder interface.
func (one VEngineThrow) pistonNode(bank string, frame maths.Subspace, tol assembly.FrameTolerance) *assembly.Node {
	pin := &assembly.Node{Name: "pin", Attachments: map[string]assembly.Attachment{
		"rod-seat": cylinderAttachment(maths.Vec{}, assembly.Pin, throwWristRadius*one.bore, throwSmallHalf*one.bore),
	}}
	body := &assembly.Node{Name: "body", Attachments: map[string]assembly.Attachment{}}
	piston := &assembly.Node{Name: bank + "-piston", Frame: frame, Children: []*assembly.Node{pin, body},
		Exported: []assembly.ExportedAttachment{
			{Name: "wrist", Child: assembly.AttachmentRef{Child: "pin", Name: "rod-seat"},
				Expected: pin.Attachments["rod-seat"], Tolerance: assembly.Tolerance{FrameTolerance: tol}},
		},
	}
	for i, side := range []float64{-1, 1} {
		name := []string{"front-boss", "rear-boss"}[i]
		centre := maths.V(0, 0, side*throwBossOffset*one.bore)
		pin.Attachments[name] = cylinderAttachment(centre, assembly.Pin, throwWristRadius*one.bore, throwBossHalf*one.bore)
		body.Attachments[name] = cylinderAttachment(centre, assembly.Bore, throwBossRadius*one.bore, throwBossHalf*one.bore)
		piston.Mates = append(piston.Mates, assembly.Mate{Name: name,
			A: assembly.AttachmentRef{Child: "pin", Name: name}, B: assembly.AttachmentRef{Child: "body", Name: name},
			Tolerance: tol, EngagementM: 2*throwBossHalf*one.bore - tol.MaxPosErrM/10})
	}
	return piston
}

// cylinderAttachment centres a cylinder pin or seat on its frame’s longitudinal axis.
func cylinderAttachment(at maths.Vec, role assembly.CylinderRole, radius, half float64) assembly.Attachment {
	return assembly.Attachment{Frame: engineFrameAt(at),
		Cylinder: &assembly.Cylinder{Role: role, RadiusM: radius, SpanM: [2]float64{-half, half}}}
}

// PoseAt samples the assembly and returns fit evidence without meshing it.
func (one VEngineThrow) PoseAt(at time.Duration) (assembly.SolvedPose, error) {
	if one.bore <= 0 {
		return assembly.SolvedPose{}, fmt.Errorf("rotating throw is uninitialized")
	}
	frames := one.frames(at)
	parts := make([]assembly.PosedPart, len(frames))
	for i, pose := range frames {
		parts[i] = assembly.PosedPart{MeshID: throwMeshIDs[i], Pose: pose}
	}
	solved := assembly.SolvedPose{Time: at, Parts: parts, Fit: one.fit(frames)}
	if failed := solved.Fit.FirstViolation(); failed != "" {
		return solved, fmt.Errorf("rotating throw fit: %s", failed)
	}
	return solved, nil
}

// MountsAndBounds encloses every phase. Wrist displacement from the crank
// centre is bounded by crank radius plus rod length. Piston and fixture
// envelopes then expand that bound by their authored local dimensions.
func (one VEngineThrow) MountsAndBounds(t0, t1 time.Duration) (assembly.MountAndBounds, error) {
	if one.bore <= 0 || t1 < t0 {
		return assembly.MountAndBounds{}, fmt.Errorf("rotating throw needs a checked recipe and ordered interval")
	}
	radial := one.radius + one.length + 1.2*one.bore
	axial := one.cheekHalf + .64*one.bore
	box := maths.Box{
		Min: one.centre().Sub(maths.V(radial, radial, axial)),
		Max: one.centre().Add(maths.V(radial, radial, axial)),
	}
	return assembly.MountAndBounds{
		Mounts: map[string]maths.Subspace{"mount": maths.Local()}, Bounds: box, BoundKnown: true,
	}, nil
}

// extent uses the rotating throw’s conservative assembly envelope.
func (one VEngineThrow) extent(_ seed) (maths.Box, error) {
	b, err := one.MountsAndBounds(0, 0)
	return b.Bounds, err
}

// made builds the standalone throw at the default detail.
func (one VEngineThrow) made(from seed) (good, error) { return one.madeAt(from, "quick") }

// madeAt builds the rotating crank, rods and pistons with shared sampled motion.
func (one VEngineThrow) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	bounds, err := one.extent(from)
	if err != nil {
		return good{}, err
	}
	clock := &throwClock{mechanism: one}
	output := good{extent: &bounds}
	draw := [throwPartCount]func(*gadgetAssembly){
		one.drawCrank, one.drawRod, one.drawRod, one.drawPiston, one.drawPiston, one.drawFixture,
	}
	for part, makePart := range draw {
		a := gadgetAssembly{instrumentAssembly: instrumentAssembly{
			fine:   cut{around: int(spacecraftValue("sides-" + detail))},
			object: good{dressed: gadgetFinishes()},
		}}
		dressThrow(&a)
		makePart(&a)
		if a.trouble != nil {
			return good{}, a.trouble
		}
		layers, err := a.object.things(maths.Local())
		if err != nil {
			return good{}, fmt.Errorf("%s: %w", throwMeshIDs[part], err)
		}
		for _, layer := range layers {
			layer.Motion = throwMotion{clock: clock, part: part}
			output.native = append(output.native, layer)
		}
	}
	return output, nil
}

// The scene-facing clock shares one immutable sample across the part layers.
// A second concurrent sample can safely replace it without affecting readers.
type throwClock struct {
	mechanism VEngineThrow
	last      atomic.Pointer[throwSnapshot]
}

type throwSnapshot struct {
	at     time.Duration
	frames throwFrames
}

type throwMotion struct {
	clock *throwClock
	part  int
}

// At takes the part frame from the throw’s cached sample at the requested time.
func (m throwMotion) At(at time.Duration) maths.Subspace {
	sample := m.clock.last.Load()
	if sample == nil || sample.at != at {
		sample = &throwSnapshot{at: at, frames: m.clock.mechanism.frames(at)}
		m.clock.last.Store(sample)
	}
	return sample.frames[m.part]
}

var _ thing.Motion = throwMotion{}
