package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// decodePatch reads the prediction as a strict JSON mapping of controls to numbers.
func decodePatch(raw string) (map[string]float64, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return nil, fmt.Errorf("patch must be an object")
	}
	patch := map[string]float64{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("patch key must be text")
		}
		if _, duplicate := patch[key]; duplicate {
			return nil, fmt.Errorf("duplicate patch key")
		}
		var value any
		if err = decoder.Decode(&value); err != nil {
			return nil, err
		}
		number, ok := value.(float64)
		if !ok {
			return nil, fmt.Errorf("patch values must be numbers")
		}
		patch[key] = number
	}
	if _, err = decoder.Token(); err != nil {
		return nil, err
	}
	if _, err = decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after patch")
	}
	return patch, nil
}
