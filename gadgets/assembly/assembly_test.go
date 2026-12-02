package assembly

import (
	"math"
	"strings"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestRotatingThrowFitFailures(t *testing.T) {
	for _, tc := range []struct {
		name          string
		radius        float64
		angle, offset float64
		two           bool
		reason        string
	}{
		{name: "oversized pin", radius: .011, reason: "radial-clearance"},
		{name: "backwards axis", radius: .009, angle: math.Pi, reason: "axis-angle"},
		{name: "short engagement", radius: .009, offset: .009, reason: "axial-engagement"},
		{name: "duplicate seat", radius: .009, two: true, reason: "already assigned"},
		{name: "fits", radius: .009},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pin := Attachment{Cylinder: &Cylinder{Role: Pin, RadiusM: tc.radius, SpanM: [2]float64{-.01, .01}},
				Frame: maths.NewSubspace(maths.V(0, 0, tc.offset), maths.Rotation(maths.XAxis, tc.angle), 1)}
			bore := Attachment{Cylinder: &Cylinder{Role: Bore, RadiusM: .01, SpanM: [2]float64{-.01, .01}}}
			crank := &Node{Name: "crank", Attachments: map[string]Attachment{"seat": pin}}
			rod := &Node{Name: "rod-a", Attachments: map[string]Attachment{"eye": bore}}
			mate := Mate{Name: "primary", A: AttachmentRef{"crank", "seat"}, B: AttachmentRef{"rod-a", "eye"},
				Tolerance: FrameTolerance{.001, .001}, EngagementM: .019}
			root := &Node{Name: "throw", Children: []*Node{crank, rod}, Mates: []Mate{mate}}
			if tc.two {
				root.Children = append(root.Children, &Node{Name: "rod-b", Attachments: rod.Attachments})
				mate.Name, mate.B.Child = "secondary", "rod-b"
				root.Mates = append(root.Mates, mate)
			}
			report := CheckReference(root)
			if got := report.FirstViolation(); (tc.reason == "" && got != "") ||
				(tc.reason != "" && !strings.Contains(got, tc.reason)) {
				t.Fatalf("reason %q, want %q, report %+v", got, tc.reason, report)
			}
		})
	}
}

func TestRotatingThrowExportChecksMeasuredRadius(t *testing.T) {
	bore := Attachment{Cylinder: &Cylinder{Role: Bore, RadiusM: .009, SpanM: [2]float64{-.01, .01}}}
	expected := Attachment{Cylinder: &Cylinder{Role: Bore, RadiusM: .010, SpanM: bore.Cylinder.SpanM}}
	node := &Node{Name: "assembly", Children: []*Node{{Name: "leaf", Attachments: map[string]Attachment{"eye": bore}}},
		Exported: []ExportedAttachment{{Name: "seat", Child: AttachmentRef{"leaf", "eye"}, Expected: expected,
			Tolerance: Tolerance{RadiusTolM: .0001}}}}
	issue := CheckReference(node).Issues[0]
	if issue.Status != FitViolation {
		t.Fatalf("mismatched export passed: %+v", issue)
	}
	var comparison FitComparison
	for _, check := range issue.Comparisons {
		if check.Quantity == "radius-error" {
			comparison = check
		}
	}
	if math.Abs(comparison.Measured-.001) > 1e-12 || comparison.Limit != .0001 || comparison.Minimum {
		t.Fatalf("wrong radius evidence: %+v", comparison)
	}
}
