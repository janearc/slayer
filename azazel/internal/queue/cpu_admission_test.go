package queue

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/janearc/slayer/azazel/internal/budget"
	"go.uber.org/mock/gomock"
)

// sixteenProcessors is the host the mocked measurements describe.
const sixteenProcessors = 16

// deepQueue is how many CPU jobs the deep-queue tests submit.
const deepQueue = 300

// measured is one sample taken through the generated capacity mock: a
// ready host with the given load, pressure and processors.
func measured(t *testing.T, s Store, load float64, known bool, pressure string, processors int) Capacity {
	t.Helper()
	system := NewMockCapacitySystem(gomock.NewController(t))
	system.EXPECT().Host(gomock.Any(), s.root).Return(budget.HostObservation{
		Ready: true, Pressure: pressure, Load: load, LoadKnown: known,
	}, nil)
	system.EXPECT().GPU().Return(30, true)
	system.EXPECT().Processors().Return(processors)
	sample, err := readCapacity(t.Context(), s.root, system)
	if err != nil {
		t.Fatal(err)
	}
	return sample
}

// submitCPU queues count CPU jobs, each with the given Go workers.
func submitCPU(t *testing.T, s Store, r Request, count int, workers string) {
	t.Helper()
	r.Lane = "render"
	if workers != "" {
		r.Environment = map[string]string{"SLAYER_CPU_WORKERS": workers}
	}
	for i := range count {
		r.Key = fmt.Sprintf("cpu-%d", i)
		if _, err := s.Submit(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
}

// admitUntilHeld claims a CPU job a load window apart, measuring before
// each claim a load of base plus one for each running single-worker job,
// until a claim is held. It gives how many run, and the last claim time.
func admitUntilHeld(t *testing.T, s Store, base float64, at time.Time, running int) (int, time.Time) {
	t.Helper()
	for ; running < deepQueue; running++ {
		sample := measured(t, s, base+float64(running), true, "normal", sixteenProcessors)
		at = at.Add(loadAverageWindow + time.Second)
		job, err := s.claimAvailable(t.Context(), fmt.Sprintf("worker-%d", running), sample, at)
		if errors.Is(err, ErrActive) {
			return running, at
		}
		if err != nil {
			t.Fatal(err)
		}
		supervising(t, s, job)
	}
	return running, at
}

// supervising marks a claimed job as its supervisor does once it starts,
// so it no longer waits for its lane and the next claim of the lane may go.
func supervising(t *testing.T, s Store, job Job) {
	t.Helper()
	if err := s.transact(t.Context(), false, func(st *Snapshot) error {
		current, err := st.job(job.Sequence)
		if err != nil {
			return err
		}
		current.Executing, current.Held = true, ""
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// TestADeepQueueAdmitsUpToTheMeasuredRoom: hundreds queued, the worker
// starts CPU jobs while load stays under fourteen of sixteen processors,
// no further, and more when the load falls.
func TestADeepQueueAdmitsUpToTheMeasuredRoom(t *testing.T) {
	s, r := fixture(t)
	submitCPU(t, s, r, deepQueue, "1")
	running, at := admitUntilHeld(t, s, 4, time.Now(), 0)
	if running != 10 {
		t.Fatalf("load 4 left room for %d jobs; want 10", running)
	}
	state, err := s.Status(t.Context())
	if err != nil || !strings.Contains(state.Scheduling.Held, "no CPU room") {
		t.Fatalf("held %q, %v", state.Scheduling.Held, err)
	}
	if running, _ = admitUntilHeld(t, s, 0, at, running); running != 14 {
		t.Fatalf("with the load gone, %d jobs run; want 14", running)
	}
}

// anti-test of TestADeepQueueAdmitsUpToTheMeasuredRoom: with no
// processor count, no known load, or memory pressure, only the guaranteed
// two start, however deep the queue.
func TestUnmeasuredRoomStartsOnlyTheGuaranteed(t *testing.T) {
	for _, host := range []struct {
		name       string
		known      bool
		pressure   string
		processors int
	}{
		{"processors unknown", true, "normal", 0},
		{"load unknown", false, "normal", sixteenProcessors},
		{"pressure", true, "elevated", sixteenProcessors},
	} {
		t.Run(host.name, func(t *testing.T) {
			s, r := fixture(t)
			submitCPU(t, s, r, deepQueue, "1")
			at, running := time.Now(), 0
			for ; running < deepQueue; running++ {
				at = at.Add(loadAverageWindow + time.Second)
				sample := measured(t, s, 0, host.known, host.pressure, host.processors)
				owner := fmt.Sprintf("worker-%d", running)
				job, err := s.claimAvailable(t.Context(), owner, sample, at)
				if err != nil {
					if !errors.Is(err, ErrActive) {
						t.Fatal(err)
					}
					break
				}
				supervising(t, s, job)
			}
			if running != guaranteedCPUJobs {
				t.Fatalf("%d started; want %d", running, guaranteedCPUJobs)
			}
		})
	}
}

// TestStartsTheLoadCannotShowYetCountAsBusy: two renders of eight workers
// fill the room until the one-minute load can show them.
func TestStartsTheLoadCannotShowYetCountAsBusy(t *testing.T) {
	s, r := fixture(t)
	submitCPU(t, s, r, 3, "")
	now := time.Now()
	for _, owner := range []string{"one", "two"} {
		job, err := s.claimAvailable(t.Context(), owner, measured(t, s, 0, true, "normal", sixteenProcessors), now)
		if err != nil {
			t.Fatal(err)
		}
		supervising(t, s, job)
	}
	early := now.Add(cpuAdmissionInterval + time.Second)
	if _, err := s.claimAvailable(t.Context(), "early", measured(t, s, 0, true, "normal", sixteenProcessors), early); !errors.Is(err, ErrActive) {
		t.Fatalf("a third start while sixteen workers are unmeasured: %v", err)
	}
	later := now.Add(loadAverageWindow + time.Second)
	if _, err := s.claimAvailable(t.Context(), "later", measured(t, s, 0, true, "normal", sixteenProcessors), later); err != nil {
		t.Fatalf("held after the load had time to show the work: %v", err)
	}
}

// TestTheCeilingCapsMeasuredRoom: the worker's ceiling stops starts the
// load would allow, and a tuned ceiling wins over the worker's.
func TestTheCeilingCapsMeasuredRoom(t *testing.T) {
	s, r := fixture(t)
	submitCPU(t, s, r, deepQueue, "1")
	s, err := s.WithCPUJobs(3)
	if err != nil {
		t.Fatal(err)
	}
	running, at := admitUntilHeld(t, s, 0, time.Now(), 0)
	if running != 3 {
		t.Fatalf("%d started under a ceiling of 3", running)
	}
	if err := s.Tune(t.Context(), Tuning{CPUJobs: 5}); err != nil {
		t.Fatal(err)
	}
	if running, _ = admitUntilHeld(t, s, 0, at, running); running != 5 {
		t.Fatalf("%d started under a tuned ceiling of 5", running)
	}
	for _, limit := range []int{0, -1, maximumTunableCPUJobs + 1} {
		if _, err := s.WithCPUJobs(limit); err == nil {
			t.Fatalf("accepted a ceiling of %d", limit)
		}
	}
}

// TestExtraCPURendersFollowHostObservations: past the guaranteed two, a
// start needs a known load under the idle share and normal pressure. A
// busy GPU no longer holds CPU work.
func TestExtraCPURendersFollowHostObservations(t *testing.T) {
	for _, tc := range []struct {
		name      string
		load      float64
		loadKnown bool
		pressure  string
		want      bool
	}{
		{"room", 7, true, "normal", true},
		{"load at the idle share", 14, true, "normal", false},
		{"load unknown", 0, false, "normal", false},
		{"pressure", 7, true, "elevated", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, r := fixture(t)
			submitCPU(t, s, r, 3, "")
			now := time.Now()
			for i := 0; i < guaranteedCPUJobs; i++ {
				sample := measured(t, s, tc.load, tc.loadKnown, tc.pressure, sixteenProcessors)
				job, err := s.claimAvailable(t.Context(), fmt.Sprintf("worker-%d", i), sample, now)
				if err != nil {
					t.Fatal(err)
				}
				supervising(t, s, job)
			}
			sample := measured(t, s, tc.load, tc.loadKnown, tc.pressure, sixteenProcessors)
			_, err := s.claimAvailable(t.Context(), "third", sample, now.Add(loadAverageWindow+time.Second))
			if tc.want && err != nil {
				t.Fatal(err)
			}
			if !tc.want && !errors.Is(err, ErrActive) {
				t.Fatalf("got %v", err)
			}
		})
	}
}
