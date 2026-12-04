package assembly

import (
	"math"
	"strings"

	"github.com/janearc/slayer/maths"
)

type AttachmentRef struct {
	Child string
	Name  string
}

type ExportedAttachment struct {
	Name      string
	Child     AttachmentRef
	Offset    maths.Subspace
	Expected  Attachment
	Tolerance Tolerance
}

type Mate struct {
	Name      string
	A, B      AttachmentRef
	Tolerance FrameTolerance
	// EngagementM selects a pin/bore mate. Zero selects a fixed frame mate.
	EngagementM float64
}

// Node places a part or nested mechanism in its parent's frame. Exports
// publish only selected immediate child attachments.
type Node struct {
	Name        string
	Frame       maths.Subspace
	Attachments map[string]Attachment
	Children    []*Node
	Exported    []ExportedAttachment
	Mates       []Mate
}

type resolvedAttachment struct {
	Attachment
	seat string
}

// CheckReference verifies the solved hierarchy, including its declared
// exports at the reference pose. Seat identity survives nested exports.
func CheckReference(root *Node) FitReport {
	var report FitReport
	walk(&report, root, "", map[*Node]bool{}, map[string]bool{})
	return report
}

// walk checks the assembly tree and resolves attachments in each node’s local namespace.
func walk(report *FitReport, node *Node, prefix string, active map[*Node]bool, claimed map[string]bool) map[string]resolvedAttachment {
	if node == nil || active[node] || !Rigid(node.Frame) || !validName(node.Name) {
		report.Issues = append(report.Issues, violation(prefix+"node", "invalid or cyclic instance"))
		return nil
	}
	active[node] = true
	defer delete(active, node)
	path := prefix + node.Name + "/"
	own := make(map[string]resolvedAttachment)
	for name, a := range node.Attachments {
		if !validName(name) || !a.valid() {
			report.Issues = append(report.Issues, violation(path+name, "invalid attachment"))
			continue
		}
		own[name] = resolvedAttachment{a, path + name}
	}
	children := make(map[string]map[string]resolvedAttachment)
	for _, child := range node.Children {
		if child == nil {
			report.Issues = append(report.Issues, violation(path+"node", "missing child instance"))
			continue
		}
		if _, duplicate := children[child.Name]; duplicate {
			report.Issues = append(report.Issues, violation(path+"node", "missing or repeated child instance"))
			continue
		}
		children[child.Name] = walk(report, child, path, active, claimed)
	}
	for _, mate := range node.Mates {
		report.Issues = append(report.Issues, checkMate(path, mate, children, claimed))
	}
	for _, exp := range node.Exported {
		found := children[exp.Child.Child][exp.Child.Name]
		_, duplicate := own[exp.Name]
		a, i := exportAttachment(path, exp, found, duplicate)
		report.Issues = append(report.Issues, i)
		if i.Status == FitOK {
			own[exp.Name] = a
		}
	}
	for name, a := range own {
		a.Frame = a.Frame.Within(node.Frame)
		own[name] = a
	}
	return own
}

// validName requires a single nonempty assembly path component.
func validName(name string) bool { return name != "" && !strings.Contains(name, "/") }

// violation records a failed fit with its path and explanation.
func violation(name, message string) FitIssue {
	return FitIssue{Name: name, Status: FitViolation, Message: message}
}

// checkMate resolves both attachment endpoints and tests their requested mating constraints.
func checkMate(path string, mate Mate, children map[string]map[string]resolvedAttachment, claimed map[string]bool) FitIssue {
	name := path + mate.Name
	a := children[mate.A.Child][mate.A.Name]
	b := children[mate.B.Child][mate.B.Name]
	if !validName(mate.Name) || a.seat == "" || b.seat == "" || a.seat == b.seat ||
		!mate.Tolerance.valid() || !finite(mate.EngagementM) || mate.EngagementM < 0 {
		return violation(name, "invalid mate or missing attachment")
	}
	result := FitIssue{Name: name, Status: FitOK}
	if mate.EngagementM == 0 {
		if a.Cylinder != nil || b.Cylinder != nil {
			return violation(name, "cylindrical mates require an engagement limit")
		}
		result.compare("position-error", "m", a.Frame.Origin.Sub(b.Frame.Origin).Len(), mate.Tolerance.MaxPosErrM, false)
		result.compare("rotation-error", "rad", rotationAngle(a.Frame.Orientation, b.Frame.Orientation), mate.Tolerance.MaxAngleRad, false)
		return result
	}
	if a.Cylinder == nil || b.Cylinder == nil || a.Cylinder.Role == b.Cylinder.Role {
		return violation(name, "need a pin and a bore")
	}
	if claimed[a.seat] || claimed[b.seat] {
		return violation(name, "seat is already assigned")
	}
	claimed[a.seat], claimed[b.seat] = true, true
	if a.Cylinder.Role == Bore {
		a, b = b, a
	}
	cylinderFit(&result, a.Attachment, b.Attachment, mate.Tolerance, mate.EngagementM)
	return result
}

// exportAttachment publishes a resolved attachment under a checked name and frame.
func exportAttachment(path string, exp ExportedAttachment, found resolvedAttachment, duplicate bool) (resolvedAttachment, FitIssue) {
	name := path + exp.Name
	t := exp.Tolerance
	if !validName(exp.Name) || duplicate || found.seat == "" || !exp.Expected.valid() ||
		!Rigid(exp.Offset) || !t.FrameTolerance.valid() ||
		!finite(t.RadiusTolM, t.SpanTolM) || t.RadiusTolM < 0 || t.SpanTolM < 0 {
		return found, violation(name, "invalid export or missing attachment")
	}
	c, expected := found.Cylinder, exp.Expected.Cylinder
	if (c == nil) != (expected == nil) || (c != nil && c.Role != expected.Role) {
		return found, violation(name, "export interface does not match expected role")
	}
	found.Frame = exp.Offset.Within(found.Frame)
	result := FitIssue{Name: name, Status: FitOK}
	result.compare("position-error", "m", found.Frame.Origin.Sub(exp.Expected.Frame.Origin).Len(), t.MaxPosErrM, false)
	angle := rotationAngle(found.Frame.Orientation, exp.Expected.Frame.Orientation)
	if c != nil {
		if math.Hypot(exp.Offset.Origin.X, exp.Offset.Origin.Y) > 1e-8 ||
			axisAngle(exp.Offset.Orientation.Out(maths.ZAxis), maths.ZAxis) > 1e-8 {
			return found, violation(name, "cylindrical export offset must preserve its axis")
		}
		shift := exp.Offset.Origin.Z
		copied := *c
		copied.SpanM = [2]float64{c.SpanM[0] - shift, c.SpanM[1] - shift}
		found.Cylinder = &copied
		result.compare("radius-error", "m", math.Abs(c.RadiusM-expected.RadiusM), t.RadiusTolM, false)
		spanError := max(math.Abs(copied.SpanM[0]-expected.SpanM[0]), math.Abs(copied.SpanM[1]-expected.SpanM[1]))
		result.compare("span-error", "m", spanError, t.SpanTolM, false)
		angle = axisAngle(found.Frame.Orientation.Out(maths.ZAxis), exp.Expected.Frame.Orientation.Out(maths.ZAxis))
	}
	result.compare("rotation-error", "rad", angle, t.MaxAngleRad, false)
	return found, result
}
