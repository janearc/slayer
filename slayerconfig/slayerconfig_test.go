package slayerconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// settingsFile points SLAYER_CONFIG at a file holding text, and gives its
// path.
func settingsFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", path)
	return path
}

// TestIncomingDaysFromTheFile: the file's value is read, and a file that
// does not name the key leaves the default.
func TestIncomingDaysFromTheFile(t *testing.T) {
	settingsFile(t, "incoming-days 3\n")
	if got, _, err := Read(); err != nil || got.IncomingDays != 3 {
		t.Errorf("incoming-days is %d, %v; want 3", got.IncomingDays, err)
	}
	settingsFile(t, "shelf /somewhere\n")
	if got, _, err := Read(); err != nil ||
		got.IncomingDays != DefaultIncomingDays {
		t.Errorf("incoming-days is %d, %v; want the default",
			got.IncomingDays, err)
	}
}

// TestNoFileIsTheDefault is the anti-test: no file at all is not an error.
func TestNoFileIsTheDefault(t *testing.T) {
	t.Setenv("SLAYER_CONFIG", filepath.Join(t.TempDir(), "absent"))
	got, found, err := Read()
	if err != nil || found || got.IncomingDays != DefaultIncomingDays {
		t.Errorf("got %d, %v, %v", got.IncomingDays, found, err)
	}
}

// TestBadIncomingDaysRefused: zero, a negative number, a word and a key
// the file may not have are each refused, naming the file.
func TestBadIncomingDaysRefused(t *testing.T) {
	for _, text := range []string{"incoming-days 0\n", "incoming-days -2\n",
		"incoming-days soon\n", "incoming-days 7.5\n", "incoming_dayz 7\n"} {
		path := settingsFile(t, text)
		if _, _, err := Read(); err == nil ||
			!strings.Contains(err.Error(), path) {
			t.Errorf("%q: error is %v; want one naming %s", text, err, path)
		}
	}
}

func TestRashCrushConfigIsReadFromTheFile(t *testing.T) {
	settingsFile(t, "rash-crush-config /somewhere/crush.json\n")
	got, found, err := Read()
	if err != nil || !found || got.RashCrushConfig != "/somewhere/crush.json" {
		t.Errorf("got %+v, %v, %v", got, found, err)
	}
}

func TestRashCheckpointsAreReadInTheOrderTheyAreWritten(t *testing.T) {
	settingsFile(t, "rash-checkpoint /models/b.yaml\n"+
		"rash-checkpoint /models/a.yaml\n")
	got, _, err := Read()
	if err != nil || len(got.RashCheckpoints) != 2 ||
		got.RashCheckpoints[0].Path != "/models/b.yaml" ||
		got.RashCheckpoints[1].Path != "/models/a.yaml" {
		t.Errorf("got %+v, %v", got.RashCheckpoints, err)
	}
}

// anti-test of TestRashCheckpointsAreReadInTheOrderTheyAreWritten
func TestNoRashCheckpointLineLeavesNoCheckpoints(t *testing.T) {
	settingsFile(t, "rash-crush-config /somewhere/crush.json\n")
	got, _, err := Read()
	if err != nil || len(got.RashCheckpoints) != 0 {
		t.Errorf("got %+v, %v", got.RashCheckpoints, err)
	}
}

// anti-test of TestRashCheckpointsAreReadInTheOrderTheyAreWritten: the
// same lines, with the second one relative.
func TestARelativeCheckpointPathIsRefusedWithTheFileAndLine(t *testing.T) {
	path := settingsFile(t, "rash-checkpoint /models/a.yaml\n"+
		"rash-checkpoint models/b.yaml\n")
	_, _, err := Read()
	if err == nil || !strings.Contains(err.Error(), path+":2:") ||
		!strings.Contains(err.Error(), "rash-checkpoint") ||
		!strings.Contains(err.Error(), "models/b.yaml") {
		t.Errorf("got %v, want a refusal naming %s line 2", err, path)
	}
}

func TestACheckpointLineOfTheWrongShapeIsRefused(t *testing.T) {
	for _, text := range []string{"rash-checkpoint\n",
		"rash-checkpoint /models/a.yaml /models/b.yaml\n"} {
		settingsFile(t, text)
		if _, _, err := Read(); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestDispatchTiersAndLogAreReadFromTheFile(t *testing.T) {
	settingsFile(t, "dispatch-log /somewhere/decisions.jsonl\n"+
		"dispatch-tier low\n  model ollama small-model\n  from 0\n"+
		"  kinds film camera\n")
	got, _, err := Read()
	if err != nil || got.DispatchLog != "/somewhere/decisions.jsonl" ||
		len(got.DispatchTiers) != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
	tier := got.DispatchTiers[0]
	if tier.Name != "low" || len(tier.Model) != 2 ||
		tier.Model[1] != "small-model" || len(tier.Kinds) != 2 {
		t.Errorf("the tier read is %+v", tier)
	}
}

// anti-test of TestDispatchTiersAndLogAreReadFromTheFile
func TestADispatchTierWithAWrongLineRefusesTheFile(t *testing.T) {
	for _, text := range []string{
		"dispatch-tier low\n  model ollama\n",
		"dispatch-tier low\n  from many\n",
		"dispatch-tier low\n  colour red\n",
		"dispatch-tier\n  from 0\n",
	} {
		settingsFile(t, text)
		if _, _, err := Read(); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestAKeyNobodyKnowsRefusesTheFile(t *testing.T) {
	settingsFile(t, "no-such-key 1\n")
	if _, _, err := Read(); err == nil {
		t.Error("an unknown key was accepted")
	}
}

func TestNoFileLeavesTheSettingsEmpty(t *testing.T) {
	t.Setenv("SLAYER_CONFIG", filepath.Join(t.TempDir(), "none"))
	got, found, err := Read()
	if err != nil || found || got.RashCrushConfig != "" {
		t.Errorf("got %+v, %v, %v", got, found, err)
	}
}

func TestARelativeConfigPathIsRefused(t *testing.T) {
	t.Setenv("SLAYER_CONFIG", "relative/config")
	if _, err := Path(); err == nil {
		t.Error("a relative SLAYER_CONFIG was accepted")
	}
}
