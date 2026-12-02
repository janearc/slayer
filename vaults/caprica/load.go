package caprica

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/janearc/slayer/set"
	"github.com/janearc/slayer/vaults"
	"github.com/janearc/slayer/vaults/authoring"
)

// Load reads an embedded scene and profiles without filesystem fallback. In
// external mode it opens a regular scene asset of at most 16 MiB beneath the authoring
// document's directory, then uses Slayer's set reader. Use trusted set assets in a stable directory.
// A set's own references retain their existing resolution rules.
func Load(doc authoring.Document, directory string, store vaults.Store) (*Catalog, error) {
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	if doc.Assets != nil {
		scene, _, err := readInline(doc)
		if err != nil {
			return nil, err
		}
		return New(doc, scene, store)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	local, err := filepath.Localize(string(doc.Scene))
	if err != nil {
		return nil, err
	}
	info, err := root.Stat(local)
	if err != nil {
		return nil, err
	}
	const maxSetAssetBytes = 16 << 20
	if !info.Mode().IsRegular() || info.Size() > maxSetAssetBytes {
		return nil, fmt.Errorf("Caprica scene asset %q must be a regular file no larger than %d bytes", doc.Scene, maxSetAssetBytes)
	}
	asset, err := doc.Scene.Open(root)
	if err != nil {
		return nil, err
	}
	defer asset.Close()
	info, err = asset.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("Caprica scene asset %q must be a regular file", doc.Scene)
	}
	data, err := io.ReadAll(io.LimitReader(asset, maxSetAssetBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSetAssetBytes {
		return nil, fmt.Errorf("Caprica scene asset %q exceeds %d bytes", doc.Scene, maxSetAssetBytes)
	}
	scene, err := set.Read(filepath.Join(directory, local), data)
	if err != nil {
		return nil, err
	}
	return New(doc, scene, store)
}

// RenderSource reads the embedded Caprica world and resolves a named view
// to its set camera. The returned world is the complete native set.
func RenderSource(doc authoring.Document, view string) (set.Set, []byte, string, error) {
	if err := doc.Validate(); err != nil {
		return set.Set{}, nil, "", err
	}
	if doc.Assets == nil {
		return set.Set{}, nil, "", fmt.Errorf("Vaults draw requires embedded scene and profile assets")
	}
	camera, exists := doc.Cameras[view]
	if !exists {
		return set.Set{}, nil, "", fmt.Errorf("Vaults draw has no view %q", view)
	}
	var scene set.Set
	var data []byte
	var err error
	if camera.Scene == "" {
		scene, data, err = readInline(doc)
	} else {
		scene, data, err = readInlineScene(doc, camera.Scene, true)
	}
	if err != nil {
		return set.Set{}, nil, "", err
	}
	if err := checkRenderSource(scene, camera.Name, camera.Scene != ""); err != nil {
		return set.Set{}, nil, "", err
	}
	return scene, data, camera.Name, nil
}

func readInline(doc authoring.Document) (set.Set, []byte, error) {
	return readInlineScene(doc, doc.Scene, false)
}

func readInlineScene(doc authoring.Document, source authoring.AssetPath, native bool) (set.Set, []byte, error) {
	read := func(path authoring.AssetPath) ([]byte, error) {
		file, err := doc.OpenAsset(path, nil)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return io.ReadAll(file)
	}
	data, err := read(source)
	if err != nil {
		return set.Set{}, nil, err
	}
	load := func(reference string) (string, []byte, error) {
		path, err := authoring.ResolveAsset(source, reference)
		if err != nil {
			return "", nil, err
		}
		content, err := read(path)
		return string(path), content, err
	}
	if !native {
		scene, err := set.ReadWithProfileAssets(string(source), data, load)
		return scene, data, err
	}
	scene, err := set.ReadWithBundleAssets(string(source), data, load)
	if err == nil {
		if _, grounded := scene.Ground(); grounded {
			_, pin, readErr := load("sources.yaml")
			if readErr != nil {
				return set.Set{}, nil, readErr
			}
			scene = scene.WithTerrainCatalogue(pin)
		}
	}
	return scene, data, err
}
