package manufacture

import (
	"fmt"

	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles/crocodylians"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles/pliosaurs"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles/pterosaurs"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// ReptileProfiles selects the separate authored pliosaur, crocodylian and
// pterosaur studies. The scaffolds are not general models of their clades.
type ReptileProfiles struct{ book *reptiles.Book }

// EmbeddedReptileBook returns an independent default profile document.
func EmbeddedReptileBook() (string, []byte) { return reptiles.Embedded() }

// ReadReptileProfiles checks and snapshots the whole authored book.
func ReadReptileProfiles(file string, raw []byte) (*ReptileProfiles, error) {
	book, err := reptiles.Read(file, raw)
	if err != nil {
		return nil, err
	}
	return &ReptileProfiles{book: book}, nil
}

// NewReptile selects a species and a distinct authored study. An empty study
// selects the original composite for pliosaurs and pterosaurs, and the sole
// Purussaurus study. Pose controls come from the checked profile.
func (book *ReptileProfiles) NewReptile(species, study string) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("reptile: no profile book")
	}
	p, found := book.book.Get(species)
	if !found {
		return Kind{}, fmt.Errorf("reptile: no species %q", species)
	}
	study, err := p.CheckStudy(study)
	if err != nil {
		return Kind{}, err
	}
	return Kind{name: species, how: reptileStudy{profile: p, study: study}}, nil
}

// NewPliosaur constructs the selected Pliosaur study from this book.
func (book *ReptileProfiles) NewPliosaur(study string) (Kind, error) {
	return book.NewReptile("pliosaur", study)
}

// NewPurussaurus constructs the reference Purussaurus recipe from this book.
func (book *ReptileProfiles) NewPurussaurus() (Kind, error) {
	return book.NewReptile("purussaurus", "")
}

// NewHatzegopteryx constructs the named Hatzegopteryx study from this book.
func (book *ReptileProfiles) NewHatzegopteryx(study string) (Kind, error) {
	return book.NewReptile("hatzegopteryx", study)
}

type reptileStudy struct {
	profile reptiles.Profile
	study   string
}

// owner is the package that builds the scaffold of the row's profile: the
// pliosaurs, the crocodylians or the pterosaurs.
func (row reptileStudy) owner() string {
	switch row.profile.Scaffold {
	case "pliosaur":
		return packageOfFunc(pliosaurs.NewComposite)
	case "crocodylian":
		return packageOfFunc(crocodylians.NewCrocodylian)
	default:
		return packagePath[pterosaurs.Lofted]()
	}
}

// made builds the selected reptile study for the checked seed.
func (row reptileStudy) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	var parts []thing.Thing
	var err error
	p := row.profile
	switch p.Scaffold {
	case "pliosaur":
		if row.study == "continuous" {
			parts, err = pliosaurContinuousSkin(p, p.Phase)
		} else {
			parts, err = pliosaurs.NewComposite(p, p.Phase, maths.Local())
		}
	case "crocodylian":
		parts, err = purussaurusStudy(p, p.Phase, p.Yaw, p.Posture)
	case "pterosaur":
		switch row.study {
		case "composite":
			parts, err = pterosaurs.NewComposite(p, p.Fold, p.Seconds, maths.Local())
		case "cage":
			parts, err = pterosaurs.NewCage(p, p.Fold, p.Seconds, maths.Local())
		case "density":
			parts, err = hatzDensity(p, p.Phase, true, maths.Local())
		case "soaring":
			parts, err = pterosaurs.NewSoaring(p, maths.Local())
		case "detailed":
			return bankedPterosaur(p, false, false)
		case "detailed-plain":
			return bankedPterosaur(p, true, false)
		case "detailed-silver":
			return bankedPterosaur(p, true, true)
		default:
			return good{}, fmt.Errorf("reptile: unsupported pterosaur study %q", row.study)
		}
	default:
		return good{}, fmt.Errorf("reptile: unsupported scaffold %q", p.Scaffold)
	}
	if err != nil {
		return good{}, err
	}
	return good{native: parts}, nil
}

// bankedPterosaur is the lofted pterosaur with its authored bank, as a good.
func bankedPterosaur(profile reptiles.Profile, plain, silver bool) (good, error) {
	things, err := pterosaurs.Banked(profile, plain, silver)
	if err != nil {
		return good{}, err
	}
	return good{native: things}, nil
}

var defaultReptileProfiles = func() *ReptileProfiles {
	file, raw := EmbeddedReptileBook()
	book, err := ReadReptileProfiles(file, raw)
	if err != nil {
		panic(err)
	}
	return book
}()

// PliosaurStudy supplies the default composite to the gargoyle constructor.
func PliosaurStudy(phase float64, at maths.Subspace) ([]thing.Thing, error) {
	profile, _ := defaultReptileProfiles.book.Get("pliosaur")
	return pliosaurs.NewComposite(profile, phase, at)
}
