package manufacture

// Species lists the species of the book's family in order, as that
// family's own book says them. A book with none returns none.
func (book *AnimalBook) Species() []string {
	if book == nil {
		return nil
	}
	switch book.family {
	case "fish":
		return book.fish.book.Species()
	case "bird":
		return book.bird.book.Species()
	case "pinniped":
		return book.pinniped.book.Species()
	case "theropod":
		return book.theropod.book.Species()
	case "squid":
		return book.squid.book.Species()
	case "whale":
		return book.whale.book.Species()
	case "reptile":
		return book.reptile.book.Species()
	case "snake":
		return book.snake.book.Species()
	case "sauropod":
		return book.sauropod.book.Species()
	}
	return nil
}

// Owner is the import path of the package that builds the kind a species
// of the book is, said by the kind's own row, and whether the book makes
// the species at its defaults.
func (book *AnimalBook) Owner(species string) (string, bool) {
	row, err := book.New(AnimalOptions{Species: species})
	if err != nil {
		return "", false
	}
	return row.Owner(), true
}
