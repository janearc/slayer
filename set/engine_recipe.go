package set

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/janearc/slayer/manufacture"
	yaml "gopkg.in/yaml.v3"
)

// builtinGadgetPrefix selects an assembly or engine profile from Slayer's assets.
const builtinGadgetPrefix = BuiltinProfileBook + "/"

// engineRecipe reads a V-engine profile and optional bank or cylinder component selection.
func (reading reader) engineRecipe(name, block *yaml.Node) error {
	var file, nameOfPart, bank string
	var cylinder int
	if err := reading.keys(block, map[string]step{
		"engine": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"file":      reading.text(&file),
				"component": reading.text(&nameOfPart),
				"bank":      reading.word(&bank, "left", "right"),
				"cylinder":  reading.integer(&cylinder, 1, 8),
			}, nil); err != nil {
				return err
			}
			return reading.all(value, "an engine profile", "file")
		},
	}, nil); err != nil {
		return err
	}
	var source, builtin string
	var raw []byte
	if file == builtinGadgetPrefix+"wide-v12.yaml" {
		builtin = "wide-v12.yaml"
		raw = manufacture.EmbeddedWideV12Profile()
	} else {
		var err error
		source, raw, err = reading.profileFile(file)
		if err != nil {
			return err
		}
	}
	if source != "" {
		file = source
	}
	spec, err := manufacture.ReadVEngineDisplay(file, raw)
	if err != nil {
		return err
	}
	var row manufacture.Kind
	if nameOfPart != "" {
		row, _, err = manufacture.VEngineComponent(spec, nameOfPart, bank, cylinder)
	} else {
		if bank != "" || cylinder != 0 {
			return reading.refuse(block, "bank and cylinder require an engine component")
		}
		row, err = manufacture.VEngineDisplay(spec)
	}
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: manufacture.VEngineDisplayKind, profileKind: &row,
		profilePath: source, profileBuiltin: builtin, profileDigest: sha256.Sum256(raw)}
	return nil
}

// j58DisplayRecipe reads the J58 display parameters and optional component.
func (reading reader) j58DisplayRecipe(name, block *yaml.Node) error {
	var kind, component string
	var spec manufacture.J58BypassSpec
	if err := reading.keys(block, map[string]step{
		"j58-display": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"kind":              reading.word(&kind, "j58", "j58-test-stand"),
				"component":         reading.text(&component),
				"bypass-diameter-m": reading.number(&spec.DiameterM, 0, 2),
				"envelope-m":        reading.number(&spec.EnvelopeM, 0, 5),
			}, nil); err != nil {
				return err
			}
			return reading.all(value, "a J58 display", "kind", "bypass-diameter-m", "envelope-m")
		},
	}, nil); err != nil {
		return err
	}
	var row manufacture.Kind
	var err error
	switch {
	case component == "":
		row, err = manufacture.J58Display(kind, spec)
	case kind == "j58":
		row, err = manufacture.J58Component(component, spec)
	default:
		return reading.refuse(block, "component requires kind j58")
	}
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: kind, profileKind: &row}
	return nil
}

// jetDisplayRecipe resolves a registered jet display view and its afterburner option.
func (reading reader) jetDisplayRecipe(name, block *yaml.Node) error {
	var kind, view string
	var afterburner bool
	if err := reading.keys(block, map[string]step{
		"jet-display": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"kind":        reading.text(&kind),
				"component":   reading.text(&view),
				"afterburner": reading.boolean(&afterburner),
			}, nil); err != nil {
				return err
			}
			return reading.all(value, "a jet display", "kind")
		},
	}, nil); err != nil {
		return err
	}
	row, err := manufacture.JetDisplayEffect(kind, view, afterburner)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: kind, profileKind: &row}
	return nil
}

// gadgetEngineRecipe resolves a registered engine and the requested display view.
func (reading reader) gadgetEngineRecipe(name, block *yaml.Node) error {
	var kind, view string
	if err := reading.keys(block, map[string]step{
		"gadget-engine": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"kind":      reading.text(&kind),
				"component": reading.text(&view),
			}, nil); err != nil {
				return err
			}
			return reading.all(value, "a gadget engine", "kind")
		},
	}, nil); err != nil {
		return err
	}
	row, err := manufacture.EngineGadgetDisplay(kind, view)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: kind, profileKind: &row}
	return nil
}

// gadgetAssemblyRecipe loads an authored gadget assembly or selects one component from it.
func (reading reader) gadgetAssemblyRecipe(name, block *yaml.Node) error {
	var file, component string
	if err := reading.keys(block, map[string]step{
		"gadget-assembly": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"file":      reading.text(&file),
				"component": reading.text(&component),
			}, nil); err != nil {
				return err
			}
			return reading.all(value, "a gadget assembly", "file")
		},
	}, nil); err != nil {
		return err
	}
	source, raw, err := reading.gadgetAssemblySource(file)
	if err != nil {
		return err
	}
	packaged := strings.HasPrefix(file, builtinGadgetPrefix)
	label := source
	if packaged {
		label = file
	}
	var dependencies []profileDependency
	row, err := manufacture.ReadGadgetAssemblyWithLibraries(label, raw, component, func(relative string) ([]byte, error) {
		name := filepath.Join(filepath.Dir(file), filepath.FromSlash(relative))
		read := reading.profileFile
		if packaged {
			name = builtinGadgetPrefix + path.Join(path.Dir(source), relative)
			read = reading.gadgetAssemblySource
		}
		library, data, err := read(name)
		if err == nil {
			dependencies = append(dependencies, profileDependency{path: library, digest: sha256.Sum256(data)})
		}
		return data, err
	})
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	recipe := Recipe{kind: manufacture.GadgetAssemblyKind, profileKind: &row,
		profilePath: source, profileDigest: sha256.Sum256(raw), profileDependencies: dependencies}
	if packaged {
		recipe.profilePath, recipe.profileBuiltin = "", source
	}
	reading.set.recipes[name.Value] = recipe
	return nil
}

// gadgetAssemblySource resolves a packaged profile or a set-local file.
func (reading reader) gadgetAssemblySource(file string) (string, []byte, error) {
	name, packaged := strings.CutPrefix(file, builtinGadgetPrefix)
	if !packaged {
		return reading.profileFile(file)
	}
	raw, err := fs.ReadFile(manufacture.GadgetAssemblyAssets(), name)
	if err != nil {
		return "", nil, fmt.Errorf("%s: profile %s: %w", reading.file, file, err)
	}
	return name, raw, nil
}
