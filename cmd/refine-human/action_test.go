package main

import "testing"

func TestRelativeEdit(t *testing.T) {
	source := map[string]float64{"hip_breadth_ratio": 0.97}
	for _, check := range []struct {
		raw   string
		value float64
		good  bool
	}{
		{`{"field":"hip_breadth_ratio","op":"multiply","value":1.025}`, 0.99425, true},
		{`{"field":"hip_breadth_ratio","op":"add","value":0.02}`, 0.99, true},
		{`{"field":"hip_breadth_ratio","op":"set","value":1.01}`, 1.01, true},
		{`{"field":"hip_breadth_ratio","op":"delete","value":1}`, 0, false},
		{`{"field":"other","op":"multiply","value":1.025}`, 0, false},
		{`{"field":"hip_breadth_ratio","op":"multiply","value":null}`, 0, false},
		{`{"field":"hip_breadth_ratio","field":"other","op":"set","value":1}`, 0, false},
		{`{"field":"hip_breadth_ratio","op":"set","value":1,"extra":0}`, 0, false},
	} {
		patch, err := resolveAction(check.raw, source)
		if (err == nil) != check.good {
			t.Errorf("%s: %v", check.raw, err)
		}
		if check.good && patch["hip_breadth_ratio"] != check.value {
			t.Errorf("%s: %v", check.raw, patch)
		}
	}
}
