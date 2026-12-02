package main

import "testing"

func TestProbeContract(t *testing.T) {
	valid := probeResponse{TokenCount: 163, Final: make([]tokenScore, 10), Layers: make([]layerResult, 31)}
	for index := range valid.Layers {
		valid.Layers[index] = layerResult{Layer: index, Jacobian: make([]tokenScore, 10), Direct: make([]tokenScore, 10)}
	}
	if err := validateProbe(valid); err != nil {
		t.Fatal(err)
	}
	masked := valid
	masked.SkipMLP = []int{30}
	if err := validateProbeAgainst(probeRequest{SkipMLP: []int{30}}, masked); err != nil {
		t.Fatal(err)
	}
	if validateProbeAgainst(probeRequest{SkipMLP: []int{24}}, masked) == nil {
		t.Fatal("accepted a different ablation")
	}
	if validateProbeAgainst(probeRequest{}, masked) == nil {
		t.Fatal("accepted a masked control")
	}
	if validateProbeAgainst(probeRequest{SkipMLP: []int{30}}, valid) == nil {
		t.Fatal("accepted an unchanged ablation")
	}
	changed := valid
	changed.ForwardDifference = 0.01
	if validateProbe(changed) == nil {
		t.Fatal("accepted unequal forwards")
	}
	changed = valid
	changed.Final = nil
	if validateProbe(changed) == nil {
		t.Fatal("accepted missing final tokens")
	}
	changed = valid
	changed.TokenCount = 1025
	if validateProbe(changed) == nil {
		t.Fatal("accepted an oversized prompt")
	}
	changed = valid
	changed.Layers = append([]layerResult(nil), valid.Layers...)
	changed.Layers[3].Layer = 7
	if validateProbe(changed) == nil {
		t.Fatal("accepted incorrect layer order")
	}
	changed = valid
	changed.Layers = append([]layerResult(nil), valid.Layers...)
	changed.Layers[3].Direct = nil
	if validateProbe(changed) == nil {
		t.Fatal("accepted a missing direct baseline")
	}
}
