package reptiles

import (
	"fmt"
	"slices"
)

// The studies each scaffold of the book offers. The first of each is the
// study an empty name selects.
var (
	pliosaurStudies    = []string{"baseline", "continuous"}
	crocodylianStudies = []string{"study"}
	pterosaurStudies   = []string{"composite", "cage", "density", "soaring",
		"detailed", "detailed-plain", "detailed-silver"}
)

// bankedStudies are the pterosaur studies that apply a bank to the animal.
var bankedStudies = []string{"detailed", "detailed-plain", "detailed-silver"}

// CheckStudy is the study this profile's scaffold will make for a name: the
// name itself when the scaffold offers it, and the scaffold's first study
// for an empty name. It refuses a study the scaffold does not offer, and a
// bank, standing pose or gape asked of a study that does not take one.
func (profile Profile) CheckStudy(study string) (string, error) {
	switch profile.Scaffold {
	case "pliosaur":
		return chooseStudy("pliosaur", study, pliosaurStudies)
	case "crocodylian":
		return chooseStudy("crocodylian", study, crocodylianStudies)
	case "pterosaur":
		chosen, err := chooseStudy("pterosaur", study, pterosaurStudies)
		if err == nil && profile.Bank != 0 && !slices.Contains(bankedStudies, chosen) {
			return "", fmt.Errorf("reptile: bank is supported only by detailed pterosaur studies")
		}
		if err == nil && (profile.Standing || profile.Gape != 0) && !slices.Contains(bankedStudies, chosen) {
			return "", fmt.Errorf("reptile: standing and gape are supported only by detailed pterosaur studies")
		}
		return chosen, err
	default:
		return "", fmt.Errorf("reptile: unsupported scaffold %q", profile.Scaffold)
	}
}

// chooseStudy is the study a scaffold makes for a name, from the ones it
// offers. An empty name is the first.
func chooseStudy(scaffold, study string, offered []string) (string, error) {
	if study == "" {
		return offered[0], nil
	}
	if !slices.Contains(offered, study) {
		return "", fmt.Errorf("reptile: unsupported %s study %q", scaffold, study)
	}
	return study, nil
}
