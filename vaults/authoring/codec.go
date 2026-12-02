package authoring

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

const (
	MaxYAMLBytes = 8 << 20
	MaxYAZBytes  = MaxYAMLBytes + (64 << 10)
	maxRecords   = 1024
)

// DecodeYAML reads exactly one bounded authoring document.
func DecodeYAML(in io.Reader) (Document, error) {
	data, err := readBounded(in, MaxYAMLBytes)
	if err != nil {
		return Document{}, fmt.Errorf("read YAML: %w", err)
	}
	return decodeYAML(data)
}

func decodeYAML(data []byte) (Document, error) {
	if !utf8.Valid(data) {
		return Document{}, fmt.Errorf("authoring YAML must be UTF-8")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var node yaml.Node
	if err := dec.Decode(&node); err != nil {
		return Document{}, fmt.Errorf("read YAML document: %w", err)
	}
	if err := dec.Decode(&yaml.Node{}); err != io.EOF {
		return Document{}, fmt.Errorf("expected one YAML document, got additional content: %v", err)
	}
	if err := checkNode(&node, 0); err != nil {
		return Document{}, err
	}

	var doc Document
	dec = yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		return Document{}, fmt.Errorf("decode authoring fields: %w", err)
	}
	if err := doc.Validate(); err != nil {
		return Document{}, err
	}
	return doc, nil
}

func checkNode(node *yaml.Node, depth int) error {
	if depth > 8 {
		return fmt.Errorf("YAML nesting exceeds the authoring format at line %d", node.Line)
	}
	if node.Anchor != "" || node.Kind == yaml.AliasNode ||
		node.Style&yaml.TaggedStyle != 0 || node.ShortTag() == "!!merge" || node.ShortTag() == "!!null" {
		return fmt.Errorf("unsupported YAML feature at line %d", node.Line)
	}
	if node.Kind == yaml.MappingNode {
		if len(node.Content)/2 > maxRecords {
			return fmt.Errorf("mapping exceeds %d entries at line %d", maxRecords, node.Line)
		}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" {
				return fmt.Errorf("expected a string key at line %d", key.Line)
			}
			value := node.Content[i+1]
			if value.Kind == yaml.ScalarNode {
				tag := "!!str"
				if (depth == 1 && key.Value == "version") ||
					(depth == 3 && (key.Value == "seed" || key.Value == "count")) {
					tag = "!!int"
				}
				if value.ShortTag() != tag {
					return fmt.Errorf("expected %s for %q at line %d", tag[2:], key.Value, value.Line)
				}
				if value.Value == "" && key.Value != "text" {
					return fmt.Errorf("empty value for %q at line %d", key.Value, value.Line)
				}
			}
		}
	}
	if node.Kind == yaml.SequenceNode {
		if len(node.Content) > maxRecords {
			return fmt.Errorf("sequence exceeds %d entries at line %d", maxRecords, node.Line)
		}
		for _, child := range node.Content {
			if child.Kind != yaml.ScalarNode || child.ShortTag() != "!!str" {
				return fmt.Errorf("expected a string path segment at line %d", child.Line)
			}
		}
	}
	for _, child := range node.Content {
		if err := checkNode(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// EncodeYAML writes a validated document with stable field and map order.
func EncodeYAML(out io.Writer, doc Document) error {
	data, err := encodeYAML(doc)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, bytes.NewReader(data))
	return err
}

func encodeYAML(doc Document) ([]byte, error) {
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return nil, err
	}
	if len(data) > MaxYAMLBytes {
		return nil, fmt.Errorf("YAML exceeds %d bytes", MaxYAMLBytes)
	}
	return data, nil
}

// DecodeYAZ reads one bounded gzip member containing one bounded YAML document.
// It checks the gzip checksum and rejects trailing bytes and additional members.
func DecodeYAZ(in io.Reader) (Document, error) {
	data, err := readYAZ(in)
	if err != nil {
		return Document{}, err
	}
	return decodeYAML(data)
}

func readYAZ(in io.Reader) ([]byte, error) {
	compressed, err := readBounded(in, MaxYAZBytes)
	if err != nil {
		return nil, fmt.Errorf("read YAZ: %w", err)
	}
	source := bytes.NewReader(compressed)
	zip, err := gzip.NewReader(source)
	if err != nil {
		return nil, fmt.Errorf("open YAZ member: %w", err)
	}
	defer zip.Close()
	zip.Multistream(false)
	data, err := readBounded(zip, MaxYAMLBytes)
	if err != nil {
		return nil, fmt.Errorf("read YAZ member: %w", err)
	}
	if source.Len() != 0 {
		return nil, fmt.Errorf("unexpected bytes after YAZ gzip member")
	}
	return data, nil
}

// EncodeYAZ writes one gzip member with no time, name or comment metadata.
func EncodeYAZ(out io.Writer, doc Document) error {
	data, err := encodeYAML(doc)
	if err != nil {
		return err
	}
	return writeYAZ(out, data)
}

func writeYAZ(out io.Writer, data []byte) error {
	zip := gzip.NewWriter(out)
	if _, err := zip.Write(data); err != nil {
		return err
	}
	return zip.Close()
}

func readBounded(in io.Reader, max int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(in, int64(max)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > max {
		return nil, fmt.Errorf("input exceeds %d bytes", max)
	}
	return data, nil
}
