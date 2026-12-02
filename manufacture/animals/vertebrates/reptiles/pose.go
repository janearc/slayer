package reptiles

import (
	"fmt"
	"math"
)

// MaxGape is the widest the lower jaw of a pterosaur may be opened by a
// profile, in radians: sixty degrees. Past it the jaw swings into the
// neck. It is a chosen bound, not an anatomical one.
const MaxGape = math.Pi / 3

// readPterosaurPose copies a row's standing and gape keys onto its profile.
// Both belong to pterosaurs. A gape is a finite number from nothing to
// MaxGape, and a standing animal takes no bank, since a bank would lift
// its feet off the ground.
func readPterosaurPose(file string, row authored, p *Profile) error {
	if row.Standing == nil && row.Gape == nil {
		return nil
	}
	if row.Scaffold != "pterosaur" {
		return fmt.Errorf("%s: standing and gape belong to pterosaurs, not %q",
			file, row.Kind)
	}
	if row.Gape != nil {
		gape := *row.Gape
		if math.IsNaN(gape) || gape < 0 || gape > MaxGape {
			return fmt.Errorf("%s: pterosaur gape for %q must be from 0 to %.4f radians",
				file, row.Kind, MaxGape)
		}
		p.Gape = gape
	}
	if row.Standing != nil && *row.Standing {
		if p.Bank != 0 {
			return fmt.Errorf("%s: a standing pterosaur %q takes no bank",
				file, row.Kind)
		}
		p.Standing = true
	}
	return nil
}
