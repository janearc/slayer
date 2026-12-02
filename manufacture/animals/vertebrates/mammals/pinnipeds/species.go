package pinnipeds

import (
	"maps"
	"slices"
)

// Species returns the names of the book's species in order, read from the
// book's own rows.
func (book *Book) Species() []string {
	if book == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(book.profiles))
}
