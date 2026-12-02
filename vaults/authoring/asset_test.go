package authoring_test

import (
	"bytes"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janearc/slayer/vaults/authoring"
	"gopkg.in/yaml.v3"
)

func TestCapricaInlineFixture(t *testing.T) {
	const example = "testdata/caprica-binary"
	repo := filepath.Join("..", "..")
	source, err := os.Open(filepath.Join(repo, example, "vaults-authoring.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	doc, err := authoring.DecodeYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	checkYAZFixture(t, filepath.Join(repo, example, "vaults-authoring.yaz"), doc)

	doc.Scene = authoring.AssetPath(path.Join(example, string(doc.Scene)))
	doc.Assets = make(map[authoring.AssetPath]authoring.InlineAsset)
	add := func(key authoring.AssetPath) []byte {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(string(key))))
		if err != nil {
			t.Fatal(err)
		}
		doc.Assets[key] = authoring.NewInlineAsset(string(content))
		return content
	}
	scene := add(doc.Scene)
	var contents struct {
		Scene struct {
			Recipes map[string]struct {
				Animal struct{ File string }
			}
			World struct{ Spots map[string]yaml.Node }
		}
	}
	if err := yaml.Unmarshal(scene, &contents); err != nil {
		t.Fatal(err)
	}
	for _, recipe := range contents.Scene.Recipes {
		ref := recipe.Animal.File
		if ref == "" {
			continue
		}
		key, err := authoring.ResolveAsset(doc.Scene, ref)
		if err != nil {
			t.Fatal(err)
		}
		add(key)
	}
	for key, entity := range doc.Entities {
		if entity.Asset != "" {
			entity.Asset = authoring.AssetPath(path.Join(example, string(entity.Asset)))
			doc.Entities[key] = entity
			add(entity.Asset)
		}
	}
	if len(doc.Assets) != 7 {
		t.Fatalf("expected the scene, five profiles and one provenance asset, got %d files", len(doc.Assets))
	}
	for _, name := range []string{"azure-flock-art-key", "azure-flock-art-fill", "azure-flock-art-rim"} {
		record := doc.Entities[name]
		if _, ok := contents.Scene.World.Spots[record.Selector]; !ok || record.Parent != "flock" || record.Kind != "light" {
			t.Errorf("flock light %q does not match a scene spot: %+v", name, record)
		}
	}
	if deps := doc.Cameras["local-city"].Dependencies; len(deps) != 1 || deps[0] != "caprica-city-pad" {
		t.Errorf("unexpected city camera dependencies: %v", deps)
	}
	decoded := checkYAZFixture(t, filepath.Join(repo, example, "vaults-authoring-inline.yaz"), doc)
	for key, want := range doc.Assets {
		file, err := decoded.OpenAsset(key, nil)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want.Text {
			t.Errorf("inline asset %q differs from source bytes", key)
		}
	}
}

// SLAYER_REBUILD_CAPRICA_YAZ=1 regenerates both companions from the source
// manifest and its tracked scene assets. Normal test runs only read them.
func checkYAZFixture(t *testing.T, name string, doc authoring.Document) authoring.Document {
	t.Helper()
	var encoded bytes.Buffer
	if err := authoring.EncodeYAZ(&encoded, doc); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SLAYER_REBUILD_CAPRICA_YAZ") == "1" {
		if err := os.WriteFile(name, encoded.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(want, encoded.Bytes()) {
		t.Fatalf("fixture %s does not match deterministic encoding", name)
	}
	decoded, err := authoring.DecodeYAZ(bytes.NewReader(want))
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestInlinePathResolutionAndValidation(t *testing.T) {
	base := authoring.AssetPath("scenes/caprica/main.yaml")
	got, err := authoring.ResolveAsset(base, "../../profiles/fish.yaml")
	if err != nil || got != "profiles/fish.yaml" {
		t.Fatalf("resolved path %q, error %v", got, err)
	}
	for _, ref := range []string{"../../../outside.yaml", "/outside.yaml", "x//file.yaml", "https://example.org/asset", "x\\file.yaml"} {
		if result, err := authoring.ResolveAsset(base, ref); err == nil {
			t.Errorf("resolved invalid reference %q to %q", ref, result)
		}
	}

	doc, err := authoring.DecodeYAML(strings.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	good := authoring.NewInlineAsset("some text\r\nwith preserved line endings\n")
	doc.Assets = map[authoring.AssetPath]authoring.InlineAsset{doc.Scene: good}
	var encoded bytes.Buffer
	if err := authoring.EncodeYAZ(&encoded, doc); err != nil {
		t.Fatal(err)
	}
	decoded, err := authoring.DecodeYAZ(&encoded)
	if err != nil || decoded.Assets[doc.Scene] != good {
		t.Fatalf("inline bytes did not round trip: %v", err)
	}
	for name, assets := range map[string]map[authoring.AssetPath]authoring.InlineAsset{
		"missing scene":    {"other.yaml": good},
		"bad digest":       {doc.Scene: {SHA256: good.SHA256, Text: "changed"}},
		"outside key":      {doc.Scene: good, "../outside.yaml": good},
		"file tree clash":  {doc.Scene: good, "folder": good, "folder/inside.yaml": good},
		"asset byte limit": {doc.Scene: authoring.NewInlineAsset(strings.Repeat("a", authoring.MaxInlineAssetBytes+1))},
		"total byte limit": {
			doc.Scene: authoring.NewInlineAsset(strings.Repeat("a", authoring.MaxInlineAssetBytes)),
			"second":  authoring.NewInlineAsset(strings.Repeat("b", authoring.MaxInlineAssetBytes)),
			"third":   good,
		},
	} {
		t.Run(name, func(t *testing.T) {
			doc.Assets = assets
			if err := doc.Validate(); err == nil {
				t.Fatal("accepted invalid inline assets")
			}
		})
	}
}

func TestEmptyInlineAssetsCannotReadExternalScene(t *testing.T) {
	if _, err := authoring.DecodeYAML(strings.NewReader(valid + "assets: {}\n")); err == nil {
		t.Fatal("decoded a document with an explicit empty inline map")
	}
	doc, err := authoring.DecodeYAML(strings.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, string(doc.Scene)), []byte("external scene"), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	file, err := doc.OpenAsset(doc.Scene, root)
	if err != nil {
		t.Fatal(err)
	}
	file.Close()

	doc.Assets = map[authoring.AssetPath]authoring.InlineAsset{}
	if err := authoring.EncodeYAZ(io.Discard, doc); err == nil {
		t.Fatal("encoded a document with an explicit empty inline map")
	}
	file, err = doc.OpenAsset(doc.Scene, root)
	if err == nil {
		file.Close()
		t.Fatal("empty inline map fell back to disk")
	}
}
