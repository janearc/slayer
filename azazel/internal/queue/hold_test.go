package queue

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/janearc/slayer/azazel/internal/budget"
	"go.uber.org/mock/gomock"
)

// fakeGame stands in for game's lane verb: it writes its arguments to
// lane-arguments beside itself, writes "enter" to slots when it takes the
// slot and "leave" when it gives it back, and runs the command after "--"
// with GAME_LANES naming the slots file. It refuses any other call.
const fakeGame = `#!/bin/sh
here=$(dirname "$0")
echo "$@" > "$here/lane-arguments"
[ "$1" = lane ] && [ "$3" = -- ] || exit 64
lane=$2
shift 3
echo "enter $$" >> "$here/slots"
GAME_LANES="$lane=$here/slots" "$@"
code=$?
echo "leave $$" >> "$here/slots"
exit $code
`

// waitingGame is a game whose lane never has a slot: it writes its process
// number and waits.
const waitingGame = `#!/bin/sh
echo $$ > "$(dirname "$0")/game.pid"
exec /bin/sleep 600
`

// refusingGame is a game whose lane never starts the command.
const refusingGame = "#!/bin/sh\nexit 64\n"

// warning and critical are host readings the generated mocks return for
// those memory pressure levels.
var (
	warning = Vitals{Cause: budget.MemoryPressureStop, Pressure: "warning",
		Reason: "system memory pressure is at warning"}
	critical = Vitals{Stop: true, Cause: budget.MemoryPressureStop,
		Pressure: "critical", Reason: "system memory pressure is critical"}
)

// criticalStartReceipt is written after the render records its start.
const criticalStartReceipt = "render-started"

// criticalHelper stands in for execute-owned with a generated monitor.
// The monitor waits for the render's start record before reporting pressure.
func criticalHelper() int {
	if len(os.Args) != 7 || os.Args[1] != "execute-owned" {
		return 90
	}
	sequence, err := strconv.ParseUint(os.Args[6], 10, 64)
	if err != nil {
		return 91
	}
	monitor := NewMockMonitor(gomock.NewController(helperReporter{}))
	ready := Vitals{Ready: true, Pressure: "normal"}
	monitor.EXPECT().Read(gomock.Any(), gomock.Any(), 0).Return(ready, nil).AnyTimes()
	monitor.EXPECT().Read(gomock.Any(), gomock.Any(), gomock.Cond(func(group int) bool { return group > 1 })).
		DoAndReturn(func(_ context.Context, directory string, _ int) (Vitals, error) {
			// Consuming the receipt means the next attempt must write its own.
			err := os.Remove(filepath.Join(directory, criticalStartReceipt))
			if errors.Is(err, os.ErrNotExist) {
				return ready, nil
			}
			return critical, err
		}).AnyTimes()
	if err := At(os.Args[3]).executeOwned(context.Background(), sequence, os.Args[5], os.Stdout, monitor); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// laneQueue makes a queue pinned to the game script, with one render-lane
// job whose command is the shell body. It gives the store and the folder
// that holds the game script.
func laneQueue(t *testing.T, game, body string) (Store, string) {
	t.Helper()
	tools := t.TempDir()
	path := filepath.Join(tools, "game")
	if err := os.WriteFile(path, []byte(game), 0700); err != nil {
		t.Fatal(err)
	}
	s := At(filepath.Join(t.TempDir(), "queue"))
	if err := s.Init(t.Context(), Config{Game: path}); err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	script := filepath.Join(directory, "mock-render")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	request := Request{Agent: "studio", Key: "lane", Command: script,
		Directory: directory, Lane: "render", TimeoutSeconds: 60}
	if _, err := s.Submit(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	return s, tools
}

// observePressure makes a supervisor that reads the real host ignore its
// memory pressure, so the host's state does not decide the test.
func observePressure(t *testing.T, s Store) {
	t.Helper()
	if err := s.Tune(t.Context(), Tuning{Pressure: "observe"}); err != nil {
		t.Fatal(err)
	}
}

// dispatchingAs runs the dispatcher with RenderExecutor in the background,
// its supervisors being this test binary as helper, and every host reading
// in the dispatcher and before each start mocked ready.
func dispatchingAs(t *testing.T, s Store, helper string) (<-chan error, context.CancelFunc) {
	t.Helper()
	t.Setenv("AZAZEL_QUEUE_HELPER", helper)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	controller := gomock.NewController(t)
	probe := NewMockCapacityProbe(controller)
	probe.EXPECT().Read(gomock.Any(), gomock.Any()).Return(Capacity{Ready: true, GPUKnown: true}, nil).AnyTimes()
	monitor := NewMockMonitor(controller)
	monitor.EXPECT().Read(gomock.Any(), gomock.Any(), 0).Return(Vitals{Ready: true, Pressure: "normal"}, nil).AnyTimes()
	ctx, cancel := context.WithTimeout(t.Context(), 2*patience)
	t.Cleanup(cancel)
	done := make(chan error, 1)
	executor := RenderExecutor{Store: s, Executable: executable, monitor: monitor}
	go func() { done <- s.Dispatch(ctx, executor, probe, false) }()
	return done, cancel
}

// readText is the trimmed contents of path, or "" when it cannot be read.
func readText(path string) string {
	data, _ := os.ReadFile(path)
	return strings.TrimSpace(string(data))
}

// A render job's supervisor runs inside game's render lane: game is asked
// for "lane render --", the slot is held while the render runs, and it is
// given back when the render ends.
func TestARenderJobRunsInsideGamesRenderLane(t *testing.T) {
	s, tools := laneQueue(t, fakeGame, `tail -n 1 "${GAME_LANES#*=}" > seen`)
	observePressure(t, s)
	done, _ := dispatchingAs(t, s, "owned")
	finishes(t, done)
	state, err := s.Status(t.Context())
	if err != nil || state.Jobs[0].State != Succeeded {
		t.Fatal(state.Jobs[0], err)
	}
	arguments := readText(filepath.Join(tools, "lane-arguments"))
	if !strings.HasPrefix(arguments, "lane render -- ") || !strings.Contains(arguments, " execute-owned --queue ") {
		t.Fatalf("game was asked %q", arguments)
	}
	if seen := readText(filepath.Join(state.Jobs[0].Request.Directory, "seen")); !strings.HasPrefix(seen, "enter ") {
		t.Fatalf("the render ran without the slot: it saw %q", seen)
	}
	slots := strings.Fields(readText(filepath.Join(tools, "slots")))
	if len(slots) != 4 || slots[2] != "leave" {
		t.Fatalf("the slot was not taken once and given back: %q", slots)
	}
}

// Anti-test: a lane that never starts the supervisor fails the attempt
// and says so; it is not left running or fenced.
func TestALaneThatNeverStartsTheSupervisorFailsTheJob(t *testing.T) {
	s, _ := laneQueue(t, refusingGame, "exit 0")
	done, _ := dispatchingAs(t, s, "owned")
	finishes(t, done)
	state, err := s.Status(t.Context())
	job := state.Jobs[0]
	if err != nil || job.State != Failed || !strings.Contains(job.Result.Reason, "lane ended before the supervisor started") {
		t.Fatal(job, err)
	}
}

// Anti-test: a supervisor that started and stopped before the render, as
// on an expired lease or a ledger error, is retried, not failed.
func TestASupervisorThatStopsEarlyIsRetriedNotFailed(t *testing.T) {
	job := Job{State: Running, Held: laneWait}
	result := handback("", job, errors.New("exit status 1"), true)
	if !result.Deferred || result.Requeue || result.Stop || result.State == Failed {
		t.Fatal(result)
	}
}

// pressureMonitor is the generated monitor mock: the admission read is
// normal, and every read of the running group returns during.
func pressureMonitor(t *testing.T, directory string, during Vitals) *MockMonitor {
	t.Helper()
	monitor := unreadHost(t)
	first := monitor.EXPECT().Read(gomock.Any(), directory, 0).Return(Vitals{Ready: true, Pressure: "normal"}, nil)
	monitor.EXPECT().Read(gomock.Any(), directory, gomock.Cond(func(group int) bool { return group > 1 })).
		Return(during, nil).MinTimes(1).After(first)
	return monitor
}

// Warning does not stop a running job: it runs to success and the queue
// is not paused.
func TestWarningDoesNotStopARunningJob(t *testing.T) {
	s, j := executableFixture(t, "exec /bin/sleep 1")
	result := s.execute(t.Context(), j, io.Discard, pressureMonitor(t, j.Request.Directory, warning))
	state, err := s.Status(t.Context())
	if result.State != Succeeded || result.Stop || err != nil || state.Paused != "" {
		t.Fatal(result, state.Paused, err)
	}
}

// Critical through the whole chain: the dispatcher claims, game's lane
// starts execute-owned, critical stops the render, the parent reads a
// requeue and puts the job back, the slot is given back each time, and
// at the third stop the job fails saying why. The queue is never paused.
func TestCriticalRequeuesThroughTheChainAndFailsAtTheCap(t *testing.T) {
	s, tools := laneQueue(t, fakeGame, "echo started >> runs && : > "+criticalStartReceipt+" && exec /bin/sleep 30")
	done, _ := dispatchingAs(t, s, "owned-critical")
	finishes(t, done)
	state, err := s.Status(t.Context())
	job := state.Jobs[0]
	if err != nil || job.State != Failed || job.Attempt != maximumPressureStops || state.Paused != "" ||
		!strings.Contains(job.Result.Reason, "critical memory pressure 3 times") {
		t.Fatal(job, state.Paused, err)
	}
	runs := readText(filepath.Join(job.Request.Directory, "runs"))
	slots := readText(filepath.Join(tools, "slots"))
	if strings.Count(runs, "started") != maximumPressureStops ||
		strings.Count(slots, "enter") != maximumPressureStops || strings.Count(slots, "leave") != maximumPressureStops {
		t.Fatalf("runs %q, slots %q", runs, slots)
	}
}

// Critical stops a running job and requeues it: the group is gone, the
// job is not failed, the queue is not paused, and the attempt goes back to
// the queue for a later claim.
func TestCriticalRequeuesARunningJob(t *testing.T) {
	holdFixtureLane(t)
	s, j := executableFixture(t, "exec /bin/sleep 30")
	monitor := pressureMonitor(t, j.Request.Directory, critical)
	if err := s.executeSelected(t.Context(), j.Sequence, j.Worker, io.Discard, monitor); err != nil {
		t.Fatal(err)
	}
	state, err := s.Status(t.Context())
	left := state.Jobs[0]
	if err != nil || left.State != Running || left.Executing || left.ProcessGroup < 2 || !gone(left.ProcessGroup) ||
		state.Paused != "" || left.PressureStops != 1 {
		t.Fatal(left, state.Paused, err)
	}
	result := handback(state.Paused, left, nil, false)
	if !result.Deferred || !result.Requeue || result.Stop || !strings.HasPrefix(result.Reason, "requeued: ") {
		t.Fatal(result)
	}
	executor := NewMockExecutor(gomock.NewController(t))
	executor.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).Return(result)
	if err := s.run(t.Context(), executor, j); err != nil {
		t.Fatal(err)
	}
	state, err = s.Status(t.Context())
	back := state.Jobs[0]
	if err != nil || back.State != Queued || back.Worker != "" || back.Attempt != j.Attempt || state.Paused != "" {
		t.Fatal(back, state.Paused, err)
	}
}

// Anti-test: an attempt whose supervisor still says it executes is fenced,
// never requeued, whatever it holds.
func TestAnExecutingAttemptIsNeverRequeued(t *testing.T) {
	job := Job{State: Running, Executing: true, ProcessGroup: 99, Held: "requeued: critical"}
	if result := handback("", job, nil, true); !result.Uncertain || result.Deferred || result.Requeue {
		t.Fatal(result)
	}
}

// Warning holds new starts of a CPU job and normal releases them with no
// resume; a critical reading between them holds too, and neither pauses.
func TestWarningHoldsStartsAndNormalReleasesThem(t *testing.T) {
	s, r := fixture(t)
	r.Lane = "render"
	if _, err := s.Submit(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	readings := []Capacity{
		{Cause: warning.Cause, Pressure: warning.Pressure, Reason: warning.Reason, GPUKnown: true},
		{Cause: warning.Cause, Pressure: warning.Pressure, Reason: warning.Reason, GPUKnown: true},
		{Stop: true, Cause: critical.Cause, Pressure: critical.Pressure, Reason: critical.Reason, GPUKnown: true},
	}
	var reads atomic.Int32
	held := int32(len(readings))
	probe := NewMockCapacityProbe(gomock.NewController(t))
	probe.EXPECT().Read(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ string) (Capacity, error) {
		read := reads.Add(1)
		state, err := s.Status(ctx)
		if read > 1 && read <= held+1 && (err != nil || state.Jobs[0].State != Queued || state.Paused != "" || state.Scheduling.Held == "") {
			t.Errorf("read %d: a held start was not held, or the queue paused: %+v %v", read, state, err)
		}
		if read <= held {
			return readings[read-1], nil
		}
		return Capacity{Ready: true, Pressure: "normal", Load: 1, LoadKnown: true, Processors: sixteenProcessors}, nil
	}).AnyTimes()
	executor := NewMockExecutor(gomock.NewController(t))
	executor.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(context.Context, Job, io.Writer) Result {
		if read := reads.Load(); read <= held {
			t.Errorf("started on read %d, before the host read normal", read)
		}
		return Result{State: Succeeded}
	})
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	if err := s.Dispatch(ctx, executor, probe, false); err != nil {
		t.Fatal(err)
	}
	state, err := s.Status(t.Context())
	if err != nil || state.Jobs[0].State != Succeeded || state.Paused != "" {
		t.Fatal(state.Jobs[0], state.Paused, err)
	}
}

// A render attempt waiting for its lane holds the claims of its own lane
// only: a tests job is claimed beside it, the next render job waits, and
// it is claimed once the first attempt's supervisor starts.
func TestAWaitingLaneBlocksOnlyItsOwnLane(t *testing.T) {
	s, r := fixture(t)
	for i, lane := range []string{"render", "tests", "render"} {
		r.Lane, r.Key = lane, fmt.Sprintf("lane-%d", i)
		if _, err := s.Submit(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Now()
	claim := func(owner string) (Job, error) {
		at = at.Add(loadAverageWindow + time.Second)
		return s.claimAvailable(t.Context(), owner, measured(t, s, 0, true, "normal", sixteenProcessors), at)
	}
	first, err := claim("first")
	if err != nil || first.Sequence != 1 || first.Held != laneWait {
		t.Fatal(first, err)
	}
	beside, err := claim("beside")
	if err != nil || beside.Sequence != 2 {
		t.Fatal("a tests job was held by a render lane wait", beside, err)
	}
	supervising(t, s, beside)
	if _, err := claim("early"); !errors.Is(err, ErrActive) {
		t.Fatal("a second render job was claimed while the first waits", err)
	}
	state, err := s.Status(t.Context())
	if err != nil || !strings.Contains(state.Scheduling.Held, laneWait) {
		t.Fatal(state.Scheduling, err)
	}
	supervising(t, s, first)
	if next, err := claim("next"); err != nil || next.Sequence != 3 {
		t.Fatal(next, err)
	}
}

// A worker stop kills the game lane process its attempt waits in, and the
// attempt goes back to the queue, so no stale supervisor starts later.
func TestAWorkerStopKillsAWaitingLane(t *testing.T) {
	s, tools := laneQueue(t, waitingGame, "exit 0")
	done, stop := dispatchingAs(t, s, "owned")
	waiting := awaitJob(t, s, "the lane recorded", func(job Job) bool {
		return job.Lane.Group > 1 && job.Held == laneWait && readText(filepath.Join(tools, "game.pid")) != ""
	})
	stop()
	<-done
	state, err := s.Status(t.Context())
	if err != nil || state.Jobs[0].State != Queued || !gone(waiting.Lane.Group) {
		t.Fatal(state.Jobs[0], err)
	}
}

// Recovery of an attempt still waiting for its lane kills the lane process
// it recorded before it puts the attempt back in the queue.
func TestRecoveryKillsAWaitingLaneBeforeRequeue(t *testing.T) {
	s, _ := laneQueue(t, fakeGame, "exit 0")
	job, err := s.claimAvailable(t.Context(), "gone-worker", measured(t, s, 0, true, "normal", sixteenProcessors), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	lane := exec.Command("/bin/sleep", "600")
	lane.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := lane.Start(); err != nil {
		t.Fatal(err)
	}
	reaped := make(chan error, 1)
	go func() { reaped <- lane.Wait() }()
	t.Cleanup(func() { _ = lane.Process.Kill() })
	if err := s.recordLane(t.Context(), job, lane.Process.Pid); err != nil {
		t.Fatal(err)
	}
	if err := s.recoverAttempt(t.Context(), job.Sequence, job.Worker, false); err != nil {
		t.Fatal(err)
	}
	select {
	case <-reaped:
	case <-time.After(patience):
		t.Fatal("the waiting lane process was left running")
	}
	state, err := s.Status(t.Context())
	if err != nil || state.Jobs[0].State != Queued {
		t.Fatal(state.Jobs[0], err)
	}
}

// A worker that starts clears a pause a memory reading left, since memory
// pressure no longer pauses the queue.
func TestStartClearsAMemoryPause(t *testing.T) {
	if paused := pausedAfterStart(t, "system memory pressure is not normal"); paused != "" {
		t.Fatalf("the memory pause stayed: %q", paused)
	}
}

// Anti-test: a disk pause survives a start; only resume clears it.
func TestStartKeepsADiskPause(t *testing.T) {
	if paused := pausedAfterStart(t, "free disk below 30 GiB"); paused == "" {
		t.Fatal("a start cleared the disk pause")
	}
}

// pausedAfterStart pauses an empty queue with reason, runs one dispatch
// with generated mocks, and gives the pause it leaves.
func pausedAfterStart(t *testing.T, reason string) string {
	t.Helper()
	s, _ := fixture(t)
	if err := s.Pause(t.Context(), reason); err != nil {
		t.Fatal(err)
	}
	controller := gomock.NewController(t)
	probe := NewMockCapacityProbe(controller)
	probe.EXPECT().Read(gomock.Any(), gomock.Any()).Return(Capacity{Ready: true, GPUKnown: true}, nil).AnyTimes()
	if err := s.Dispatch(t.Context(), NewMockExecutor(controller), probe, false); err != nil {
		t.Fatal(err)
	}
	state, err := s.Status(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return state.Paused
}
