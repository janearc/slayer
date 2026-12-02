package authoring

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	MaxInlineAssetBytes = 2 << 20
	MaxInlineTotalBytes = 4 << 20
	maxVirtualPathBytes = 4096
)

// InlineAsset contains the exact UTF-8 contents of an asset and its SHA-256
// digest encoded as lowercase hexadecimal.
type InlineAsset struct {
	SHA256 string `yaml:"sha256"`
	Text   string `yaml:"text,omitempty"`
	Base64 string `yaml:"base64,omitempty"`
}

// NewInlineAsset builds an asset record with its content digest.
func NewInlineAsset(text string) InlineAsset {
	sum := sha256.Sum256([]byte(text))
	return InlineAsset{SHA256: hex.EncodeToString(sum[:]), Text: text}
}

func (asset InlineAsset) decoded() ([]byte, error) {
	data := []byte(asset.Text)
	if asset.Base64 != "" {
		if asset.Text != "" || len(asset.Base64) > base64.StdEncoding.EncodedLen(MaxInlineAssetBytes) {
			return nil, fmt.Errorf("inline binary asset needs one bounded encoding")
		}
		var err error
		data, err = base64.StdEncoding.Strict().DecodeString(asset.Base64)
		if err != nil {
			return nil, fmt.Errorf("inline asset base64: %w", err)
		}
	} else if !utf8.ValidString(asset.Text) {
		return nil, fmt.Errorf("inline text asset must be UTF-8")
	}
	if len(data) > MaxInlineAssetBytes {
		return nil, fmt.Errorf("inline asset exceeds %d bytes", MaxInlineAssetBytes)
	}
	sum := sha256.Sum256(data)
	if asset.SHA256 != hex.EncodeToString(sum[:]) {
		return nil, fmt.Errorf("inline asset SHA-256 mismatch")
	}
	return data, nil
}

// ResolveAsset resolves a nested file reference from the directory of base.
// Dot and parent components are permitted within the virtual root.
func ResolveAsset(base AssetPath, reference string) (AssetPath, error) {
	if len(base) > maxVirtualPathBytes || len(reference) > maxVirtualPathBytes {
		return "", fmt.Errorf("virtual asset path exceeds %d bytes", maxVirtualPathBytes)
	}
	if err := base.validate(); err != nil {
		return "", err
	}
	for _, part := range strings.Split(reference, "/") {
		if part == "." || part == ".." {
			continue
		}
		if err := AssetPath(part).validate(); err != nil {
			return "", fmt.Errorf("asset %q reference %q: %w", base, reference, err)
		}
	}
	resolved := AssetPath(path.Join(path.Dir(string(base)), reference))
	if len(resolved) > maxVirtualPathBytes {
		return "", fmt.Errorf("virtual asset path exceeds %d bytes", maxVirtualPathBytes)
	}
	if err := resolved.validate(); err != nil {
		return "", fmt.Errorf("asset %q reference %q: %w", base, reference, err)
	}
	return resolved, nil
}

// OpenAsset opens a clean path from the inline tree or from externalRoot.
// A document with inline assets never falls back to the filesystem.
func (d Document) OpenAsset(path AssetPath, externalRoot *os.Root) (io.ReadCloser, error) {
	if d.Assets == nil {
		return path.Open(externalRoot)
	}
	if err := path.validate(); err != nil {
		return nil, err
	}
	asset, ok := d.Assets[path]
	if !ok {
		return nil, fmt.Errorf("inline asset %q: %w", path, os.ErrNotExist)
	}
	data, err := asset.decoded()
	if err != nil {
		return nil, fmt.Errorf("inline asset %q: %w", path, err)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (d Document) validateInlineAssets() error {
	if d.Assets == nil {
		return nil
	}
	if len(d.Assets) == 0 {
		return fmt.Errorf("inline assets must contain at least one asset")
	}
	if len(d.Assets) > maxRecords {
		return fmt.Errorf("inline assets exceed %d entries", maxRecords)
	}
	total := 0
	for _, key := range slices.Sorted(maps.Keys(d.Assets)) {
		if len(key) > maxVirtualPathBytes {
			return fmt.Errorf("virtual asset path exceeds %d bytes", maxVirtualPathBytes)
		}
		if err := key.validate(); err != nil {
			return err
		}
		for dir := path.Dir(string(key)); dir != "."; dir = path.Dir(dir) {
			if _, exists := d.Assets[AssetPath(dir)]; exists {
				return fmt.Errorf("inline path %q uses asset %q as a directory", key, dir)
			}
		}
		asset := d.Assets[key]
		data, err := asset.decoded()
		if err != nil {
			return fmt.Errorf("inline asset %q: %w", key, err)
		}
		total += len(data)
		if total > MaxInlineTotalBytes {
			return fmt.Errorf("inline assets exceed %d bytes total", MaxInlineTotalBytes)
		}
	}
	return nil
}

func (d Document) validateAssetReference(asset AssetPath) error {
	if err := asset.validate(); err != nil {
		return err
	}
	if d.Assets != nil {
		if _, ok := d.Assets[asset]; !ok {
			return fmt.Errorf("missing inline asset %q", asset)
		}
	}
	return nil
}
