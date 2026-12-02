package manufacture

import (
	"os"
	"path/filepath"
	"testing"
)

// movedSet names a file of the slayer-sets repository, read through the
// SLAYER_SETS setting, and skips the test when that setting is not given.
func movedSet(t *testing.T, relative string) string {
	t.Helper()
	root := os.Getenv("SLAYER_SETS")
	if root == "" {
		t.Skip("SLAYER_SETS is not set; " + relative + " is in the slayer-sets repository")
	}
	return filepath.Join(root, relative)
}
