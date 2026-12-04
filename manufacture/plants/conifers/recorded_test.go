package conifers_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/janearc/slayer/manufacture"
)

// init sizes this test binary before testing sets its parallelism default.
// An explicit -parallel still limits the number of concurrent mesh builds.
func init() {
	runtime.SetDefaultGOMAXPROCS()
}

// A conifer is the one grown as a mesh: whorls of branches, each with its
// sleeve of needles, which the GPU traces with its own ray queries. The
// lines below are what the four authored conifers made, as `slayer catalogue hash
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

// recorded holds the authored references and their shoots at seeds 1 and 2.
var recorded = []recording{
	{"coast-redwood", false, 1,
		"2 82dcf9dcd4d43d7d2912d508b57958069c94f43f624332fc6901e2fcdc787847"},
	{"coast-redwood", true, 1,
		"2 8498d204ae1594ed637efd4f66d00c38e9cbdaeb9612ff7edd3244a4b6db1f6c"},
	{"coast-redwood", false, 2,
		"2 81975332517220bbdf707c789b1af369340a5cd16fc83c855ef04a6e8cb0d524"},
	{"coast-redwood", true, 2,
		"2 99c92f33c169f2fe96c10af928c7ef10464677d965ddec90e49146c7c99674c7"},
	{"giant-sequoia", false, 1,
		"2 b6014594bb0b41a56060fd1662f107fa32f3a38a7ecd2fbd2eee5bc2eba1f526"},
	{"giant-sequoia", true, 1,
		"2 7f506f20bc056939f7bdc49c284b956e3cc75a99a710f064dd4339711a417379"},
	{"giant-sequoia", false, 2,
		"2 436a0f958776a709a9ba602f7193150f5ce021a666ee1ffdb2801aaccf057b52"},
	{"giant-sequoia", true, 2,
		"2 4d84595de7910429fd20038f65cbda041500f56e34dfeae9699849ed5b59ec7b"},
	{"norway", false, 1,
		"2 3d1c9a43f609fcb8514b92888fb19772356a94eae6315bda4222498841fd63c9"},
	{"norway", true, 1, fmt.Sprintf(refusedShoot, "norway")},
	{"norway", false, 2,
		"2 26a52b6e5a300d6095c8fb56cb883f0d6e0c1b6f571538b61309c6385326ef2b"},
	{"norway", true, 2, fmt.Sprintf(refusedShoot, "norway")},
	{"spruce", false, 1,
		"2 44e5796c7b927db2bb7c76a89d8a72184ae0d649d3bef90fcf9efd38a50b7eeb"},
	{"spruce", true, 1, fmt.Sprintf(refusedShoot, "spruce")},
	{"spruce", false, 2,
		"2 d995a11a82432a74a1d13c4ad10827f9a66838fde388411c65b38ba502263792"},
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

func TestAuthoredConifersMatchTheirRecord(t *testing.T) {
	t.Parallel()
	for _, one := range recorded {
		name := fmt.Sprintf("%s shoot %v seed %d", one.species, one.shoot,
			one.seed)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := lineOf(t, one.species, one.shoot, one.seed)
			if got != one.line {
				t.Fatalf("made %q, recorded %q", got, one.line)
			}
		})
	}
}

// anti-test of TestAuthoredConifersMatchTheirRecord: a line that ignored the
// seed would match the record at every seed.
func TestAConiferAtAnotherSeedIsNotTheOneRecorded(t *testing.T) {
	t.Parallel()
	for _, one := range recorded {
		if one.shoot || one.species != "spruce" || one.seed != 1 {
			continue
		}
		if got := lineOf(t, one.species, false, 3); got == one.line {
			t.Fatalf("seed 3 made the line recorded for seed 1: %q", got)
		}
	}
}

// authoredNames keeps the authored references at full detail, distinct from
// the allometry profiles recorded as hulls.
func authoredNames() map[string]bool {
	held := map[string]bool{}
	for _, one := range recorded {
		held[one.species] = true
	}
	return held
}
