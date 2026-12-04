package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/janearc/slayer/internal/commandtest"
)

// the commands the tests run, built once: azazel as it is tested, and
// slayer, whose render azazel's must draw as.
var azazel, slayer string

// root is the module's root, where slayer's command is built from, and
// widow the set file the pictures are drawn from.
const (
	root  = "../../.."
	widow = "testdata/widow.yaml"
)

// the numbers the commands exit with, and a count of none.
const (
	nothing    = 0 // defined: no amount at all, and a picture written
	exitFailed = 1 // defined: a set that could not be staged or drawn
)

// TestMain builds azazel's command, and slayer's, once.
func TestMain(suite *testing.M) {
	directory, err := os.MkdirTemp("", "azazel-command-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitFailed)
	}
	// the cache home both commands keep what they work out in, removed
	// with the rest, so nothing is kept in a real cache.
	os.Setenv("SLAYER_CACHE", filepath.Join(directory, "cache"))
	// no personal settings: slayer's config is a file that is not there,
	// and no queue comes from the environment.
	os.Setenv("SLAYER_CONFIG", filepath.Join(directory, "no-config"))
	os.Unsetenv("SLAYER_QUEUE")
	// no test starts a worker: a test that submits gives its own mock,
	// and one that forgets fails on the missing starter.
	wake = waker{notices: io.Discard}
	azazel = filepath.Join(directory, "azazel")
	slayer = filepath.Join(directory, "slayer")
	err = commandtest.Build(".", ".", azazel, testing.CoverMode())
	if err == nil {
		err = commandtest.Build(root, "./cmd/slayer", slayer, "")
	}
	if err != nil {
		os.RemoveAll(directory)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitFailed)
	}
	code := suite.Run()
	os.RemoveAll(directory)
	os.Exit(code)
}

// run is a command run for a minute at most, with what it said and the
// number it exited with.
func run(t *testing.T, command string, args ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	told, err := exec.CommandContext(ctx, command, args...).CombinedOutput()
	var stopped *exec.ExitError
	if err != nil && !errors.As(err, &stopped) {
		t.Fatalf("%s did not run: %v", command, err)
	}
	if stopped != nil {
		return string(told), stopped.ExitCode()
	}
	return string(told), nothing
}

// The render verb refuses bad usage and reports a scene that fails to run.
func TestAzazelRefusesBadRenderUsage(t *testing.T) {
	for _, x := range []struct {
		args []string
		code int
	}{
		{nil, exitUsage}, {[]string{"queue"}, exitUsage},
		{[]string{"queue", widow}, exitUsage}, {[]string{"render"}, exitUsage},
		{[]string{"render", filepath.Join(t.TempDir(), "nowhere.yaml")},
			exitFailed},
	} {
		told, code := run(t, azazel, x.args...)
		if code != x.code {
			t.Errorf("%v: exit %d and %q, not %d", x.args, code, told, x.code)
		}
		if x.code == exitUsage && !strings.Contains(told, "usage: azazel render FILE") {
			t.Errorf("%v: said %q", x.args, told)
		}
	}
}

// the command says which build it is.
func TestAzazelSaysWhichBuildItIs(t *testing.T) {
	told, code := run(t, azazel, "--age")
	if code != nothing || !strings.HasPrefix(told, "azazel") {
		t.Errorf("--age said %q, exit %d", told, code)
	}
}
