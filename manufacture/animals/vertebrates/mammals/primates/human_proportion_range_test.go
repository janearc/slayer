package primates

import (
	"slices"
	"testing"
)

// rangeSlack is how far past a bound a ratio is put to leave its range.
const rangeSlack = .001

// proportionNames is every name the range table holds, in its order.
func proportionNames() []string {
	return []string{
		"shoulder breadth", "hip breadth", "cranial breadth", "arm drop",
		"arm girth", "leg girth", "nasal breadth", "nasal projection",
		"mandibular breadth",
	}
}

// TestProportionRangeGivesTheDeclaredRange pins two ranges the rash
// body-ratio contract reads.
func TestProportionRangeGivesTheDeclaredRange(t *testing.T) {
	low, high, found := ProportionRange("shoulder breadth")
	if !found || low != .91 || high != 1.10 {
		t.Fatalf("shoulder breadth: got %v %v %v", low, high, found)
	}
	low, high, found = ProportionRange("hip breadth")
	if !found || low != .94 || high != 1.12 {
		t.Fatalf("hip breadth: got %v %v %v", low, high, found)
	}
}

// TestProportionRangeKnowsEveryName is the anti-test of the one that
// pins two: every name the table holds is found, and one name not in it
// is not.
func TestProportionRangeKnowsEveryName(t *testing.T) {
	for _, name := range proportionNames() {
		if _, _, found := ProportionRange(name); !found {
			t.Fatalf("%q was not found", name)
		}
	}
	low, high, found := ProportionRange("shoulder")
	if found || low != 0 || high != 0 {
		t.Fatalf("an unknown name gave %v %v %v", low, high, found)
	}
}

// TestProportionRangeIsCaseExact is the anti-test of the lookup: the
// same name in capitals is not the name.
func TestProportionRangeIsCaseExact(t *testing.T) {
	if _, _, found := ProportionRange("Shoulder Breadth"); found {
		t.Fatalf("a name in capitals was found")
	}
}

// TestProportionRangeAgreesWithResolved holds the lift to its word: the
// range the function gives is the range resolved enforces, with the
// message it always had.
func TestProportionRangeAgreesWithResolved(t *testing.T) {
	over := AdultProportions{ShoulderBreadth: 1.10 + rangeSlack}
	_, err := over.resolved()
	const want = "adult human: shoulder breadth must be within 0.91–1.10"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
	edge := AdultProportions{ShoulderBreadth: 1.10, HipBreadth: .94}
	if _, err := edge.resolved(); err != nil {
		t.Fatalf("a ratio on its bound was refused: %v", err)
	}
}

// TestProportionRangeOrderIsKept is the anti-test of the one above: of
// two ratios out of range, the first in the table is the one named.
func TestProportionRangeOrderIsKept(t *testing.T) {
	both := AdultProportions{
		ShoulderBreadth: 1.10 + rangeSlack, HipBreadth: .94 - rangeSlack,
	}
	_, err := both.resolved()
	const want = "adult human: shoulder breadth must be within 0.91–1.10"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
	hipOnly := AdultProportions{HipBreadth: .94 - rangeSlack}
	_, err = hipOnly.resolved()
	const wantHip = "adult human: hip breadth must be within 0.94–1.12"
	if err == nil || err.Error() != wantHip {
		t.Fatalf("got %v, want %q", err, wantHip)
	}
}

// TestRatioFieldsAreTheTableByName says the fields and the range table
// have the same names, so each pairs with exactly one.
func TestRatioFieldsAreTheTableByName(t *testing.T) {
	var proportions AdultProportions
	fields := ratioFields(&proportions)
	if len(fields) != len(proportionRanges) {
		t.Fatalf("%d fields, %d ranges", len(fields), len(proportionRanges))
	}
	for _, entry := range proportionRanges {
		if fields[entry.name] == nil {
			t.Errorf("no field is called %q", entry.name)
		}
	}
}

// TestAntiRatioFieldsPointAtTheirOwnField says a name gives its own
// field and no other: setting one through its name changes only it.
func TestAntiRatioFieldsPointAtTheirOwnField(t *testing.T) {
	var proportions AdultProportions
	*ratioFields(&proportions)["leg girth"] = 1.05
	if proportions != (AdultProportions{LegGirth: 1.05}) {
		t.Fatalf("got %+v", proportions)
	}
}

// TestProportionNamesAreTheTable keeps the test's own list honest
// against the table: nine names, none twice.
func TestProportionNamesAreTheTable(t *testing.T) {
	names := proportionNames()
	if len(names) != len(proportionRanges) {
		t.Fatalf("the test lists %d names, the table %d",
			len(names), len(proportionRanges))
	}
	for i, entry := range proportionRanges {
		if !slices.Contains(names, entry.name) || entry.low >= entry.high {
			t.Fatalf("entry %d, %q, is not in the list or is empty", i,
				entry.name)
		}
	}
}
