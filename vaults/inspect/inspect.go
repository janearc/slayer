// Package inspect queries one authored camera of a Caprica Vaults
// document against a vault database and writes what it finds as JSON:
// catalogue metadata and scope visits. It does not render or stage fish
// meshes. The catalogue is a prototype; see vaults/caprica.
package inspect

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/janearc/slayer/vaults/authoring"
	"github.com/janearc/slayer/vaults/boltstore"
	"github.com/janearc/slayer/vaults/caprica"
)

// openTimeout is how long the vault database may take to open before
// the query gives up.
const openTimeout = 5 * time.Second

// Request is one query: the document, the authored camera to ask, the
// vault database to ask it against, the elapsed scene time, and whether
// body-attached metadata is carried along the native orbit.
type Request struct {
	// Document is the absolute path of the .yaz document.
	Document string
	// Camera is the authored camera's name.
	Camera string
	// Store is the absolute path of the bbolt database.
	Store string
	// At is the elapsed scene time to ask at.
	At time.Duration
	// OrbitalPreview translates body-attached catalogue metadata along
	// the native orbit.
	OrbitalPreview bool
}

// Run answers the request, writing the catalogue's result to out as
// indented JSON. The database is opened, and made if it is not there.
func Run(request Request, out io.Writer) error {
	doc, err := decode(request.Document)
	if err != nil {
		return err
	}
	store, err := boltstore.New(request.Store, openTimeout)
	if err != nil {
		return err
	}
	catalogue, err := caprica.Load(*doc, filepath.Dir(request.Document),
		store)
	if err != nil {
		return err
	}
	selectView := catalogue.Select
	if request.OrbitalPreview {
		selectView = catalogue.SelectOrbitalPreview
	}
	result, err := selectView(context.Background(), request.Camera,
		request.At)
	if err != nil {
		return err
	}
	// The full catalogue result contains named dependencies and locket IDs.
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

// decode is the document at path, read and closed.
func decode(path string) (*authoring.Document, error) {
	input, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	doc, readErr := authoring.DecodeYAZ(input)
	closeErr := input.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return &doc, nil
}
