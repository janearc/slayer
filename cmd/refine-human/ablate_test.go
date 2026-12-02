package main

import (
	"math"
	"strings"
	"testing"
)

func ablationFixture() ablationSpec {
	return ablationSpec{
		Variants: []ablationVariant{{Name: "control", SkipMLP: []int{}}, {Name: "skip-31", SkipMLP: []int{31}}},
		Cases:    []ablationCase{{ID: "case-0", Prompt: "hello", MaxTokens: 64}},
	}
}

func TestAblationSpec(t *testing.T) {
	if err := validateAblationSpec(ablationFixture()); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*ablationSpec){
		"masked control":  func(s *ablationSpec) { s.Variants[0].Neurons = []neuronAblation{{Layer: 1, Index: 803}} },
		"negative neuron": func(s *ablationSpec) { s.Variants[1].Neurons = []neuronAblation{{Layer: 1, Index: -1}} },
		"high neuron":     func(s *ablationSpec) { s.Variants[1].Neurons = []neuronAblation{{Layer: 1, Index: 9216}} },
		"shadowed neuron": func(s *ablationSpec) { s.Variants[1].Neurons = []neuronAblation{{Layer: 31, Index: 803}} },
		"duplicate neuron": func(s *ablationSpec) {
			s.Variants[1].Neurons = []neuronAblation{{Layer: 1, Index: 803}, {Layer: 1, Index: 803}}
		},
		"negative cache":     func(s *ablationSpec) { value := int64(-1); s.CacheBytes = &value },
		"large cache":        func(s *ablationSpec) { value := int64(3 << 30); s.CacheBytes = &value },
		"no variants":        func(s *ablationSpec) { s.Variants = nil },
		"many variants":      func(s *ablationSpec) { s.Variants = make([]ablationVariant, 41) },
		"many cases":         func(s *ablationSpec) { s.Cases = make([]ablationCase, 257) },
		"no control":         func(s *ablationSpec) { s.Variants[0].SkipMLP = []int{0} },
		"duplicate variant":  func(s *ablationSpec) { s.Variants[1].Name = "control" },
		"negative layer":     func(s *ablationSpec) { s.Variants[1].SkipMLP = []int{-1} },
		"high layer":         func(s *ablationSpec) { s.Variants[1].SkipMLP = []int{32} },
		"duplicate layer":    func(s *ablationSpec) { s.Variants[1].SkipMLP = []int{31, 31} },
		"empty cases":        func(s *ablationSpec) { s.Cases = nil },
		"duplicate case":     func(s *ablationSpec) { s.Cases = append(s.Cases, s.Cases[0]) },
		"empty prompt":       func(s *ablationSpec) { s.Cases[0].Prompt = "" },
		"large prompt":       func(s *ablationSpec) { s.Cases[0].Prompt = strings.Repeat("x", 65537) },
		"empty case ID":      func(s *ablationSpec) { s.Cases[0].ID = "" },
		"empty variant name": func(s *ablationSpec) { s.Variants[1].Name = "" },
		"zero budget":        func(s *ablationSpec) { s.Cases[0].MaxTokens = 0 },
		"large budget":       func(s *ablationSpec) { s.Cases[0].MaxTokens = 193 },
	} {
		t.Run(name, func(t *testing.T) {
			spec := ablationFixture()
			mutate(&spec)
			if validateAblationSpec(spec) == nil {
				t.Fatal("accepted invalid spec")
			}
		})
	}
}

func TestIndividualNeuronReceipt(t *testing.T) {
	spec := ablationFixture()
	spec.Variants[1].SkipMLP = nil
	spec.Variants[1].Neurons = []neuronAblation{{Layer: 1, Index: 803}}
	if err := validateAblationSpec(spec); err != nil {
		t.Fatal(err)
	}
	valid := ablationRecord{Variant: "skip-31", CaseID: "case-0", InputTokens: 1, Tokens: []int{1}, Terminated: true, Neurons: spec.Variants[1].Neurons, NeuronAudit: []neuronAudit{{Layer: 1, NaturalMaximum: 2}}}
	if err := validateAblationRecord(valid, spec, 1); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*ablationRecord){
		"ignored mask":              func(r *ablationRecord) { r.Neurons = nil },
		"different unit":            func(r *ablationRecord) { r.Neurons = []neuronAblation{{Layer: 1, Index: 804}} },
		"missing audit":             func(r *ablationRecord) { r.NeuronAudit = nil },
		"not zeroed":                func(r *ablationRecord) { r.NeuronAudit[0].ZeroedMaximum = 0.1 },
		"protected channel changed": func(r *ablationRecord) { r.NeuronAudit[0].ProtectedDifference = 0.1 },
		"wrong audit layer":         func(r *ablationRecord) { r.NeuronAudit[0].Layer = 2 },
	} {
		t.Run(name, func(t *testing.T) {
			record := valid
			record.NeuronAudit = append([]neuronAudit(nil), valid.NeuronAudit...)
			mutate(&record)
			if validateAblationRecord(record, spec, 1) == nil {
				t.Fatal("accepted invalid neuron intervention")
			}
		})
	}
}

func TestAblationResponse(t *testing.T) {
	spec := ablationFixture()
	valid := ablationRecord{Variant: "control", CaseID: "case-0", InputTokens: 1, Tokens: []int{1}, Terminated: true, PrefillMilliseconds: 1, DecodeMilliseconds: 2}
	if err := validateAblationRecord(valid, spec, 0); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*ablationRecord){
		"negative memory":        func(r *ablationRecord) { r.ActiveMemoryBytes = -1 },
		"wrong variant":          func(r *ablationRecord) { r.Variant = "skip-31" },
		"wrong case":             func(r *ablationRecord) { r.CaseID = "other" },
		"no input":               func(r *ablationRecord) { r.InputTokens = 0 },
		"too much input":         func(r *ablationRecord) { r.InputTokens = 1025 },
		"negative token":         func(r *ablationRecord) { r.Tokens = []int{-1} },
		"high token":             func(r *ablationRecord) { r.Tokens = []int{248320} },
		"large output":           func(r *ablationRecord) { r.Tokens = make([]int, 65) },
		"negative time":          func(r *ablationRecord) { r.DecodeMilliseconds = -1 },
		"nan time":               func(r *ablationRecord) { r.PrefillMilliseconds = math.NaN() },
		"infinite time":          func(r *ablationRecord) { r.PrefillMilliseconds = math.Inf(1) },
		"unexplained truncation": func(r *ablationRecord) { r.Terminated = false },
	} {
		t.Run(name, func(t *testing.T) {
			record := valid
			mutate(&record)
			if validateAblationRecord(record, spec, 0) == nil {
				t.Fatal("accepted invalid response")
			}
		})
	}
	truncated := valid
	truncated.Tokens = make([]int, 64)
	truncated.Terminated = false
	if err := validateAblationRecord(truncated, spec, 0); err != nil {
		t.Fatal(err)
	}
	if validateAblationRecord(valid, spec, 2) == nil {
		t.Fatal("accepted extra output")
	}
	if validateAblationRecord(valid, spec, -1) == nil {
		t.Fatal("accepted negative position")
	}
}
