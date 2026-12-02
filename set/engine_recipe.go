package set

import (
	"crypto/sha256"
	"path/filepath"

	"github.com/janearc/slayer/manufacture"
	yaml "gopkg.in/yaml.v3"
)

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
	path, raw, err := reading.profileFile(file)
	if err != nil {
		return err
	}
	spec, err := manufacture.ReadVEngineDisplay(path, raw)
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
		profilePath: path, profileDigest: sha256.Sum256(raw)}
	return nil
}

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
	path, raw, err := reading.profileFile(file)
	if err != nil {
		return err
	}
	var dependencies []profileDependency
	row, err := manufacture.ReadGadgetAssemblyWithLibraries(path, raw, component, func(relative string) ([]byte, error) {
		library, data, err := reading.profileFile(filepath.Join(filepath.Dir(file), filepath.FromSlash(relative)))
		if err == nil {
			dependencies = append(dependencies, profileDependency{path: library, digest: sha256.Sum256(data)})
		}
		return data, err
	})
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: manufacture.GadgetAssemblyKind, profileKind: &row,
		profilePath: path, profileDigest: sha256.Sum256(raw), profileDependencies: dependencies}
	return nil
}
