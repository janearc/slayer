package manufacture

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

const gadgetLibraryVersion = "gadget-library/v1"

type gadgetLibrary struct {
	Version   string                     `yaml:"version"`
	Templates map[string][]mechanismNode `yaml:"templates"`
}

// readGadgetLibrary decodes and checks the embedded gadget catalogue records.
func readGadgetLibrary(raw []byte) (gadgetLibrary, error) {
	var book gadgetLibrary
	if len(raw) > 1<<20 {
		return book, fmt.Errorf("library exceeds 1 MiB")
	}
	reading := yaml.NewDecoder(bytes.NewReader(raw))
	reading.KnownFields(true)
	if err := reading.Decode(&book); err != nil {
		return book, err
	}
	if err := reading.Decode(new(any)); err != io.EOF {
		return book, fmt.Errorf("expected one YAML document")
	}
	if book.Version != gadgetLibraryVersion || len(book.Templates) == 0 {
		return book, fmt.Errorf("expected %s and nonempty templates", gadgetLibraryVersion)
	}
	return book, nil
}

// loadLibraries resolves one level of relative YAML libraries. Those
// libraries contain templates and may refer to other loaded templates by name.
func (spec *mechanismSpec) loadLibraries(load func(string) ([]byte, error)) error {
	if len(spec.Libraries) > 16 {
		return fmt.Errorf("assembly declares more than 16 libraries")
	}
	if len(spec.Libraries) > 0 && load == nil {
		return fmt.Errorf("assembly libraries require a source loader")
	}
	spec.templates = map[string][]mechanismNode{}
	loaded := map[string]bool{}
	for _, file := range spec.Libraries {
		if !fs.ValidPath(file) || !strings.HasSuffix(file, ".yaml") || strings.Contains(file, "\\") || loaded[file] {
			return fmt.Errorf("invalid or repeated library %q", file)
		}
		loaded[file] = true
		raw, err := load(file)
		if err != nil {
			return fmt.Errorf("library %s: %w", file, err)
		}
		book, err := readGadgetLibrary(raw)
		if err != nil {
			return fmt.Errorf("library %s: %w", file, err)
		}
		for name, parts := range book.Templates {
			if _, exists := spec.templates[name]; exists || !mechanismName.MatchString(name) || len(parts) == 0 {
				return fmt.Errorf("library %s has an invalid or repeated template %q", file, name)
			}
			spec.templates[name] = parts
		}
	}
	return nil
}
