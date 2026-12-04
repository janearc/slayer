package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/janearc/slayer/azazel/internal/queue"
	"go.uber.org/mock/gomock"
)

// startedProcess is the process id the mocked starter gives.
const startedProcess = 4242

// mockStarter puts a generated starter in submit's waker for one test,
// and gives it with the buffer the waker speaks into.
func mockStarter(t *testing.T) (*MockWorkerStarter, *bytes.Buffer) {
	t.Helper()
	saved := wake
	t.Cleanup(func() { wake = saved })
	starter := NewMockWorkerStarter(gomock.NewController(t))
	var said bytes.Buffer
	wake = waker{start: starter, notices: &said}
	return starter, &said
}

// allowStarts lets a test that submits for its own reasons start any
// number of pretended workers.
func allowStarts(t *testing.T) {
	t.Helper()
	starter, _ := mockStarter(t)
	starter.EXPECT().Start(gomock.Any()).Return(startedProcess, nil).AnyTimes()
}

// wakeQueue is a new queue and a request file for it.
func wakeQueue(t *testing.T) (string, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "queue")
	if err := queue.At(root).Init(t.Context(), queue.Config{Game: "/usr/bin/true"}); err != nil {
		t.Fatal(err)
	}
	request := queue.Request{Agent: "studio", Key: "wake", Command: "/usr/bin/true",
		Args: []string{}, Directory: t.TempDir(), Lane: "render", TimeoutSeconds: 60}
	raw, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return root, file
}

// holdWorkerLock takes worker.lock as a serving worker would.
func holdWorkerLock(t *testing.T, root string) {
	t.Helper()
	lock, err := os.OpenFile(filepath.Join(root, "worker.lock"), os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lock.Close() })
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
}

// TestEnsureStartsAWorkerWhenNoneHolds: the lock is free, so one worker
// is started for the queue and its process is named.
func TestEnsureStartsAWorkerWhenNoneHolds(t *testing.T) {
	starter, said := mockStarter(t)
	lock := NewMockWorkerLock(gomock.NewController(t))
	lock.EXPECT().WorkerServing().Return(false, nil)
	starter.EXPECT().Start("/q").Return(startedProcess, nil)
	if err := wake.ensure(lock, "/q"); err != nil || !strings.Contains(said.String(), "pid 4242") {
		t.Fatal(err, said.String())
	}
}

// anti-test of TestEnsureStartsAWorkerWhenNoneHolds: a held lock, or a
// lock that cannot be read, starts nobody.
func TestEnsureStartsNobodyWhenHeldOrUnknown(t *testing.T) {
	broken := errors.New("unreadable lock")
	for _, held := range []struct {
		serving bool
		err     error
	}{{true, nil}, {false, broken}} {
		starter, said := mockStarter(t)
		starter.EXPECT().Start(gomock.Any()).Times(0)
		lock := NewMockWorkerLock(gomock.NewController(t))
		lock.EXPECT().WorkerServing().Return(held.serving, held.err)
		if err := wake.ensure(lock, "/q"); !errors.Is(err, held.err) || said.Len() != 0 {
			t.Fatal(held, err, said.String())
		}
	}
}

// TestSubmitStartsAWorkerWhenNoneHolds: with no worker, submit starts one
// for the queue and names it on stderr; stdout is the job alone.
func TestSubmitStartsAWorkerWhenNoneHolds(t *testing.T) {
	starter, said := mockStarter(t)
	root, file := wakeQueue(t)
	starter.EXPECT().Start(root).Return(startedProcess, nil).Times(1)
	var out, wrong bytes.Buffer
	if code := queueTool(t.Context()).Run([]string{"submit", "--queue", root, file}, &out, &wrong); code != 0 {
		t.Fatal(code, wrong.String())
	}
	var job queue.Job
	if err := json.Unmarshal(out.Bytes(), &job); err != nil || job.Sequence != 1 {
		t.Fatal(out.String(), err)
	}
	if !strings.Contains(said.String(), "pid 4242") {
		t.Fatalf("said %q", said.String())
	}
}

// anti-test of TestSubmitStartsAWorkerWhenNoneHolds: a held lock means a
// worker serves, so submit starts nobody and says nothing.
func TestSubmitStartsNoWorkerWhileOneHolds(t *testing.T) {
	starter, said := mockStarter(t)
	starter.EXPECT().Start(gomock.Any()).Times(0)
	root, file := wakeQueue(t)
	holdWorkerLock(t, root)
	var out, wrong bytes.Buffer
	if code := queueTool(t.Context()).Run([]string{"submit", "--queue", root, file}, &out, &wrong); code != 0 || said.Len() != 0 {
		t.Fatal(code, wrong.String(), said.String())
	}
}

// TestDryRunSubmitStartsNoWorker: a dry run submits nothing and wakes
// nobody.
func TestDryRunSubmitStartsNoWorker(t *testing.T) {
	starter, _ := mockStarter(t)
	starter.EXPECT().Start(gomock.Any()).Times(0)
	root, file := wakeQueue(t)
	var out, wrong bytes.Buffer
	if code := queueTool(t.Context()).Run([]string{"submit", "--queue", root, "--dry-run", file}, &out, &wrong); code != 0 {
		t.Fatal(code, wrong.String())
	}
}

// TestAWorkerThatCannotStartIsReported: the job stays submitted and
// acknowledged, and submit fails saying no worker could be started.
func TestAWorkerThatCannotStartIsReported(t *testing.T) {
	starter, _ := mockStarter(t)
	starter.EXPECT().Start(gomock.Any()).Return(0, errors.New("no processes left"))
	root, file := wakeQueue(t)
	var out, wrong bytes.Buffer
	code := queueTool(t.Context()).Run([]string{"submit", "--queue", root, file}, &out, &wrong)
	var job queue.Job
	if code == 0 || json.Unmarshal(out.Bytes(), &job) != nil || job.Sequence != 1 ||
		!strings.Contains(wrong.String(), "no worker could be started") {
		t.Fatal(code, out.String(), wrong.String())
	}
}

// TestSubmitTakesTheQueueFromSlayersConfig: with no --queue, the queue
// key of slayer's config, as SLAYER_QUEUE, is the queue.
func TestSubmitTakesTheQueueFromSlayersConfig(t *testing.T) {
	starter, _ := mockStarter(t)
	root, file := wakeQueue(t)
	starter.EXPECT().Start(root).Return(startedProcess, nil)
	t.Setenv("SLAYER_QUEUE", root)
	var out, wrong bytes.Buffer
	if code := queueTool(t.Context()).Run([]string{"submit", file}, &out, &wrong); code != 0 {
		t.Fatal(code, wrong.String())
	}
}

// anti-test of TestSubmitTakesTheQueueFromSlayersConfig: neither the flag
// nor the config names a queue, and the refusal names both.
func TestNoQueueRefusalNamesTheFlagAndTheConfigKey(t *testing.T) {
	t.Setenv("SLAYER_QUEUE", "")
	var out, wrong bytes.Buffer
	if code := queueTool(t.Context()).Run([]string{"status"}, &out, &wrong); code == 0 ||
		!strings.Contains(wrong.String(), "--queue") || !strings.Contains(wrong.String(), "queue key") {
		t.Fatal(code, wrong.String())
	}
}

// TestAWorkerThatFindsTheQueueHeldExitsZero: the loser of two started
// workers has nothing to do, and exits zero saying so.
func TestAWorkerThatFindsTheQueueHeldExitsZero(t *testing.T) {
	t.Setenv("SLAYER_RENDERS", "")
	root, _ := wakeQueue(t)
	holdWorkerLock(t, root)
	var out, wrong bytes.Buffer
	if code := queueTool(t.Context()).Run([]string{"work", "--queue", root}, &out, &wrong); code != 0 ||
		!strings.Contains(out.String(), "another worker holds this queue") {
		t.Fatal(code, out.String(), wrong.String())
	}
}
