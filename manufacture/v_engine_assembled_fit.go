package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
)

const (
	mainBoreRadius   = .121
	mainBearingHalf  = .078
	pistonRingRadius = .477
	boreLinerBottom  = .91
)

// fit checks the sampled pins, rods, pistons and installed engine joints.
func (row VEngineAssembly) fit(frame vEngineSample) assembly.FitReport {
	e, b := row.layout, row.layout.bore
	tol := engineFitTolerance()
	crank := &assembly.Node{Name: "crankshaft", Frame: frame.crank, Attachments: map[string]assembly.Attachment{}}
	rotating := &assembly.Node{Name: rotatingAssembly, Children: []*assembly.Node{crank}}
	block := &assembly.Node{Name: "crankcase", Attachments: map[string]assembly.Attachment{"mount": {}}}
	short := &assembly.Node{Name: shortBlock, Children: []*assembly.Node{rotating, block},
		Exported: []assembly.ExportedAttachment{engineExport("mount", block, "mount", assembly.Attachment{})}}
	for i := range e.spec.Cylinders / 2 {
		prefix := fmt.Sprintf("throw-%d-", i+1)
		units := row.throw.addLinkage(rotating, crank, frame.throws[i], row.pinFrames(i), prefix)
		if !row.hasBlock() {
			continue
		}
		for bankIndex, side := range []float64{-1, 1} {
			piston := units[bankIndex].piston
			name := piston.Name + "-guide"
			ring := assembly.Attachment{
				Frame:    maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, -math.Pi/2), 1),
				Cylinder: &assembly.Cylinder{Role: assembly.Pin, RadiusM: pistonRingRadius * b, SpanM: [2]float64{.238 * b, throwWristDepth * b}},
			}
			piston.Attachments = map[string]assembly.Attachment{"ring-envelope": ring}
			ring.Frame = ring.Frame.Within(piston.Frame)
			rotating.Exported = append(rotating.Exported, engineExport(name, piston, "ring-envelope", ring))

			base := e.bank(side)
			base.Origin = base.Out(maths.V(0, -assembledBankDatum*b, e.station(i)))
			guide := assembly.Attachment{
				Frame:    maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, -math.Pi/2), 1).Within(base),
				Cylinder: &assembly.Cylinder{Role: assembly.Bore, RadiusM: .5 * b, SpanM: [2]float64{boreLinerBottom * b, e.stroke + (assembledBankDatum+engineHeadDeck)*b}},
			}
			block.Attachments[name] = guide
			short.Mates = append(short.Mates, assembly.Mate{Name: name,
				A:         assembly.AttachmentRef{Child: rotating.Name, Name: name},
				B:         assembly.AttachmentRef{Child: block.Name, Name: name},
				Tolerance: tol, EngagementM: .141 * b})
		}
	}
	if !row.hasBlock() {
		return assembly.CheckReference(rotating)
	}
	for j := range e.spec.Cylinders/2 + 1 {
		z := row.mainZ(j)
		name := fmt.Sprintf("main-%d", j+1)
		local := cylinderAttachment(maths.V(0, 0, z), assembly.Pin, throwMainRadius*b, mainBearingHalf*b)
		crank.Attachments[name] = local
		local.Frame = local.Frame.Within(frame.crank)
		rotating.Exported = append(rotating.Exported, engineExport(name, crank, name, local))
		block.Attachments[name] = cylinderAttachment(maths.V(0, e.crankAxisY(), z), assembly.Bore, mainBoreRadius*b, mainBearingHalf*b)
		short.Mates = append(short.Mates, assembly.Mate{Name: name,
			A:         assembly.AttachmentRef{Child: rotating.Name, Name: name},
			B:         assembly.AttachmentRef{Child: block.Name, Name: name},
			Tolerance: tol, EngagementM: 2*mainBearingHalf*b - engineFitPos/10})
	}
	for bank, side := range []float64{-1, 1} {
		name := []string{"left-deck", "right-deck"}[bank]
		built := assembly.Attachment{Frame: e.headFrame(side)}
		block.Attachments[name] = built
		short.Exported = append(short.Exported, engineExport(name, block, name, built))
	}
	if !row.hasHeads() {
		return assembly.CheckReference(short)
	}
	long := &assembly.Node{Name: longBlock, Children: []*assembly.Node{short},
		Exported: []assembly.ExportedAttachment{engineExport("mount", short, "mount", assembly.Attachment{})}}
	for bank, side := range []float64{-1, 1} {
		name := []string{"left-deck", "right-deck"}[bank]
		long.Exported = append(long.Exported, engineExport(name, short, name, block.Attachments[name]))
		head := &assembly.Node{Name: name + "-head", Frame: e.component("cylinder-head", side, 0).ref.Installed,
			Attachments: map[string]assembly.Attachment{"deck": {}}}
		long.Children = append(long.Children, head)
		long.Mates = append(long.Mates, assembly.Mate{Name: name,
			A: assembly.AttachmentRef{Child: short.Name, Name: name},
			B: assembly.AttachmentRef{Child: head.Name, Name: "deck"}, Tolerance: tol})
	}
	if row.view == longBlock {
		return assembly.CheckReference(long)
	}
	engine := &assembly.Node{Name: assembledEngine, Children: []*assembly.Node{long},
		Exported: []assembly.ExportedAttachment{engineExport("mount", long, "mount", assembly.Attachment{})}}
	for _, name := range []string{"left-deck", "right-deck"} {
		engine.Exported = append(engine.Exported, engineExport(name, long, name, block.Attachments[name]))
	}
	return assembly.CheckReference(engine)
}

// engineExport exports a child attachment for the engine’s assembly fit report.
func engineExport(name string, node *assembly.Node, childName string, expected assembly.Attachment) assembly.ExportedAttachment {
	return assembly.ExportedAttachment{Name: name, Child: assembly.AttachmentRef{Child: node.Name, Name: childName}, Expected: expected,
		Tolerance: assembly.Tolerance{FrameTolerance: engineFitTolerance(), RadiusTolM: engineFitPos, SpanTolM: engineFitPos}}
}
