package conifers_test

import (
	_ "embed"
	"fmt"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture"
	"github.com/janearc/slayer/maths"
)

//go:embed testdata/observed-hulls.tsv
var observedRecord string

// TestObservedConifersMatchRecordedHulls checks the new rows through the
// conifer constructor, including crown envelope and coarse material colours.
func TestObservedConifersMatchRecordedHulls(t *testing.T) {
	t.Parallel()
	book := bookOf(t)
	authored := authoredNames()
	names := book.Species()
	rows := make([]string, len(names))
	// Wait for the cases before comparing rows in catalogue order.
	t.Run("species", func(t *testing.T) {
		for index, name := range names {
			if authored[name] {
				continue
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				rows[index] = fmt.Sprintf("%s\t%s\n", name, observedHull(t, book, name))
			})
		}
	})
	if got := strings.Join(rows, ""); got != observedRecord {
		t.Fatalf("observed conifer catalogue differs:\n%s", got)
	}
}

func observedHull(t *testing.T, book *manufacture.PlantBook, name string) string {
	t.Helper()
	plant, err := book.New(manufacture.PlantOptions{Species: name})
	if err != nil {
		t.Fatal(err)
	}
	made, err := manufacture.MakeWithComplexity(plant, manufacture.Sow(17), "hull")
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.Things(maths.Subspace{})
	if err != nil {
		t.Fatal(err)
	}
	return manufacture.Digest(things, nil)
}
