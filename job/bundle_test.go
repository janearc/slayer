package job

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/janearc/slayer/vaults/authoring"
)

// bundleJob is the least job of a view of the bundle scene.yaz.
const bundleJob = heading + "scene: {bundle: scene.yaz, view: view}\n"

// bundledSpace is the buffered set as a bundle can draw it: a world in
// space, lit by nothing but itself.
var bundledSpace = strings.Replace(bufferedSet, "scene:\n",
	"$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json\n"+
		"scene:\n  name: bundled\n  setting: space\n  light: none\n", one)

// spaceBundle packs bundledSpace with one view, under a library label.
func spaceBundle(t *testing.T, label string) []byte {
	t.Helper()
	files := fstest.MapFS{
		authoring.DocumentName: {Data: []byte("version: 1\nworld: " + label +
			"\nscene: set.yaml\ncameras:\n  view: {name: view}\n")},
		"set.yaml": {Data: []byte(bundledSpace)},
	}
	doc, _, err := authoring.Gather(files)
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	if err := authoring.EncodeYAZ(&archive, doc, files); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

// bundleBeside writes the test bundle in a folder of its own, and is the
// path of a job file beside it and the bundle's bytes.
func bundleBeside(t *testing.T, label string) (string, []byte) {
	t.Helper()
	directory := t.TempDir()
	archive := spaceBundle(t, label)
	if err := os.WriteFile(filepath.Join(directory, "scene.yaz"), archive,
		private); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(directory, "job.yaml"), archive
}

// inputsOf is the digests the job's canonical form records.
func inputsOf(t *testing.T, made Job) map[string]string {
	t.Helper()
	var form struct {
		Inputs map[string]string `json:"inputs"`
	}
	if err := json.Unmarshal(made.Canonical(), &form); err != nil {
		t.Fatal(err)
	}
	return form.Inputs
}

// a bundle job freezes its archive and its view's set, takes the view's
// camera, and keeps its own film and print, across an override too.
func TestBundleJobReadsItsView(t *testing.T) {
	path, archive := bundleBeside(t, "first")
	read, err := ReadSource(path, []byte(bundleJob+
		"film: {width: 64, height: 48}\nprint: {knee: 0.5, top: 2}\n"))
	if err != nil {
		t.Fatal(err)
	}
	wide, err := read.With(Width(80))
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(path), "scene.yaz")
	archiveSum := sha256.Sum256(archive)
	setSum := sha256.Sum256([]byte(bundledSpace))
	for _, made := range []Job{read, wide} {
		bundle, view, ok := made.Scene().Bundle()
		if !ok || bundle != want || view != "view" ||
			made.Scene().Form() != formBundle {
			t.Errorf("the scene is %q view %q, %v", bundle, view, ok)
		}
		if set, isSet := made.Scene().Set(); isSet {
			t.Errorf("a bundle job says the set file %q", set)
		}
		lens, _ := made.Camera()
		if name, _ := lens.Name(); name != "view" {
			t.Errorf("the camera is %q, not the view's", name)
		}
		if _, has := made.ImportedSet(); !has || !made.BundledSet() {
			t.Error("the bundled set was not retained")
		}
		if _, said := made.Print(); !said {
			t.Error("the job's print was lost")
		}
		sums := inputsOf(t, made)
		if sums[inputBundle] != hex.EncodeToString(archiveSum[:]) ||
			sums[inputSet] != hex.EncodeToString(setSum[:]) {
			t.Errorf("the canonical inputs are %v", sums)
		}
		if paths := made.Inputs(); len(paths) != one ||
			paths[inputBundle] != want {
			t.Errorf("the input files are %v, not the bundle", paths)
		}
	}
	if width, _ := wide.Film().Width(); width != 80 {
		t.Errorf("the override's width is %d", width)
	}
}

// a camera the job says stands over the view's, and another archive is
// another picture.
// anti-test of TestBundleJobReadsItsView
func TestBundleJobTellsCamerasAndArchivesApart(t *testing.T) {
	path, _ := bundleBeside(t, "first")
	read, err := ReadSource(path, []byte(bundleJob))
	if err != nil {
		t.Fatal(err)
	}
	named, err := ReadSource(path, []byte(bundleJob+"camera: {name: other}\n"))
	if err != nil {
		t.Fatal(err)
	}
	lens, _ := named.Camera()
	if name, _ := lens.Name(); name != "other" {
		t.Errorf("the job's camera became %q", name)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "scene.yaz"),
		spaceBundle(t, "second"), private); err != nil {
		t.Fatal(err)
	}
	changed, err := ReadSource(path, []byte(bundleJob))
	if err != nil {
		t.Fatal(err)
	}
	if read.PictureKey() == named.PictureKey() ||
		read.PictureKey() == changed.PictureKey() {
		t.Error("another camera or archive shares the picture's key")
	}
}

// a bundle said wrongly is refused at its key, in words that say how to
// say it, and never read as a set file.
// anti-test of TestBundleJobReadsItsView
func TestBundleJobRefusals(t *testing.T) {
	path, _ := bundleBeside(t, "first")
	for _, each := range []struct {
		scene string
		want  []string
	}{
		{"{set: scene.yaz}", []string{":2:9:", "bundle", "view"}},
		{"{set: absent.YAZ}", []string{":2:9:", "bundle", "view"}},
		{"{bundle: scene.yaz}", []string{":2:9:", "needs the view"}},
		{"{view: view}", []string{":2:9:", "says no bundle"}},
		{"{set: a.yaml, view: view}", []string{":2:22:", "says no bundle"}},
		{"{bundle: scene.yaz, view: view, set: a.yaml}",
			[]string{"both bundle and set"}},
		{"{bundle: scene.yaz, view: nowhere}",
			[]string{":2:28:", `no view "nowhere"`}},
		{"{bundle: '', view: view}", []string{"/scene/bundle"}},
		{"{bundle: scene.yaz, view: ''}", []string{"/scene/view"}},
	} {
		_, err := ReadSource(path, []byte(heading+"scene: "+each.scene+"\n"))
		if !errors.Is(err, ErrRefused) {
			t.Errorf("%s gave %v, not a refusal", each.scene, err)
			continue
		}
		for _, words := range each.want {
			if !strings.Contains(err.Error(), words) {
				t.Errorf("%s: %q does not say %q", each.scene, err, words)
			}
		}
	}
	_, err := ReadSource(path, []byte(heading+
		"scene: {bundle: absent.yaz, view: view}\n"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an absent bundle gave %v", err)
	}
}
