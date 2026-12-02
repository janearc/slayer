package set

import "github.com/janearc/slayer/manufacture"

// SpeciesOwners are the species the embedded animal and plant books make,
// each with the import path of the package that builds it, said by the
// kind the book makes of it. A species a book cannot make at its defaults
// is left out. A name two books both have is the first book's, animals
// before plants, in family order.
func SpeciesOwners() map[string]string {
	owners := map[string]string{}
	for _, family := range animalFamilies {
		name, raw, err := manufacture.EmbeddedAnimalBook(family)
		if err != nil {
			continue
		}
		book, err := manufacture.ReadAnimalBook(family, name, raw)
		if err != nil {
			continue
		}
		for _, species := range book.Species() {
			if owner, made := book.Owner(species); made {
				addOwner(owners, species, owner)
			}
		}
	}
	for _, family := range plantFamilies {
		name, raw, err := manufacture.EmbeddedPlantBook(family)
		if err != nil {
			continue
		}
		book, err := manufacture.ReadPlantBook(family, name, raw)
		if err != nil {
			continue
		}
		for _, species := range book.Species() {
			row, err := book.New(manufacture.PlantOptions{Species: species})
			if err == nil {
				addOwner(owners, species, row.Owner())
			}
		}
	}
	return owners
}

// addOwner records a species' owner unless one is there already.
func addOwner(owners map[string]string, species, owner string) {
	if _, there := owners[species]; !there {
		owners[species] = owner
	}
}
