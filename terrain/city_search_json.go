package terrain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

type citySearchFields CitySearch

type citySearchWire struct {
	*citySearchFields
	Seed json.RawMessage `json:"seed"`
}

// MarshalJSON writes the full-width search seed as a decimal string so a
// decoder with only IEEE-754 numbers can preserve every bit.
func (search CitySearch) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		citySearchFields
		Seed uint64 `json:"seed,string"`
	}{citySearchFields: citySearchFields(search), Seed: search.Seed})
}

// UnmarshalJSON accepts decimal strings and the unquoted integers used in
// earlier plans. The plan's strict field checking also applies inside search.
func (search *CitySearch) UnmarshalJSON(data []byte) error {
	fields := citySearchFields(*search)
	wire := citySearchWire{citySearchFields: &fields}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&wire); err != nil {
		return err
	}
	if len(wire.Seed) != 0 && string(wire.Seed) != "null" {
		decimal := string(wire.Seed)
		if wire.Seed[0] == '"' {
			if err := json.Unmarshal(wire.Seed, &decimal); err != nil {
				return err
			}
		}
		seed, err := strconv.ParseUint(decimal, 10, 64)
		if err != nil {
			return fmt.Errorf("city search seed must be an unsigned 64-bit decimal integer: %w", err)
		}
		fields.Seed = seed
	}
	*search = CitySearch(fields)
	return nil
}
