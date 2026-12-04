package diskcache

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestBuildDigestReportsExecutableLookupFailure checks the error chain
// before a build without executable provenance can contribute a key.
func TestBuildDigestReportsExecutableLookupFailure(t *testing.T) {
	want := errors.New("executable path unavailable")
	digest, err := digestExecutable(func() (string, error) { return "", want })
	if digest != "" || !errors.Is(err, want) ||
		!strings.Contains(err.Error(), "nothing it computes can be keyed") {
		t.Fatalf("executable lookup failure gave digest %q, error %v", digest, err)
	}
}

// TestRemoveReportsBlockedEntry puts a nonempty directory where a cache
// file belongs. Removing that path must report the failure and leave it alone.
func TestRemoveReportsBlockedEntry(t *testing.T) {
	store, _ := testStore(t, "remove-blocked")
	key := NewKey(store.kind)
	path := store.path(key)
	if err := os.MkdirAll(path, folderMode); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(path, "keep")
	if err := os.WriteFile(child, []byte("keep"), fileMode); err != nil {
		t.Fatal(err)
	}

	var pathErr *fs.PathError
	err := store.Remove(key)
	if !errors.As(err, &pathErr) || pathErr.Path != path ||
		!strings.Contains(err.Error(), store.kind.name) {
		t.Fatalf("removing %s gave %v", path, err)
	}
	if got, err := os.ReadFile(child); err != nil || string(got) != "keep" {
		t.Fatalf("retained file %q, error %v", got, err)
	}
}

// unreadableEntry keeps a real directory entry's name and type and
// supplies the error from a failed stat.
type unreadableEntry struct {
	fs.DirEntry
	err error
}

// Info replaces the directory entry's stat result with its recorded error.
func (entry unreadableEntry) Info() (fs.FileInfo, error) { return nil, entry.err }

// TestListedDistinguishesMissingAndUnreadableFanEntries checks that
// disappeared paths are harmless and permission errors reach the caller.
func TestListedDistinguishesMissingAndUnreadableFanEntries(t *testing.T) {
	store, _ := testStore(t, "listed-fan-errors")
	key := NewKey(store.kind)
	if err := store.Put(key, nil); err != nil {
		t.Fatal(err)
	}
	fan := filepath.Dir(store.path(key))
	files, err := os.ReadDir(fan)
	if err != nil || len(files) != 1 {
		t.Fatalf("expected one cache entry, have %v, error %v", files, err)
	}

	for _, test := range []struct {
		name        string
		failOpening bool
		cause       error
		want        error
	}{
		{"missing-fan", true, fs.ErrNotExist, nil},
		{"unreadable-fan", true, fs.ErrPermission, fs.ErrPermission},
		{"missing-entry", false, fs.ErrNotExist, nil},
		{"unreadable-entry", false, fs.ErrPermission, fs.ErrPermission},
	} {
		t.Run(test.name, func(t *testing.T) {
			entries, parts, err := listed(store.folder, func(path string) ([]fs.DirEntry, error) {
				if path != fan {
					return os.ReadDir(path)
				}
				if test.failOpening {
					return nil, test.cause
				}
				return []fs.DirEntry{unreadableEntry{DirEntry: files[0], err: test.cause}}, nil
			})
			if len(entries) != 0 || len(parts) != 0 || !errors.Is(err, test.want) {
				t.Fatalf("listed %v and %v, error %v, want error %v", entries, parts, err, test.want)
			}
		})
	}
}

// lockFolders makes every folder under the store's folder read-only and
// restores them when the test ends, so removing an entry fails.
func lockFolders(t *testing.T, store *Store) {
	t.Helper()
	var folders []string
	err := filepath.WalkDir(store.folder, func(path string, each fs.DirEntry, err error) error {
		if err == nil && each.IsDir() {
			folders = append(folders, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range folders {
		if err := os.Chmod(folder, 0o500); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, folder := range folders {
			_ = os.Chmod(folder, 0o700)
		}
	})
}

// TestWrittenSaysWhenThePartCannotBeCreated checks that a write into a folder
// that is not there is an error and leaves no file.
func TestWrittenSaysWhenThePartCannotBeCreated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing", "entry")
	if err := written(path, payload(10)); err == nil {
		t.Fatal("wrote into a folder that is not there")
	}
	left, err := os.ReadDir(dir)
	if err != nil || len(left) != 0 {
		t.Errorf("left behind %v, %v", left, err)
	}
	good := filepath.Join(dir, "entry")
	if err := written(good, payload(10)); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(good); err != nil || len(got) != 10 || got[9] != 9 {
		t.Errorf("read back %v, %v", got, err)
	}
}

// TestTrimmedSaysWhenTheFolderCannotBeRead checks that a folder that cannot
// be listed is an error from trimming, not a silent success.
func TestTrimmedSaysWhenTheFolderCannotBeRead(t *testing.T) {
	store, _ := testStore(t, "trim-unreadable")
	store.folder = store.folder + "/not-there/" + string([]byte{0})
	if err := store.trimmed(); err == nil {
		t.Fatal("trimming a folder that cannot be read said nothing")
	}
}

// TestTrimmedSaysWhenAnEntryCannotBeRemoved checks that an entry that must go
// but cannot is an error, and that it is still there.
func TestTrimmedSaysWhenAnEntryCannotBeRemoved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permissions do not bind the superuser")
	}
	store, ticking, keys := filled(t, "trim-locked", 6)
	ticking.at = ticking.at.Add(48 * time.Hour)
	lockFolders(t, store)
	if err := store.trimmed(); err == nil {
		t.Fatal("an entry that could not be removed was not reported")
	}
	if !there(store, keys[0]) {
		t.Error("the entry went despite the error")
	}
}

// TestClearSaysWhenAnEntryCannotBeRemoved checks that Clear stops at an entry
// it cannot remove, and says how many it had removed.
func TestClearSaysWhenAnEntryCannotBeRemoved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permissions do not bind the superuser")
	}
	store, _, keys := filled(t, "clear-locked", 3)
	lockFolders(t, store)
	removed, err := store.Clear()
	if err == nil || removed != 0 {
		t.Fatalf("removed %d, %v", removed, err)
	}
	if !there(store, keys[0]) {
		t.Error("the entry went despite the error")
	}
}
