package manufacture

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
)

// GadgetAssemblyKind is the set recipe type for YAML-authored assemblies.
const GadgetAssemblyKind = "gadget-assembly"

//go:embed propulsion/*.yaml propulsion/libraries/*.yaml
var propulsionProfiles embed.FS

// GadgetAssemblyAssets supplies the packaged native profiles and their relative libraries.
func GadgetAssemblyAssets() fs.FS { return propulsionProfiles }

var propulsionBook = sync.OnceValue(func() map[string]*mechanismProfile {
	files, err := propulsionProfiles.ReadDir("propulsion")
	if err != nil {
		panic(err)
	}
	rows := make(map[string]*mechanismProfile, len(files))
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		name := strings.TrimSuffix(file.Name(), ".yaml")
		rows[name] = &mechanismProfile{file: "propulsion/" + file.Name(), name: name}
	}
	return rows
})

type mechanismProfile struct {
	file, name string
	once       sync.Once
	view       mechanismView
	err        error
}

// load checks and caches the mechanism profile the first time it is used.
func (row *mechanismProfile) load() (mechanismView, error) {
	row.once.Do(func() {
		spec, err := readEmbeddedMechanism(row.file)
		if err == nil {
			row.view, err = mechanismSelection(spec, "assembled")
		}
		if err == nil && row.view.name != row.name {
			err = fmt.Errorf("profile names %q, expected %q", row.view.name, row.name)
		}
		if err != nil {
			row.err = fmt.Errorf("%s: %w", row.file, err)
		}
	})
	return row.view, row.err
}

// made builds the mechanism view at the default detail.
func (row *mechanismProfile) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt loads the checked mechanism and builds the requested detail.
func (row *mechanismProfile) madeAt(from seed, detail string) (good, error) {
	view, err := row.load()
	if err != nil {
		return good{}, err
	}
	return view.madeAt(from, detail)
}

// extent returns the checked view’s local bounds.
func (row *mechanismProfile) extent(from seed) (maths.Box, error) {
	view, err := row.load()
	if err != nil {
		return maths.Box{}, err
	}
	return view.extent(from)
}

// gadgetAssemblyView resolves a construction kind to its supported assembly view.
func gadgetAssemblyView(row Kind) (mechanismView, bool, error) {
	switch made := row.how.(type) {
	case mechanismView:
		return made, true, nil
	case *mechanismProfile:
		view, err := made.load()
		return view, true, err
	default:
		return mechanismView{}, false, nil
	}
}

// GadgetAssemblyProvider opens the same assembly that set staging uses, for
// consumers such as a Locket that need named mounting frames and timed poses.
func GadgetAssemblyProvider(row Kind) (assembly.Provider, error) {
	view, known, err := gadgetAssemblyView(row)
	if err != nil {
		return nil, err
	}
	if !known {
		return nil, fmt.Errorf("manufacture: %q is not a YAML gadget assembly", row.name)
	}
	return view, nil
}

// GadgetAssemblyInventory gives catalogue consumers the assembly's authored
// claim boundary and number of driven leaf solid instances.
type GadgetAssemblyInventory struct {
	MovingParts   int    `json:"moving-parts"`
	GeometryNotes string `json:"geometry-notes"`
}

// GadgetAssemblyInventoryOf reports moving leaves for a YAML gadget kind.
func GadgetAssemblyInventoryOf(row Kind) (*GadgetAssemblyInventory, error) {
	view, known, err := gadgetAssemblyView(row)
	if err != nil || !known {
		return nil, err
	}
	result := &GadgetAssemblyInventory{GeometryNotes: view.notes}
	for _, part := range view.parts {
		if part.animated {
			result.MovingParts++
		}
	}
	return result, nil
}

// readEmbeddedMechanism reads and validates one embedded mechanism source.
func readEmbeddedMechanism(file string) (mechanismSpec, error) {
	raw, err := propulsionProfiles.ReadFile(file)
	if err != nil {
		return mechanismSpec{}, err
	}
	spec, err := readMechanism(raw)
	if err == nil {
		err = spec.loadLibraries(func(name string) ([]byte, error) {
			return propulsionProfiles.ReadFile(path.Join(path.Dir(file), name))
		})
	}
	return spec, err
}
