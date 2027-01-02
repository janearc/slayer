package door

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/janearc/slayer/vaults/authoring"
)

// vaultJobScene is an embedded set of one glowing box, off the middle so
// that its two cameras see different pictures.
const vaultJobScene = `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Vault job scene
  setting: space
  light: none
  film: {width: 8, height: 6, rays: 1, wide: 35, exposure: 1}
  cameras:
    native-eye:
      location: {at: [0, -5, 0]}
      orientation: {look_at: [0, 0, 0]}
    far-eye:
      location: {at: [0, -12, 0]}
      orientation: {look_at: [0, 0, 0]}
  world:
    materials:
      warm: {glow: {srgb_linear: [0.6, 0.25, 0.1]}, source: eye}
    boxes:
      visible: {middle: [0.4, 0, 0], size: [2, 1, 2], material: warm, source: eye}
`

// vaultJobFilm is the film both ways of drawing the bundle are held to.
const vaultJobFilm = "film: {width: 16, height: 12, rays: 1}\nrenderer: cpu\n"

// vaultJobBundle writes scene.yaz in directory, with the views near and
// far, and is its path and bytes.
func vaultJobBundle(t *testing.T, directory string) (string, []byte) {
	t.Helper()
	listed := fstest.MapFS{
		authoring.DocumentName: {Data: []byte("version: 1\nworld: test\n" +
			"scene: set.yaml\ncameras:\n  near: {name: native-eye}\n" +
			"  far: {name: far-eye}\n")},
		"set.yaml": {Data: []byte(vaultJobScene)},
	}
	doc, _, err := authoring.Gather(listed)
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	if err := authoring.EncodeYAZ(&archive, doc, listed); err != nil {
		t.Fatal(err)
	}
	return written(t, directory, "scene.yaz", archive.String()),
		archive.Bytes()
}

// vaultJob writes a job of a view of scene.yaz, with more lines after
// it, in directory, and is its path.
func vaultJob(t *testing.T, directory, name, view, after string) string {
	t.Helper()
	return written(t, directory, name, jobLine+
		"scene: {bundle: scene.yaz, view: "+view+"}\n"+after)
}

// a job of a bundle's view draws the very picture the bundle given
// itself draws of that view, and its canonical form holds the bundle's
// digest.
func TestVaultJobDrawsTheBundlesPicture(t *testing.T) {
	directory := t.TempDir()
	bundle, archive := vaultJobBundle(t, directory)
	env := envIn(t, context.Background(), directory)
	given := vaultJob(t, directory, "near.yaml", "near", vaultJobFilm)
	direct := filepath.Join(directory, "direct.png")
	byJob := filepath.Join(directory, "job.png")
	drew(t, env, bundle, "--camera", "near", "--width", "16", "--height",
		"12", "--rays", "1", "--renderer", "cpu", "--out", direct)
	said := drew(t, env, given, "--out", byJob)
	if !strings.Contains(said,
		`Vaults view "near" uses set camera "native-eye"`) {
		t.Errorf("the draw does not name its view: %s", said)
	}
	if !bytes.Equal(fileBytes(t, direct), fileBytes(t, byJob)) {
		t.Error("the job's picture is not the bundle's own")
	}
	if picture := pictureOf(t, byJob); picture.Bounds().Dx() != 16 ||
		picture.RGBAAt(8, 6).R == 0 {
		t.Error("the picture does not show the lit box at the job's size")
	}
	sum := sha256.Sum256(archive)
	if said := drew(t, env, given, "--dry-run"); !strings.Contains(said,
		"bundle: "+hex.EncodeToString(sum[:])) {
		t.Errorf("the canonical inputs lack the bundle's digest: %s", said)
	}
}

// another view, and another print or film of the same view, are other
// pictures, so the equality is not of blank frames and the job's own
// development is used.
// anti-test of TestVaultJobDrawsTheBundlesPicture
func TestVaultJobViewAndOverridesChangeThePicture(t *testing.T) {
	directory := t.TempDir()
	vaultJobBundle(t, directory)
	env := envIn(t, context.Background(), directory)
	drawn := func(name, view, after string) []byte {
		out := filepath.Join(directory, name+".png")
		drew(t, env, vaultJob(t, directory, name+".yaml", view, after),
			"--out", out)
		return fileBytes(t, out)
	}
	plain := drawn("plain", "near", vaultJobFilm)
	if bytes.Equal(plain, drawn("far", "far", vaultJobFilm)) {
		t.Error("two views drew one picture")
	}
	if bytes.Equal(plain, drawn("printed", "near", vaultJobFilm+
		"print: {knee: 0.1, top: 8, stops: -2}\n")) {
		t.Error("the job's print changed nothing")
	}
	drawn("wide", "near", "film: {width: 20, height: 10, rays: 1}\n"+
		"renderer: cpu\n")
	size := pictureOf(t, filepath.Join(directory, "wide.png")).Bounds()
	if size.Dx() != 20 || size.Dy() != 10 {
		t.Errorf("the job's film drew %v", size)
	}
}

// under the renders home a bundle job is copied as the YAML it is, and
// draws again over its own picture; another job of its name does not.
func TestVaultJobIsCopiedAsItsYAML(t *testing.T) {
	directory, home := t.TempDir(), t.TempDir()
	_, archive := vaultJobBundle(t, directory)
	env := envIn(t, context.Background(), directory, rendersVariable, home)
	given := vaultJob(t, directory, "near.yaml", "near", vaultJobFilm)
	drew(t, env, given)
	folder := filepath.Join(home, stillsFolder, today+"-near")
	copied := fileBytes(t, filepath.Join(folder, "near.yaml"))
	if !bytes.Equal(copied, fileBytes(t, given)) ||
		bytes.Equal(copied, archive) {
		t.Error("the copy beside the picture is not the job's YAML")
	}
	if _, err := os.Stat(filepath.Join(folder, "near.yaz")); err == nil {
		t.Error("a bundle job was copied as an archive")
	}
	drew(t, env, given)
	vaultJob(t, directory, "near.yaml", "far", vaultJobFilm)
	if got := running(Tool(env), "draw", given); got.code == nothing ||
		!strings.Contains(got.wrongSaid, "another job of the same name") {
		t.Errorf("a changed job drew over the picture: %+v", got)
	}
}

// a bundle given itself is still copied as the archive it is.
// anti-test of TestVaultJobIsCopiedAsItsYAML
func TestVaultBundleIsCopiedAsItsArchive(t *testing.T) {
	directory, home := t.TempDir(), t.TempDir()
	bundle, archive := vaultJobBundle(t, directory)
	env := envIn(t, context.Background(), directory, rendersVariable, home)
	for range pair {
		drew(t, env, bundle, "--camera", "near", "--renderer", "cpu")
	}
	copied := fileBytes(t, filepath.Join(home, stillsFolder,
		today+"-scene", "scene.yaz"))
	if !bytes.Equal(copied, archive) {
		t.Error("the copy beside the picture is not the archive")
	}
}

// a bundle under scene.set is refused by name, and a job's output never
// replaces the bundle it reads.
// anti-test of TestVaultJobDrawsTheBundlesPicture
func TestVaultJobRefusals(t *testing.T) {
	directory := t.TempDir()
	bundle, archive := vaultJobBundle(t, directory)
	env := envIn(t, context.Background(), directory)
	asSet := written(t, directory, "set.yaml", jobLine+
		"scene: {set: scene.yaz}\n")
	got := running(Tool(env), "draw", asSet)
	if got.code == nothing || !strings.Contains(got.wrongSaid,
		"scene: {bundle, view}") {
		t.Errorf("a bundle as a set gave %+v", got)
	}
	given := vaultJob(t, directory, "near.yaml", "near", vaultJobFilm)
	got = running(Tool(env), "draw", given, "--out", bundle)
	if got.code == nothing || !strings.Contains(got.wrongSaid,
		"would overwrite its input archive") ||
		!bytes.Equal(fileBytes(t, bundle), archive) {
		t.Errorf("drawing over the bundle gave %+v", got)
	}
}

// a region of a bundle job is that rectangle of its whole picture.
func TestVaultJobDrawsARegion(t *testing.T) {
	directory := t.TempDir()
	vaultJobBundle(t, directory)
	env := envIn(t, context.Background(), directory)
	given := vaultJob(t, directory, "near.yaml", "near", vaultJobFilm+
		"print: {knee: 0.8, top: 4}\n")
	whole := filepath.Join(directory, "whole.png")
	part := filepath.Join(directory, "part.png")
	drew(t, env, given, "--out", whole)
	drew(t, env, given, "--region", "4,3,8,6", "--out", part)
	full, cut := pictureOf(t, whole), pictureOf(t, part)
	if cut.Bounds().Dx() != 8 || cut.Bounds().Dy() != 6 {
		t.Fatalf("the region is %v", cut.Bounds())
	}
	for y := range 6 {
		for x := range 8 {
			if cut.RGBAAt(x, y) != full.RGBAAt(x+4, y+3) {
				t.Fatalf("the region differs at %d,%d", x, y)
			}
		}
	}
}

// a region outside the picture on a bundle job is refused.
// anti-test of TestVaultJobDrawsARegion
func TestVaultJobRegionOutsideBoundsIsRefused(t *testing.T) {
	directory := t.TempDir()
	vaultJobBundle(t, directory)
	env := envIn(t, context.Background(), directory)
	given := vaultJob(t, directory, "near.yaml", "near", vaultJobFilm)
	out := filepath.Join(directory, "oob.png")
	if got := running(Tool(env), "draw", given, "--region", "12,0,8,6",
		"--out", out); got.code == nothing ||
		!strings.Contains(got.wrongSaid, "region must fit within the picture") {
		t.Errorf("an out-of-bounds region gave %+v", got)
	}
}
