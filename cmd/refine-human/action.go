package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"strings"
)

// resolveAction uses the field/op/value protocol of the film edit fixture.
func resolveAction(raw string, source map[string]float64) (map[string]float64, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	first, err := decoder.Token()
	if err != nil || first != json.Delim('{') {
		return nil, fmt.Errorf("action must be an object")
	}
	object := map[string]any{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("action key must be text")
		}
		if _, exists := object[key]; exists {
			return nil, fmt.Errorf("duplicate action field")
		}
		var value any
		if err = decoder.Decode(&value); err != nil {
			return nil, err
		}
		object[key] = value
	}
	if _, err = decoder.Token(); err != nil {
		return nil, err
	}
	if _, err = decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing action data")
	}
	field, fieldOK := object["field"].(string)
	operation, operationOK := object["op"].(string)
	value, valueOK := object["value"].(float64)
	current, known := source[field]
	if len(object) != 3 || !fieldOK || !operationOK || !valueOK || !known {
		return nil, fmt.Errorf("action needs one supported field, op, and numeric value")
	}
	applied, err := applyDecimal(current, value, operation)
	if err != nil {
		return nil, err
	}
	return map[string]float64{field: applied}, nil
}

// Decimal arithmetic makes the result independent of intermediate binary rounding.
func applyDecimal(current, value float64, operation string) (float64, error) {
	left, leftOK := new(big.Rat).SetString(fmt.Sprint(current))
	right, rightOK := new(big.Rat).SetString(fmt.Sprint(value))
	if !leftOK || !rightOK {
		return 0, fmt.Errorf("invalid decimal operands")
	}
	switch operation {
	case "set":
		left = right
	case "add":
		left.Add(left, right)
	case "multiply":
		left.Mul(left, right)
	default:
		return 0, fmt.Errorf("unsupported operation %q", operation)
	}
	result, _ := left.Float64()
	return result, nil
}

const actionInstruction = "Return one JSON Slayer human edit with field, op and value. Allowed fields are shoulder_breadth_ratio and hip_breadth_ratio. Operations: set replaces the current ratio; add adds a signed amount; multiply uses a factor. For a percentage increase use multiply and value 1 + percent/100. For a percentage decrease use multiply and value 1 - percent/100. Emit only the requested edit. Preserve the other controls and all other scene state. Current controls and pilot bounds follow."
