package authoring_test

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/janearc/slayer/vaults"
	"github.com/janearc/slayer/vaults/authoring"
	"gopkg.in/yaml.v3"
)

const valid = "version: 1\nworld: caprica\nscene: system.yaml\ncameras: {transfer: {name: transfer}}\n"

func TestCapricaAuthoring(t *testing.T) {
	exampleDir := filepath.Join("..", "..", "testdata", "caprica-binary")
	root, err := os.OpenRoot(exampleDir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	source, err := root.Open("vaults-authoring.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	doc, err := authoring.DecodeYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Cameras["local-city"].Name != "caprica-city-epoch" || doc.Cameras["transfer"].Name != "transfer" {
		t.Fatalf("unexpected cameras: %+v", doc.Cameras)
	}
	if !reflect.DeepEqual(doc.Cameras["underwater"].Anchor, []string{"caprica", "ocean"}) {
		t.Fatalf("unexpected underwater anchor: %v", doc.Cameras["underwater"].Anchor)
	}
	if doc.Entities["caprica"].Scale != vaults.ScalePlanetaryBody || doc.Entities["ocean"].Scale != vaults.ScaleLocale {
		t.Fatalf("unexpected Caprica scale labels: %q, %q", doc.Entities["caprica"].Scale, doc.Entities["ocean"].Scale)
	}
	if firstSchool := doc.Generators["school-fish"]; firstSchool.Parent != "school" ||
		firstSchool.Count == nil || *firstSchool.Count != 200 {
		t.Fatalf("unexpected first school: %+v", firstSchool)
	}
	set, err := doc.Scene.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer set.Close()
	var setNames struct {
		Scene struct{ Cameras map[string]yaml.Node }
	}
	if err := yaml.NewDecoder(set).Decode(&setNames); err != nil {
		t.Fatal(err)
	}
	for key, camera := range doc.Cameras {
		if _, exists := setNames.Scene.Cameras[camera.Name]; !exists {
			t.Errorf("camera %q refers to absent set camera %q", key, camera.Name)
		}
	}
	asset, err := doc.Entities["caprica-city-01"].Asset.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	asset.Close()

	companion, err := root.ReadFile("vaults-authoring.yaz")
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := authoring.DecodeYAZ(bytes.NewReader(companion))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(doc, reopened) {
		t.Fatalf("companion authoring values differ: %+v", reopened)
	}

	var yaz, again, yaml bytes.Buffer
	if err := authoring.EncodeYAZ(&yaz, doc); err != nil {
		t.Fatal(err)
	}
	if err := authoring.EncodeYAZ(&again, reopened); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(yaz.Bytes(), again.Bytes()) {
		t.Fatal("round-tripped gzip bytes changed")
	}
	if err := authoring.EncodeYAML(&yaml, reopened); err != nil {
		t.Fatal(err)
	}
	zip, err := gzip.NewReader(&yaz)
	if err != nil {
		t.Fatal(err)
	}
	defer zip.Close()
	if !zip.ModTime.IsZero() || zip.Name != "" || zip.Comment != "" {
		t.Fatalf("unexpected gzip metadata: %+v", zip.Header)
	}
	unzipped := new(bytes.Buffer)
	if _, err := unzipped.ReadFrom(zip); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(unzipped.Bytes(), yaml.Bytes()) {
		t.Fatal("gzip member differs from canonical YAML")
	}
}

func TestYAMLValidation(t *testing.T) {
	doc, err := authoring.DecodeYAML(strings.NewReader(valid + "generators: {test: {kind: city, version: v1, seed: 0}}\n"))
	if err != nil || doc.Generators["test"].Seed == nil || *doc.Generators["test"].Seed != 0 {
		t.Fatalf("explicit zero seed lost: %+v, %v", doc, err)
	}
	for name, input := range map[string]string{
		"multiple documents": valid + "---\n" + valid,
		"duplicate key":      valid + "world: caprica\n",
		"unknown key":        valid + "ships: {}\n",
		"dangling pin":       valid + "pins: {lost: {entity: missing}}\n",
		"bad path":           strings.Replace(valid, "system.yaml", "../system.yaml", 1),
		"bad version":        strings.Replace(valid, "version: 1", "version: 2", 1),
		"tag":                strings.Replace(valid, "world: caprica", "world: !!str caprica", 1),
		"anchor and alias":   valid + "entities: {one: &e {kind: city}, two: *e}\n",
		"null":               valid + "entities: null\n",
		"string coercion":    valid + "generators: {test: {kind: city, version: 1}}\n",
		"integer coercion":   valid + "generators: {test: {kind: city, version: v1, seed: 1.5}}\n",
		"empty asset":        valid + "entities: {city: {kind: city, asset: ''}}\n",
		"missing camera":     strings.Replace(valid, "{transfer: {name: transfer}}", "{}", 1),
		"invalid UTF-8":      valid + "#\xff\n",
		"cycle":              valid + "entities: {one: {kind: city, parent: two}, two: {kind: city, parent: one}}\n",
		"missing parent":     valid + "entities: {city: {kind: city, parent: planet}}\n",
		"missing gen parent": valid + "generators: {test: {kind: fish, version: v1, parent: school}}\n",
		"count overflow":     valid + "generators: {test: {kind: fish, version: v1, count: 4294967296}}\n",
		"unknown scale":      valid + "entities: {city: {kind: city, scale: city-scale}}\n",
		"wrong anchor path": strings.Replace(valid, "name: transfer", "name: transfer, anchor: [ocean]", 1) +
			"entities: {caprica: {kind: planet}, ocean: {kind: ocean, parent: caprica}}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := authoring.DecodeYAML(strings.NewReader(input)); err == nil {
				t.Fatal("accepted invalid YAML")
			}
		})
	}
}

func TestScaleAllowsSkippedAndSharedTiers(t *testing.T) {
	_, err := authoring.DecodeYAML(strings.NewReader(valid + `
entities:
  galaxy: {kind: galaxy, scale: galaxy}
  planet: {kind: planet, scale: planetary-body, parent: galaxy}
  moon: {kind: moon, scale: planetary-body, parent: planet}
  moonlet: {kind: moon, scale: planetary-body, parent: moon}
  city: {kind: city, parent: planet}
`))
	if err != nil {
		t.Fatal(err)
	}
}

func TestGzipBoundsAndIntegrity(t *testing.T) {
	gzipData := func(data string) []byte {
		t.Helper()
		var buffer bytes.Buffer
		zip := gzip.NewWriter(&buffer)
		if _, err := zip.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
		if err := zip.Close(); err != nil {
			t.Fatal(err)
		}
		return buffer.Bytes()
	}
	atLimit := valid + strings.Repeat(" ", authoring.MaxYAMLBytes-len(valid))
	if _, err := authoring.DecodeYAZ(bytes.NewReader(gzipData(atLimit))); err != nil {
		t.Fatalf("at expanded limit: %v", err)
	}

	member := gzipData(valid)
	corrupt := bytes.Clone(member)
	corrupt[len(corrupt)-8] ^= 1
	for name, input := range map[string][]byte{
		"checksum":    corrupt,
		"truncated":   member[:len(member)-1],
		"two members": append(bytes.Clone(member), member...),
		"trailing":    append(bytes.Clone(member), 0),
		"expansion":   gzipData(atLimit + " "),
		"compressed":  bytes.Repeat([]byte{0}, authoring.MaxYAZBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := authoring.DecodeYAZ(bytes.NewReader(input)); err == nil {
				t.Fatal("accepted invalid gzip")
			}
		})
	}
}

func TestAssetPathConfinedToDocumentDirectory(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.yaml")
	if err := os.WriteFile(outside, []byte(valid), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "escape.yaml")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, path := range []authoring.AssetPath{"escape.yaml", "../outside.yaml", "/outside.yaml", "a\\b.yaml", "http://elsewhere/"} {
		file, err := path.Open(root)
		if err == nil {
			file.Close()
			t.Errorf("opened out-of-root path %q", path)
		}
	}
}
