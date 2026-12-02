package pinnipeds

import (
	"errors"

	"github.com/janearc/slayer/manufacture/geometry"
)

// ErrNoParts is what Built says when the walrus came out as no things.
var ErrNoParts = errors.New("pinnipeds: the walrus made no parts")

// Built is the walrus as a Result: the things Build makes, and the one box,
// in the walrus's own frame, that holds each of them where it is placed.
func (row *Walrus) Built() (Result, error) {
	parts, err := row.Build()
	if err != nil {
		return Result{}, err
	}
	if len(parts) == 0 {
		return Result{}, ErrNoParts
	}
	bounds := geometry.Transformed(parts[0].Shape.Bounds(), parts[0].At(0))
	for _, part := range parts[1:] {
		bounds = geometry.Enclosing(bounds, geometry.Transformed(part.Shape.Bounds(), part.At(0)))
	}
	return Result{Parts: parts, Bounds: bounds}, nil
}
