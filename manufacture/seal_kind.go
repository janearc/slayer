package manufacture

import (
	"errors"

	"github.com/janearc/slayer/manufacture/animals/vertebrates/mammals/pinnipeds"
)

const (
	sealLoft = iota
	sealDetail
	sealBones
	sealBay
	sealWalrus
)

// sealKind dispatches the four distinct family constructors from one Kind adapter.
type sealKind struct {
	form    int
	loft    *pinnipeds.Loft
	profile *pinnipedProfile
	look    pinnipeds.SealLook
	walrus  *pinnipeds.Walrus
}

// owner is the package that builds the pinnipeds.
func (sealKind) owner() string { return packagePath[pinnipeds.Walrus]() }

// made builds the selected seal or walrus representation from the checked seed.
func (row sealKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	var result pinnipeds.Result
	var err error
	switch row.form {
	case sealLoft:
		result, err = row.loft.Build(from.number)
	case sealDetail:
		result, err = pinnipeds.Detailed(row.look, from.number)
	case sealBones:
		result, err = pinnipeds.Bones(*row.profile)
	case sealBay:
		result, err = pinnipeds.Bay()
	case sealWalrus:
		result, err = row.walrus.Built()
		if errors.Is(err, pinnipeds.ErrNoParts) {
			return good{}, errGood
		}
	}
	if err != nil {
		return good{}, err
	}
	return good{native: result.Parts, extent: &result.Bounds}, nil
}
