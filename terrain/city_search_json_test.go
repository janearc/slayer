package terrain

import (
	"encoding/json"
	"testing"
)

func TestCitySearchJSONPreservesFullWidthSeed(t *testing.T) {
	const seed = 18446744073709551615 // maximum unsigned 64-bit value
	const decimal = "18446744073709551615"
	for _, encoded := range []string{decimal, `"` + decimal + `"`} {
		var search CitySearch
		if err := json.Unmarshal([]byte(`{"seed":`+encoded+`,"candidates":12}`), &search); err != nil {
			t.Fatal(err)
		}
		if search.Seed != seed || search.Candidates != 12 {
			t.Fatalf("search decoded as %+v", search)
		}
		raw, err := json.Marshal(search)
		if err != nil {
			t.Fatal(err)
		}
		var read map[string]any
		if err := json.Unmarshal(raw, &read); err != nil {
			t.Fatal(err)
		}
		if read["seed"] != decimal {
			t.Fatalf("search seed encoded as %#v, want decimal text", read["seed"])
		}
	}
	var search CitySearch
	if err := json.Unmarshal([]byte(`{"seed":"18446744073709551616"}`), &search); err == nil {
		t.Fatal("unsigned 64-bit overflow was accepted")
	}
	if err := json.Unmarshal([]byte(`{"seed":"1","candidatez":12}`), &search); err == nil {
		t.Fatal("unknown search key was accepted")
	}
}
