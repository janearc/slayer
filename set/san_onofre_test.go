package set

import (
	"bytes"
	"os"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

func TestSanOnofreAssemblyProfilesMatchSchema(t *testing.T) {
	const schemaFile = "../gadgets/assembly/gadget-assembly.schema.json"
	raw, err := os.ReadFile(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemaFile, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"site", "reactor", "turbine-generator"} {
		raw, err := os.ReadFile(movedSet(t, "san-onofre/"+name+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		var profile any
		if err := yaml.Unmarshal(raw, &profile); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(profile); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if err := schema.Validate(map[string]any{"version": "gadget-assembly/v1"}); err == nil {
		t.Fatal("accepted a profile without its required content")
	}
}
