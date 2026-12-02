package main

import "testing"

func TestVerifyEdit(t *testing.T) {
	for _, check := range []struct {
		raw  string
		good bool
	}{
		{`{"shoulder_breadth_ratio":1.0}`, true},
		{`{"hip_breadth_ratio":1.0}`, false},
		{`{"shoulder_breadth_ratio":0.95}`, false},
		{`{"shoulder_breadth_ratio":1.11}`, false},
		{`{"shoulder_breadth_ratio":1.0,"hip_breadth_ratio":1.0}`, false},
		{`{"shoulder_breadth_ratio":null}`, false},
		{`{"shoulder_breadth_ratio":1.0,"shoulder_breadth_ratio":1.01}`, false},
		{`{"shoulder_breadth_ratio":1.0} trailing`, false},
	} {
		_, err := verify(check.raw, turn{Field: "shoulder_breadth_ratio", Direction: 1}, map[string]float64{"shoulder_breadth_ratio": 0.95})
		if (err == nil) != check.good {
			t.Errorf("%s: %v", check.raw, err)
		}
	}
}

func TestExactTarget(t *testing.T) {
	target := 0.969
	source := map[string]float64{"shoulder_breadth_ratio": 0.95}
	asked := turn{Field: "shoulder_breadth_ratio", Target: &target}
	for _, check := range []struct {
		raw  string
		good bool
	}{
		{`{"shoulder_breadth_ratio":0.969}`, true},
		{`{"shoulder_breadth_ratio":0.97}`, false},
		{`["shoulder_breadth_ratio",0.969]`, false},
		{`{"shoulder_breadth_ratio":"0.969"}`, false},
	} {
		_, err := verify(check.raw, asked, source)
		if (err == nil) != check.good {
			t.Errorf("%s: %v", check.raw, err)
		}
	}
}
func TestRefuseMissingScene(t *testing.T) {
	if checkScene(map[string]any{}) == nil {
		t.Fatal("missing specimen accepted")
	}
}

func TestEscapedDuplicate(t *testing.T) {
	_, err := decodePatch(`{"shoulder_breadth_ratio":1.0,"\u0073houlder_breadth_ratio":1.01}`)
	if err == nil {
		t.Fatal("duplicate escaped key accepted")
	}
}

func TestReasonedReply(t *testing.T) {
	reply, err := finalReply("calculation\n</think>\n{\"hip_breadth_ratio\":0.9894}", true)
	if err != nil || reply != `{"hip_breadth_ratio":0.9894}` {
		t.Fatalf("%q %v", reply, err)
	}
	if _, err = finalReply("still calculating", true); err == nil {
		t.Fatal("unfinished reasoning accepted")
	}
	reply, err = finalReply(`{"hip_breadth_ratio":1.0}`, false)
	if err != nil || reply != `{"hip_breadth_ratio":1.0}` {
		t.Fatal("plain output changed")
	}
}
