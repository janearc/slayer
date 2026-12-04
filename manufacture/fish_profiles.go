package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/fishes"
)

// FishOptions chooses a single fish, a glide, its bones, or a school.
type FishOptions = fishes.FishOptions

// FishProfiles wraps a checked family book for manufacture recipes.
type FishProfiles struct{ book *fishes.FishProfiles }

// ReadFishProfiles reads and checks a fish species book.
func ReadFishProfiles(file string, raw []byte) (*FishProfiles, error) {
	book, err := fishes.ReadFishProfiles(file, raw)
	if err != nil {
		return nil, err
	}
	return &FishProfiles{book: book}, nil
}

// NewFish checks the named species and options and returns its recipe.
func (book *FishProfiles) NewFish(name string, options FishOptions) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("manufacture: no fish profile book")
	}
	recipe, err := book.book.NewFish(name, options)
	if err != nil {
		return Kind{}, err
	}
	return Kind{name: name, how: fishRow{recipe}}, nil
}

// NewPacificBluefinTuna constructs the Pacific bluefin tuna recipe from this book with the supplied options.
func (b *FishProfiles) NewPacificBluefinTuna(o FishOptions) (Kind, error) {
	return b.NewFish("pacific-bluefin-tuna", o)
}

// NewCaliforniaYellowtail constructs the California yellowtail recipe from this book with the supplied options.
func (b *FishProfiles) NewCaliforniaYellowtail(o FishOptions) (Kind, error) {
	return b.NewFish("california-yellowtail", o)
}

// NewCaliforniaBarracuda constructs the California barracuda recipe from this book with the supplied options.
func (b *FishProfiles) NewCaliforniaBarracuda(o FishOptions) (Kind, error) {
	return b.NewFish("california-barracuda", o)
}

// NewPacificSardine constructs the Pacific sardine recipe from this book with the supplied options.
func (b *FishProfiles) NewPacificSardine(o FishOptions) (Kind, error) {
	return b.NewFish("pacific-sardine", o)
}

// NewConvictTang constructs the convict tang recipe from this book with the supplied options.
func (b *FishProfiles) NewConvictTang(o FishOptions) (Kind, error) {
	return b.NewFish("convict-tang", o)
}

// NewDuskyGrouper constructs the dusky grouper recipe from this book with the supplied options.
func (b *FishProfiles) NewDuskyGrouper(o FishOptions) (Kind, error) {
	return b.NewFish("dusky-grouper", o)
}

// NewMediterraneanChromis constructs the Mediterranean chromis recipe from this book with the supplied options.
func (b *FishProfiles) NewMediterraneanChromis(o FishOptions) (Kind, error) {
	return b.NewFish("mediterranean-chromis", o)
}

// NewEuropeanPerch constructs the European perch recipe from this book with the supplied options.
func (b *FishProfiles) NewEuropeanPerch(o FishOptions) (Kind, error) {
	return b.NewFish("european-perch", o)
}

// NewFlatheadGreyMullet constructs the flathead grey mullet recipe from this book with the supplied options.
func (b *FishProfiles) NewFlatheadGreyMullet(o FishOptions) (Kind, error) {
	return b.NewFish("flathead-grey-mullet", o)
}
