package workspace

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/janearc/slayer/oakland"
)

type importCopies struct {
	root    *os.Root
	created []importCopy
}

type importCopy struct {
	name string
	info fs.FileInfo
}

// rollback removes only import copies still owned by the failed save.
func (copies *importCopies) rollback() {
	for _, entry := range slices.Backward(copies.created) {
		info, err := copies.root.Lstat(entry.name)
		if err == nil && os.SameFile(info, entry.info) {
			_ = copies.root.Remove(entry.name)
		}
	}
}

// directory creates a destination directory and records it for rollback.
func (copies *importCopies) directory(name string) error {
	if name == "." {
		return nil
	}
	info, err := copies.root.Lstat(name)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("import folder %q is not a directory", name)
		}
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := copies.directory(filepath.Dir(name)); err != nil {
		return err
	}
	if err := copies.root.Mkdir(name, 0700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return copies.directory(name)
		}
		return err
	}
	info, err = copies.root.Lstat(name)
	if err != nil {
		return err
	}
	copies.created = append(copies.created, importCopy{name, info})
	return nil
}

// install copies a checked import resource into the destination root.
func (copies *importCopies) install(source *os.Root, name string, checked oakland.Source) error {
	return copies.installChecked(name, checked.Size(), checked.SHA256(), func(output io.Writer) error {
		return readCheckedCopy(source, name, checked.Size(), checked.SHA256(), output)
	})
}

// installBytes gives saved metadata the same rollback and collision rules as assets.
func (copies *importCopies) installBytes(name string, raw []byte) error {
	return copies.installChecked(name, int64(len(raw)), sha256.Sum256(raw), func(output io.Writer) error {
		_, err := output.Write(raw)
		return err
	})
}

// installChecked publishes a checked file without replacing an existing one.
func (copies *importCopies) installChecked(name string, size int64, digest [32]byte, write func(io.Writer) error) error {
	if err := copies.directory(filepath.Dir(name)); err != nil {
		return err
	}
	if _, err := copies.root.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
		if err != nil {
			return err
		}
		return readCheckedCopy(copies.root, name, size, digest, io.Discard)
	}
	temporary := ".ferruccio-import-" + rand.Text()
	info, err := copies.writeTemporary(temporary, write)
	if err != nil {
		return err
	}
	defer copies.root.Remove(temporary)

	if err := copies.root.Link(temporary, name); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return readCheckedCopy(copies.root, name, size, digest, io.Discard)
		}
		return err
	}
	copies.created = append(copies.created, importCopy{name, info})
	return nil
}

// writeTemporary writes an unpublished resource file and returns its identity.
func (copies *importCopies) writeTemporary(temporary string, write func(io.Writer) error) (fs.FileInfo, error) {
	file, err := copies.root.OpenFile(temporary, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	writeErr := write(file)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	info, statErr := file.Stat()
	if err := errors.Join(writeErr, statErr, file.Close()); err != nil {
		_ = copies.root.Remove(temporary)
		return nil, err
	}
	return info, nil
}

// readCheckedCopy streams a resource and verifies its expected size and digest.
func readCheckedCopy(root *os.Root, name string, size int64, expected [32]byte, output io.Writer) error {
	info, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != size {
		return fmt.Errorf("the resource differs from the source file")
	}
	file, err := root.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()
	digest := sha256.New()
	count, err := io.Copy(io.MultiWriter(output, digest), io.LimitReader(file, size+1))
	if err != nil {
		return err
	}
	if count != size || !bytes.Equal(digest.Sum(nil), expected[:]) {
		return fmt.Errorf("the resource differs from the source file")
	}
	return nil
}
