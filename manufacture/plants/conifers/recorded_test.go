package conifers_test

import (
	"fmt"
	"testing"

	"github.com/janearc/slayer/manufacture"
)

// A conifer is the one grown as a mesh: whorls of branches, each with its
// sleeve of needles, which the GPU traces with its own ray queries. The
// lines below are what each conifer in the book made, as `slayer catalogue hash
// --books --seeds 1,2 --match '^plant/conifer'` printed them: how many
// things it made, and a SHA-256 of every field of every material and shape,
// and every placement. A change to how a conifer is grown shows as a changed
// line, and so does a change to what it refuses.

// refusedShoot is what a conifer with no loose shoot says to being asked
// for one.
const refusedShoot = `refused manufacture: conifer "%s" has no loose ` +
	`shoot representation`

// recording is one conifer at one seed and the line it made.
type recording struct {
	species string
	shoot   bool
	seed    uint64
	line    string
}

// recorded is every conifer of the book, and its shoot, at seeds 1 and 2.
var recorded = []recording{
	{"coast-redwood", false, 1,
		"2 bc25003cdc2941a0c6121c04f9bf8ff53104950f1bccd8d675097da27f5becd6"},
	{"coast-redwood", true, 1,
		"2 2b30b6973a6bc8cf56b2d143313af3219a8003e30e0009a462dd5fc30b7f957d"},
	{"coast-redwood", false, 2,
		"2 6794c232d31e3c1f716e5c3694b54bdd95dc2d34d43484d449bdf1110ffb7b02"},
	{"coast-redwood", true, 2,
		"2 b3488dc9d882b86b553bc61e1a4bcd3e17677c96051e24aed250a53c05301f9d"},
	{"giant-sequoia", false, 1,
		"2 3f5b960b5e9c4d6c2ffd8df9b0dcf781dd83a8151c83893f51d3b61aa9658f63"},
	{"giant-sequoia", true, 1,
		"2 ffd65a8f99cc0a2ca17e16629b4ccd33ef3fc0f0b635861979fe9048063cbcc2"},
	{"giant-sequoia", false, 2,
		"2 c4ae6f3bc22ae138fe1faec6ae8ff5e5fdbec12beae873545d9cf64bc9b4ce9e"},
	{"giant-sequoia", true, 2,
		"2 8a428e30579763df1a6616e23724ea6b360025935049acbe2f03564e5a29b788"},
	{"norway", false, 1,
		"2 2045a074b3b44cd602f832f426ca2d8d584e11f1de1ddf9dcad9cd4a45cf2bfe"},
	{"norway", true, 1, fmt.Sprintf(refusedShoot, "norway")},
	{"norway", false, 2,
		"2 90e3654f101e921fb02ec4cac723d3338a8d0b19e4c4a73cbf68b3bbc2903f00"},
	{"norway", true, 2, fmt.Sprintf(refusedShoot, "norway")},
	{"spruce", false, 1,
		"2 fd1311ee9f8a144e82b178edc7722152eb46416db806b4f8218034e1b18b5636"},
	{"spruce", true, 1, fmt.Sprintf(refusedShoot, "spruce")},
	{"spruce", false, 2,
		"2 d0e34066b2385efcc156359e151e0787bfe0aafb59984f97bdc1b3924b1f5570"},
	{"spruce", true, 2, fmt.Sprintf(refusedShoot, "spruce")},
}

// bookOf is the conifer book.
func bookOf(t *testing.T) *manufacture.PlantBook {
	t.Helper()
	file, raw, err := manufacture.EmbeddedPlantBook("conifer")
	if err != nil {
		t.Fatal(err)
	}
	book, err := manufacture.ReadPlantBook("conifer", file, raw)
	if err != nil {
		t.Fatal(err)
	}
	return book
}

// lineOf is the line a species of the conifer book makes at a seed, as a
// tree or as a loose shoot.
func lineOf(t *testing.T, species string, shoot bool, seed uint64) string {
	t.Helper()
	options := manufacture.PlantOptions{Species: species}
	if shoot {
		form := "shoot"
		options.Representation = &form
	}
	row, err := bookOf(t).New(options)
	if err != nil {
		return "refused " + err.Error()
	}
	return manufacture.Line(row, seed, manufacture.Boxed{})
}

func TestEveryConiferIsTheOneRecorded(t *testing.T) {
	for _, one := range recorded {
		name := fmt.Sprintf("%s shoot %v seed %d", one.species, one.shoot,
			one.seed)
		t.Run(name, func(t *testing.T) {
			got := lineOf(t, one.species, one.shoot, one.seed)
			if got != one.line {
				t.Fatalf("made %q, recorded %q", got, one.line)
			}
		})
	}
}

// anti-test of TestEveryConiferIsTheOneRecorded: a line that ignored the
// seed would match the record at every seed.
func TestAConiferAtAnotherSeedIsNotTheOneRecorded(t *testing.T) {
	for _, one := range recorded {
		if one.shoot || one.species != "spruce" || one.seed != 1 {
			continue
		}
		if got := lineOf(t, one.species, false, 3); got == one.line {
			t.Fatalf("seed 3 made the line recorded for seed 1: %q", got)
		}
	}
}

// the species in the record are the species in the book, no more and no
// fewer, so that a conifer added to the book is added to the record.
func TestTheRecordHoldsEveryConiferOfTheBook(t *testing.T) {
	held := map[string]bool{}
	for _, one := range recorded {
		held[one.species] = true
	}
	species := bookOf(t).Species()
	if len(held) != len(species) {
		t.Fatalf("the book has %v, the record has %d species", species,
			len(held))
	}
	for _, name := range species {
		if !held[name] {
			t.Errorf("%s is in the book and not in the record", name)
		}
	}
}
