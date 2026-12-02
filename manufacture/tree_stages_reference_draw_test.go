//go:build draw && darwin && arm64

package manufacture

import "testing"

// basinLines are the lines of the Tidal Basin's kinds before trees were
// drawn by stage, as slayer catalogue hash printed them at seeds 8 and
// 61 on the merge of the by-date wiring into the Tidal Basin branch,
// and again after the change. A test built with the race detector gave
// other lines, so these are for an ordinary build, as the other byte
// references here are.
var basinLines = map[string][2]string{
	"american-elm": {
		"4 424309c39e246deb1a3d9b15b319002e8661a97c6b98269129a31a4462e47dde",
		"4 d5a46d0d5a58876badb581e71148cfc4542b59c7d69f022e211ed9ce75a5c397"},
	"american-elm-autumn": {
		"4 269d375931c0911d9cd25904dcfed781a3c9503a94aa3e5fff04fb28d22d952e",
		"4 b6d9aec59a0e834f4b314121bf85d27d33ef3fe8d64b8ad8b592425f87892bdf"},
	"american-elm-bare": {
		"1 cc27c666edd01a6be292ad0f842abec297ae907d1c41628590f6797a433ce093",
		"1 7147a5efacf150a7f88c66b979e395da7056509852531a5c3471a4d5de99e2b7"},
	"fallen-cherry-petals": {
		"3 1965565bec8cc5df49033119851e56c95ae3ccc57d75a8966f1f82841181d2c7",
		"3 f19b1b27af962765cefb271afd9f6b06c154e931af7ace473de2f0aba9afc06d"},
	"yoshino-cherry": {
		"5 4a585032beeaf9891ec5d3cfbfad3fca281aa5f2b8189a6c47298762bd7cb0f5",
		"5 cf4a1fa5443d4e8362504b074a7a13edfea7f1749474de46140be4fda806d158"},
	"yoshino-cherry-bare": {
		"1 7ff43f68caa70f72a2eebe17f1ea534890af7300adfae6f064506146f8f24b10",
		"1 1d5597b85d55b808be169e147bbd7b0cbee06469b189cacff2143aee458a2c3a"},
}

// The kinds of the Tidal Basin are made as they were before trees were
// drawn by stage, byte for byte, as their recorded lines say.
func TestTheBasinKindsAreUnchanged(t *testing.T) {
	for name, lines := range basinLines {
		row, err := KindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		for at, seed := range []uint64{8, 61} {
			if got := Line(row, seed, nil); got != lines[at] {
				t.Errorf("%s at %d is %s, want %s", name, seed, got,
					lines[at])
			}
		}
	}
}
