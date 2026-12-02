package catalogue

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture"
)

// threeKinds is a report of three kinds in two families, given in the
// order a real report gives them.
func threeKinds() ([]manufacture.Maturity, error) {
	return []manufacture.Maturity{
		{Name: "barge", Family: "boat", Parts: 3, Pieces: 9, MeshFaces: 40, Looks: 2, Lights: 1,
			Details: []string{"hull", "quick"}, Size: [3]float64{1.25, 2, 30.04},
			Measured: []string{"barge-beam"}, Picked: []string{"barge-paint", "barge-rake"}},
		{Name: "cart", Family: "wagon", Parts: 7, Pieces: 8, Details: []string{"quick"}},
		{Name: "skiff", Family: "boat", Parts: 1, Pieces: 2, Details: []string{"quick"},
			Picked: []string{"skiff-thwart"}},
	}, nil
}

// maturityLines reports the three kinds and returns the output's lines,
// with runs of spaces made one, and the error.
func maturityLines(family string, listed bool, kinds ...string) ([]string, error) {
	var out strings.Builder
	err := reportMaturity(&out, threeKinds, family, listed, kinds)
	var got []string
	for _, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		got = append(got, strings.Join(strings.Fields(line), " "))
	}
	return got, err
}

// TestMaturityPrintsEveryKindInColumns checks the heading and each
// kind's line, number for number, when nothing is asked for.
func TestMaturityPrintsEveryKindInColumns(t *testing.T) {
	got, err := maturityLines("", false)
	want := []string{
		"kind family parts pieces mesh faces looks lights details size, metres measured picked",
		"barge boat 3 9 40 2 1 hull quick 1.2 x 2.0 x 30.0 1 2",
		"cart wagon 7 8 0 0 0 quick 0.0 x 0.0 x 0.0 0 0",
		"skiff boat 1 2 0 0 0 quick 0.0 x 0.0 x 0.0 0 1",
	}
	if err != nil || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("error %v, output:\n%s", err, strings.Join(got, "\n"))
	}
}

// TestMaturityKeepsAFamilyAndTheKindsNamed checks that a family keeps
// one family, that naming kinds keeps those, and that both together keep
// only what is in both.
func TestMaturityKeepsAFamilyAndTheKindsNamed(t *testing.T) {
	for _, c := range []struct {
		family string
		kinds  []string
		want   []string
	}{
		{"boat", nil, []string{"barge", "skiff"}},
		{"", []string{"cart", "skiff"}, []string{"cart", "skiff"}},
		{"boat", []string{"cart", "skiff"}, []string{"skiff"}},
		{"wagon", []string{"skiff"}, nil},
	} {
		got, err := maturityLines(c.family, false, c.kinds...)
		var names []string
		for _, line := range got[1:] {
			names = append(names, strings.Fields(line)[0])
		}
		if err != nil || strings.Join(names, " ") != strings.Join(c.want, " ") {
			t.Errorf("%q %v: error %v, kinds %v, want %v", c.family, c.kinds, err, names, c.want)
		}
	}
}

// TestMaturityListsTheNumbersWhenAsked checks that listing puts each
// kind's measured names and then its picked names under its line, and
// that without it none is printed.
func TestMaturityListsTheNumbersWhenAsked(t *testing.T) {
	got, err := maturityLines("", true, "barge", "cart")
	want := []string{
		"barge boat 3 9 40 2 1 hull quick 1.2 x 2.0 x 30.0 1 2",
		"measured: barge-beam",
		"picked: barge-paint",
		"picked: barge-rake",
		"cart wagon 7 8 0 0 0 quick 0.0 x 0.0 x 0.0 0 0",
	}
	if err != nil || strings.Join(got[1:], "\n") != strings.Join(want, "\n") {
		t.Errorf("error %v, output:\n%s", err, strings.Join(got, "\n"))
	}
	plain, _ := maturityLines("", false, "barge")
	if len(plain) != 2 {
		t.Errorf("without the switch the verb printed %d lines", len(plain))
	}
}

// TestMaturityRefusesWhatIsNotThere checks the message for a family and
// a kind the report lacks, and for a report that fails; and that
// nothing is printed for any.
func TestMaturityRefusesWhatIsNotThere(t *testing.T) {
	failing := func() ([]manufacture.Maturity, error) { return nil, errors.New("the table is broken") }
	for _, c := range []struct {
		name   string
		family string
		kinds  []string
		report func() ([]manufacture.Maturity, error)
		says   string
	}{
		{"family", "plane", nil, threeKinds, `no family "plane"; there are boat, wagon`},
		{"kind", "", []string{"barge", "raft"}, threeKinds, `no kind "raft"; there are barge, cart, skiff`},
		{"report", "", nil, failing, "the table is broken"},
	} {
		var out strings.Builder
		err := reportMaturity(&out, c.report, c.family, false, c.kinds)
		if err == nil || !strings.Contains(err.Error(), c.says) || out.Len() != 0 {
			t.Errorf("%s: error %v, stdout %q", c.name, err, out.String())
		}
	}
}

// TestMaturitySetsItsColumnsTwoSpacesApart checks the output as printed,
// not word by word: each column is as wide as its widest cell and two
// spaces stand before the next.
func TestMaturitySetsItsColumnsTwoSpacesApart(t *testing.T) {
	var out strings.Builder
	err := reportMaturity(&out, threeKinds, "", true, []string{"skiff"})
	want := "kind   family  parts  pieces  mesh faces  looks  lights  details  size, metres     measured  picked\n" +
		"skiff  boat    1      2       0           0      0       quick    0.0 x 0.0 x 0.0  0         1\n" +
		"       picked: skiff-thwart\n"
	if err != nil || out.String() != want {
		t.Errorf("error %v, output:\n%s\nwant:\n%s", err, out.String(), want)
	}
}

// TestMaturityVerbRefusesAnUnknownFlag checks that the verb itself, not
// only the report, is declared and turns away a flag it lacks.
func TestMaturityVerbRefusesAnUnknownFlag(t *testing.T) {
	var out, failed bytes.Buffer
	status := tool(context.Background()).Run([]string{"maturity", "--colour"}, &out, &failed)
	if status == 0 || out.Len() != 0 {
		t.Errorf("status %d, stdout %q", status, out.String())
	}
}

func Example_maturity() {
	var out, failed bytes.Buffer
	status := tool(context.Background()).Run([]string{"maturity", "--family", "no-such-family"}, &out, &failed)
	fmt.Println(status != 0, out.Len(), strings.Contains(failed.String(), `no family "no-such-family"`))
	// Output:
	// true 0 true
}
