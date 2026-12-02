package authoring

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// DecodeConstructionYAML reads one bounded version-2 construction document.
func DecodeConstructionYAML(in io.Reader) (Construction, error) {
	data, err := readBounded(in, MaxYAMLBytes)
	if err != nil {
		return Construction{}, fmt.Errorf("read construction YAML: %w", err)
	}
	return decodeConstruction(data)
}

// DecodeConstructionYAZ reads one bounded gzip member of construction YAML.
func DecodeConstructionYAZ(in io.Reader) (Construction, error) {
	data, err := readYAZ(in)
	if err != nil {
		return Construction{}, err
	}
	return decodeConstruction(data)
}

// EncodeConstructionYAML writes validated construction YAML in stable order.
func EncodeConstructionYAML(out io.Writer, doc Construction) error {
	data, err := encodeConstruction(doc)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, bytes.NewReader(data))
	return err
}

// EncodeConstructionYAZ writes deterministic gzip-compressed construction YAML.
func EncodeConstructionYAZ(out io.Writer, doc Construction) error {
	data, err := encodeConstruction(doc)
	if err != nil {
		return err
	}
	return writeYAZ(out, data)
}

func encodeConstruction(doc Construction) ([]byte, error) {
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return nil, err
	}
	if len(data) > MaxYAMLBytes {
		return nil, fmt.Errorf("construction YAML exceeds %d bytes", MaxYAMLBytes)
	}
	if err := checkConstructionYAML(data); err != nil {
		return nil, err
	}
	return data, nil
}

func decodeConstruction(data []byte) (Construction, error) {
	if err := checkConstructionYAML(data); err != nil {
		return Construction{}, err
	}
	var doc Construction
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		return Construction{}, fmt.Errorf("decode construction fields: %w", err)
	}
	if err := doc.Validate(); err != nil {
		return Construction{}, err
	}
	return doc, nil
}

func checkConstructionYAML(data []byte) error {
	if !utf8.Valid(data) {
		return fmt.Errorf("construction YAML must be UTF-8")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		return fmt.Errorf("read construction YAML: %w", err)
	}
	if err := dec.Decode(&yaml.Node{}); err != io.EOF {
		return fmt.Errorf("expected one construction YAML document, got additional content: %v", err)
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("construction YAML requires a root mapping")
	}
	return checkConstructionNode(doc.Content[0], nil)
}

func checkConstructionNode(node *yaml.Node, path []string) error {
	if len(path) > 6 || node.Anchor != "" || node.Kind == yaml.AliasNode ||
		node.Style&yaml.TaggedStyle != 0 {
		return fmt.Errorf("unsupported construction YAML feature at line %d", node.Line)
	}
	switch node.Kind {
	case yaml.MappingNode:
		if len(node.Content)/2 > maxRecords {
			return fmt.Errorf("mapping exceeds %d entries at line %d", maxRecords, node.Line)
		}
		seen := make(map[string]bool, len(node.Content)/2)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" || key.Anchor != "" ||
				key.Style&yaml.TaggedStyle != 0 {
				return fmt.Errorf("expected a plain string key at line %d", key.Line)
			}
			if seen[key.Value] {
				return fmt.Errorf("repeated key %q at line %d", key.Value, key.Line)
			}
			seen[key.Value] = true
			if err := checkConstructionNode(node.Content[i+1], append(path, key.Value)); err != nil {
				return err
			}
		}
		if len(path) == 2 && path[0] == "views" && (!seen["anchor"] || !seen["tick"]) {
			return fmt.Errorf("view %q needs explicit anchor and tick fields at line %d", path[1], node.Line)
		}
	case yaml.SequenceNode:
		if len(node.Content) > maxRecords {
			return fmt.Errorf("sequence exceeds %d entries at line %d", maxRecords, node.Line)
		}
		for _, child := range node.Content {
			if child.Kind != yaml.ScalarNode {
				return fmt.Errorf("expected a string list item at line %d", child.Line)
			}
			if err := checkConstructionNode(child, append(path, "")); err != nil {
				return err
			}
		}
	case yaml.ScalarNode:
		tag := node.ShortTag()
		if !constructionScalarOK(path, tag) {
			return fmt.Errorf("unexpected %s scalar at line %d for %q", tag, node.Line, path)
		}
	}
	return nil
}

func constructionScalarOK(path []string, tag string) bool {
	if slices.Equal(path, []string{"version"}) {
		return tag == "!!int"
	}
	if len(path) == 3 && ((path[0] == "views" && path[2] == "tick") ||
		(path[0] == "recipes" && (path[2] == "seed" || path[2] == "count"))) {
		return tag == "!!int"
	}
	if len(path) == 4 && path[0] == "relations" && path[2] == "distance" && path[3] == "value" {
		return tag == "!!int" || tag == "!!float"
	}
	return tag == "!!str"
}
