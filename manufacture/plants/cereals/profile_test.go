package cereals_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture/plants/cereals"
)

// maize is the kind of the carried book's maize.
const maize = "zea-mays"

// carried is the carried book's maize, or the test stops.
func carried(t *testing.T) cereals.Profile {
	t.Helper()
	book, err := cereals.Read(cereals.BookName, cereals.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	profile, found := book.Get(maize)
	if !found {
		t.Fatalf("the carried book has no %s; it has %v", maize, book.Kinds())
	}
	return profile
}

// mustHold checks that an error holds the wanted text.
func mustHold(t *testing.T, name string, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%s: error %v, want one holding %q", name, err, want)
	}
}

// The carried book reads, and holds maize by its kind and its binomial,
// grown to the references' height and leaves.
func TestTheCarriedBookHoldsMaize(t *testing.T) {
	book, err := cereals.Read(cereals.BookName, cereals.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	if kinds := book.Kinds(); !slices.Equal(kinds, []string{maize}) {
		t.Errorf("the carried book's kinds are %v", kinds)
	}
	profile := carried(t)
	if profile.Species != "Zea mays" || profile.Height != 2.8 ||
		profile.Leaves.Count != 20 || profile.Source == "" {
		t.Errorf("maize reads %q, %v m, %d leaves, source %q",
			profile.Species, profile.Height, profile.Leaves.Count,
			profile.Source)
	}
}

// Anti: the carried book a caller is handed is the caller's own, and a
// book with no profile of a kind says so.
func TestTheCarriedBookIsTheCallersOwn(t *testing.T) {
	handed := cereals.Embedded()
	handed[0] = '!'
	if cereals.Embedded()[0] == '!' {
		t.Error("a change to the handed book reached the carried one")
	}
	book, err := cereals.Read(cereals.BookName, cereals.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	if _, found := book.Get("oryza-sativa"); found {
		t.Error("the book has a kind it does not hold")
	}
	var nothing *cereals.Book
	if _, found := nothing.Get(maize); found || nothing.Kinds() != nil {
		t.Error("no book holds a kind")
	}
}

// Anti: a book is refused, with the reason, where a number is out of its
// bounds or left out, a key is one it does not take, the calendar is out
// of order or not days, a profile is not authored or shares its kind, or
// the book is empty.
func TestABookRefusesWhatCannotBeRead(t *testing.T) {
	text := string(cereals.Embedded())
	profile := text[strings.Index(text, "- kind: "+maize):]
	for name, edit := range map[string]struct{ from, to, want string }{
		"no height":        {"height: 2.8", "height: -1", "height is -1"},
		"a whole spread":   {"spread: 0.05", "spread: 1", "spread is 1"},
		"no leaves":        {"count: 20", "count: 0", "leaves count"},
		"seedling past":    {"seedling: 2", "seedling: 21", "leaves seedling"},
		"ear past the top": {"node: 13", "node: 20", "ears node"},
		"a bend of no power": {"bend-power: 1", "bend-power: 0",
			"leaves bend-power"},
		"a hook": {"bend-power: 1", "bend-power: 9",
			"leaves bend-power"},
		"a roll past a half turn": {"roll: 70", "roll: 190", "leaves roll"},
		"stubble too tall": {"    height: 0.3\n", "    height: 3\n",
			"stubble height"},
		"a colour past one": {"stalk: [0.06, 0.12, 0.03]",
			"stalk: [0.06, 1.12, 0.03]", "colours stalk"},
		"a lean past down": {"lean: 4", "lean: 200", "stalk lean"},
		"spikelets past the most": {"spikelets: 16", "spikelets: 61",
			"tassel spikelets"},
		"a spikelet of no length": {"spikelet-length: 0.01",
			"spikelet-length: 0", "tassel spikelet-length"},
		"a silk of no thickness": {"silk-radius: 0.0025", "silk-radius: 0",
			"ears silk-radius"},
		"flags past the most": {"flags: 3", "flags: 61", "ears flags"},
		"flags splayed past down": {"flag-spread: 35", "flag-spread: 181",
			"ears flag-spread"},
		"tilled after sown": {"tilled: 04-20", "tilled: 05-02",
			"falls on or before"},
		"ripe not a day": {"ripe: 09-14", "ripe: harvest", "not a day"},
		"not authored": {"status: read", "status: guessed",
			"not authored"},
		"a key it does not take": {"  spread: 0.05\n",
			"  spread: 0.05\n  girth: 3\n", "girth"},
		"a number left out": {"  spread: 0.05\n", "", "spread"},
		"two of a kind":     {profile, profile + profile, "another has"},
	} {
		if !strings.Contains(text, edit.from) {
			t.Fatalf("%s: the book has no %q to change", name, edit.from)
		}
		_, err := cereals.Read(name, []byte(strings.Replace(text, edit.from,
			edit.to, 1)))
		mustHold(t, name, err, edit.want)
	}
	_, err := cereals.Read("empty", nil)
	mustHold(t, "empty", err, "empty")
}
