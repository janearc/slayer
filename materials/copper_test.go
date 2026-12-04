package materials

import (
	"math"
	"strings"
	"testing"
)

// TestCopperMatchesItsPublishedRows reads copper's n and k back out of
// the database file committed under testdata and finds them, exactly,
// what the package stores, read from that file, from Johnson and
// Christy's paper, and from copper's own download, not the release the
// other metals came from.
func TestCopperMatchesItsPublishedRows(t *testing.T) {
	const file = "main/Cu/nk/Johnson.yml"
	made, err := ByName("copper")
	if err != nil {
		t.Fatal(err)
	}
	for band, at := range map[Band]string{
		Red: "0.6168", Green: "0.5486", Blue: "0.4714",
	} {
		wavelength, n, k, line := publishedRow(t, file, at)
		read := made.Optics().At(band)
		if read.N() != n || read.K() != k ||
			math.Abs(read.Wavelength()-wavelength*1000) > 1e-6 {
			t.Errorf("copper %s: %v %v at %v nm, the row has %v %v at %v",
				band, read.N(), read.K(), read.Wavelength(), n, k,
				wavelength*1000)
		}
		where := read.Where()
		if where.Row() != line || where.Release() != copperRelease ||
			!strings.Contains(where.Material(), file) ||
			!strings.Contains(where.Paper(), "Johnson and R. W. Christy") {
			t.Errorf("copper %s read from %q, %q, %q, %q", band,
				where.Row(), where.Release(), where.Material(), where.Paper())
		}
	}
}
