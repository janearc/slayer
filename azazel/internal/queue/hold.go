package queue

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/janearc/slayer/azazel/internal/budget"
	"github.com/janearc/slayer/azazel/internal/footprint"
)

// laneWait is the hold a CPU attempt carries from its claim until its
// supervisor starts and clears it. While one attempt waits in a lane, no
// other attempt of that lane is claimed.
const laneWait = "waiting for a slot in game's lane"

// pinnedExecutables is how many executables a job carries when its queue
// pins game: the command, then game.
const pinnedExecutables = 2

// maximumPressureStops is how many attempts critical memory pressure may
// stop before the job fails: a render that itself causes the pressure must
// not go round for ever. Picked: three readings are not one bad minute.
const maximumPressureStops = 3

// memoryPausePrefix begins every reason a memory reading gives. Memory no
// longer pauses the queue, so a pause with this reason is cleared at start.
const memoryPausePrefix = "system memory pressure"

// laneReceiptVariable names the file an execute-owned supervisor writes as
// it starts, so its parent can tell a lane that never started it from a
// supervisor that started and stopped early.
const laneReceiptVariable = "AZAZEL_LANE_RECEIPT"

// laneReceiptText is what the supervisor writes in its receipt.
const laneReceiptText = "started\n"

// memoryHold says whether cause is memory pressure, which holds starts and
// requeues at critical but never pauses the queue. Only disk stops pause.
func memoryHold(cause budget.StopCause) bool {
	return cause == budget.MemoryPressureStop
}

// requeued is the result of a running attempt stopped by critical memory
// pressure: it goes back to the queue, and is neither failed nor paused.
func requeued(reason string) Result {
	return Result{Deferred: true, Requeue: true, ExitCode: -1,
		Reason: "requeued: " + reason}
}

// pressureCapped is the result for an attempt that critical pressure
// stopped once too often: it fails, saying so, and is not requeued.
func pressureCapped(stopped Result) Result {
	return Result{State: Failed, ExitCode: -1, Reason: fmt.Sprintf(
		"stopped by critical memory pressure %d times, so not requeued "+
			"again; last: %s", maximumPressureStops, stopped.Reason)}
}

// laneBusy says whether a claimed attempt of lane still waits for game.
func laneBusy(jobs []Job, lane string) bool {
	for _, job := range jobs {
		if job.State == Running && !job.Executing && job.Held == laneWait &&
			job.Request.Lane == lane {
			return true
		}
	}
	return false
}

// lanedJob says whether j's supervisor runs inside game's lane: a CPU job
// whose queue pinned game. Without a pinned game it runs bare, as before.
func lanedJob(j Job) bool {
	pinned := len(j.Files)-len(j.Request.Inputs) == pinnedExecutables
	return j.Request.Lane != "gpu" && pinned
}

// ownedCommand starts the execute-owned supervisor for j, inside game's
// lane for its kind when lanedJob says so, so `game lanes` lists it.
func (g jobExecutor) ownedCommand(j Job) (*exec.Cmd, bool) {
	owned := []string{"execute-owned", "--queue", g.Store.root,
		"--worker", j.Worker, strconv.FormatUint(j.Sequence, 10)}
	if !lanedJob(j) {
		return exec.Command(g.Executable, owned...), false
	}
	lane := []string{"lane", j.Request.Lane, "--", g.Executable}
	return exec.Command(j.Files[1].Path, append(lane, owned...)...), true
}

// laneReceipt is the receipt path for the attempt at sequence.
func (s Store) laneReceipt(sequence uint64) string {
	return filepath.Join(s.root, fmt.Sprintf("%020d.lane", sequence))
}

// markLaneReceipt writes the receipt its parent asked for, if it asked.
// A path other than this queue's for sequence is refused.
func (s Store) markLaneReceipt(sequence uint64) error {
	path := os.Getenv(laneReceiptVariable)
	if path == "" {
		return nil
	}
	if path != s.laneReceipt(sequence) {
		return ErrUnsafe
	}
	return os.WriteFile(path, []byte(laneReceiptText), 0600)
}

// receiptWritten says whether the supervisor wrote its receipt.
func receiptWritten(path string) bool {
	data, err := os.ReadFile(path)
	return err == nil && string(data) == laneReceiptText
}

// recordLane keeps the identity of the lane process group in the ledger.
func (s Store) recordLane(ctx context.Context, j Job, pid int) error {
	leader, known := captureWithin(ctx, pid, func(pid int) (footprint.Leader, bool) {
		return footprint.CaptureLeader(pid, footprint.Native(), footprint.BootID)
	})
	return s.transact(ctx, false, func(st *Snapshot) error {
		current, err := st.job(j.Sequence)
		if err != nil {
			return err
		}
		if current.Worker != j.Worker || current.State != Running {
			return ErrOwner
		}
		var named Job
		recordLeader(&named, pid, leader, known)
		current.Lane = LaneProcess{Group: named.ProcessGroup,
			StartSeconds:      named.ProcessStartSeconds,
			StartMicroseconds: named.ProcessStartMicroseconds,
			BootID:            named.ProcessBootID}
		return nil
	})
}

// stopLane kills the recorded lane group of an attempt that never ran,
// and only when its leader is still the process the ledger named.
func stopLane(job Job, via groupSignaller) error {
	group := job.Lane.Group
	if group < 2 || errors.Is(via.kill(-group, 0), syscall.ESRCH) {
		return nil
	}
	named := Job{ProcessGroup: group, ProcessStartSeconds: job.Lane.StartSeconds,
		ProcessStartMicroseconds: job.Lane.StartMicroseconds,
		ProcessBootID:            job.Lane.BootID}
	if err := signalOrphan(named, via); err != nil {
		return fmt.Errorf("%w: lane process: %w", ErrActive, err)
	}
	return nil
}

// clearMemoryPause lifts a pause a memory reading set. Memory pressure
// holds starts now and never pauses, so such a pause is left from before.
func (s Store) clearMemoryPause(ctx context.Context) error {
	return s.transact(ctx, false, func(st *Snapshot) error {
		if strings.HasPrefix(st.Paused, memoryPausePrefix) {
			st.Paused = ""
		}
		return nil
	})
}

// handback reads what a supervisor left of an attempt it did not finish.
// Still waiting for its lane: failed if the supervisor never started, so
// the lane failed, and retried if it started and stopped early.
func handback(paused string, job Job, exited error, started bool) Result {
	switch {
	case job.Executing:
		return Result{Uncertain: true, Reason: ErrActive.Error()}
	case job.Held == laneWait && started:
		return Result{Deferred: true, Reason: fmt.Sprintf(
			"supervisor stopped before the render: %v", exited)}
	case job.Held == laneWait:
		return Result{State: Failed, ExitCode: -1, Reason: fmt.Sprintf(
			"game's lane ended before the supervisor started: %v", exited)}
	}
	return heldHandback(paused, job)
}

// heldHandback is handback for an attempt not waiting for its lane. A
// deferral after launch is a requeue; one before launch is retried in
// place; with nothing held the attempt stays fenced.
func heldHandback(paused string, job Job) Result {
	switch {
	case job.Held == "":
		return Result{Uncertain: true, Reason: ErrActive.Error()}
	case job.ProcessGroup > 1:
		return Result{Deferred: true, Requeue: true, ExitCode: -1,
			Reason: job.Held}
	}
	return Result{Deferred: true, Stop: paused != "", Reason: job.Held}
}
