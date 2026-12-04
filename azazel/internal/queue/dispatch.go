package queue

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"github.com/janearc/slayer/azazel/internal/budget"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Capacity names the sampled GPU counter and keeps host admission separate.
type Capacity struct {
	Cause     budget.StopCause
	Pressure  string
	Ready     bool
	Stop      bool
	Reason    string
	GPU       int
	GPUKnown  bool
	Load      float64
	LoadKnown bool
	// Processors is the host's logical processor count; zero is unknown.
	Processors int
}

// CapacityProbe supplies current host pressure and device utilization.
type CapacityProbe interface {
	Read(context.Context, string) (Capacity, error)
}

// Scheduling reports the capacity decision, including holds, to every client.
type Scheduling struct {
	Observed   time.Time `json:"observed"`
	GPUCounter string    `json:"gpu_counter"`
	GPUPercent int       `json:"gpu_percent"`
	GPUKnown   bool      `json:"gpu_known"`
	Target     int       `json:"gpu_target"`
	GPUActive  int       `json:"gpu_active"`
	GPULimit   int       `json:"gpu_limit"`
	CPUActive  int       `json:"cpu_active"`
	CPULimit   int       `json:"cpu_limit"`
	Load       float64   `json:"load"`
	LoadKnown  bool      `json:"load_known"`
	Held       string    `json:"held,omitempty"`
}

// These bounds limit in-flight staging while pressure measurements catch up.
const maximumGPUJobs = 64
const defaultGPUJobs = 4
const maximumTunableCPUJobs = 64

// defaultCPUJobs is the ceiling on CPU attempts when neither tune nor the
// worker sets one. It is generous: measured room governs below it.
const defaultCPUJobs = maximumTunableCPUJobs

// guaranteedCPUJobs is how many CPU attempts start on a ready host without
// a load measurement, as the old fixed limit of two did.
const guaranteedCPUJobs = 2

// cpuIdleShare: CPU starts past the guaranteed ones keep one processor in
// this many idle. On sixteen processors that is the old load ceiling, 14.
const cpuIdleShare = 8

// loadAverageWindow is how long a start takes to show in the one-minute
// load; until then its workers are counted as busy.
const loadAverageWindow = time.Minute

// defaultRenderWorkers is a render's Go workers when its request does not
// set SLAYER_CPU_WORKERS.
const defaultRenderWorkers = 8

// Allow time for host load to react before claiming another CPU job.
const cpuAdmissionInterval = 10 * time.Second
const gpuAdmissionInterval = 5 * time.Second
const renderLeaseDuration = 30 * time.Second

// WithGPUJobs bounds concurrent GPU scene construction for this worker.
func (s Store) WithGPUJobs(limit int) (Store, error) {
	if limit < 1 || limit > maximumGPUJobs {
		return Store{}, fmt.Errorf("GPU jobs must be between 1 and %d", maximumGPUJobs)
	}
	s.gpuJobs = limit
	return s, nil
}

// WithCPUJobs sets this worker's ceiling on concurrent CPU attempts.
func (s Store) WithCPUJobs(limit int) (Store, error) {
	if limit < 1 || limit > maximumTunableCPUJobs {
		return Store{}, fmt.Errorf("CPU jobs must be between 1 and %d", maximumTunableCPUJobs)
	}
	s.cpuJobs = limit
	return s, nil
}

// cpuCeiling is the tuned ceiling, else the worker's, else the default.
func (s Store) cpuCeiling(tuned int) int {
	switch {
	case tuned > 0:
		return tuned
	case s.cpuJobs > 0:
		return s.cpuJobs
	}
	return defaultCPUJobs
}

// cpuRoom says whether another CPU attempt may start beside running ones,
// and why not.
//
// Past the guaranteed starts it needs a known load, normal memory pressure
// and the start spacing, and the load with the workers of starts it cannot
// show yet must stay under the processors' idle share.
func cpuRoom(sample Capacity, jobs []Job, running, ceiling int, now time.Time) string {
	if running >= ceiling {
		return fmt.Sprintf("CPU ceiling of %d attempts reached", ceiling)
	}
	if running < guaranteedCPUJobs {
		return ""
	}
	recent, last := recentCPUWorkers(jobs, now)
	room := float64(sample.Processors) * (cpuIdleShare - 1) / cpuIdleShare
	switch {
	case !sample.LoadKnown:
		return "CPU load unavailable"
	case sample.Pressure != "normal":
		return "memory pressure is not normal"
	case sample.Processors < 1:
		return "processor count unavailable"
	case now.Sub(last) < cpuAdmissionInterval:
		return "waiting between CPU starts"
	case sample.Load+float64(recent) >= room:
		return fmt.Sprintf("no CPU room: load %.1f and %d workers started "+
			"in the last minute, of %.1f", sample.Load, recent, room)
	}
	return ""
}

// recentCPUWorkers counts the Go workers of CPU attempts started within
// the load window, and gives the latest CPU start. A start after now came
// from a clock that has since stepped back; it is long enough ago.
func recentCPUWorkers(jobs []Job, now time.Time) (int, time.Time) {
	workers, last := 0, time.Time{}
	for _, job := range jobs {
		if job.Request.Lane == "gpu" || job.Started.After(now) {
			continue
		}
		if job.Started.After(last) {
			last = job.Started
		}
		if now.Sub(job.Started) < loadAverageWindow {
			workers += renderWorkers(job.Request)
		}
	}
	return workers, last
}

// renderWorkers is the Go workers a render runs with.
func renderWorkers(request Request) int {
	workers, err := strconv.Atoi(request.Environment["SLAYER_CPU_WORKERS"])
	if err != nil {
		return defaultRenderWorkers
	}
	return workers
}

// gpuLimit preserves the default for callers without an explicit setting.
func (s Store) gpuLimit() int {
	if s.gpuJobs == 0 {
		return defaultGPUJobs
	}
	return s.gpuJobs
}

type dispatched struct {
	sequence uint64
	err      error
}

type dispatchMode int

const (
	allWork dispatchMode = iota
	cpuWork
	gpuWork
)

// accepts reports whether mode may start job. GPU work takes the GPU lane,
// CPU work takes every other lane, and all work takes both.
func (mode dispatchMode) accepts(job Job) bool {
	return mode == allWork || mode == gpuWork && job.Request.Lane == "gpu" || mode == cpuWork && job.Request.Lane != "gpu"
}

// Dispatch fills independently available slots and adopts surviving supervisors.
func (s Store) Dispatch(ctx context.Context, executor Executor, probe CapacityProbe, serve bool) error {
	return s.dispatch(ctx, executor, probe, serve, allWork, nil)
}

// dispatch holds one coordinator lock for its resource class.
func (s Store) dispatch(ctx context.Context, executor Executor, probe CapacityProbe, serve bool, mode dispatchMode, tick func(context.Context) error) error {
	if executor == nil || probe == nil {
		return ErrUnsafe
	}
	name := "worker.lock"
	if mode == gpuWork {
		name = "gpu-worker.lock"
	}
	lease, err := s.lockFile(name)
	if err != nil {
		return err
	}
	defer lease.Close()
	if err := s.clearMemoryPause(ctx); err != nil {
		return err
	}
	runCtx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	finished := make(chan dispatched, maximumGPUJobs+maximumTunableCPUJobs)
	owned := map[uint64]bool{}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.reconcileMode(ctx, owned, mode); err != nil {
			return err
		}
		if tick != nil {
			if err := tick(ctx); err != nil {
				return err
			}
		}
		capacity, err := probe.Read(ctx, s.root)
		if err != nil {
			capacity = Capacity{Reason: err.Error()}
		}
		if capacity.Cause != "" {
			adjusted, err := s.runtimeVitals(ctx, Vitals{Ready: capacity.Ready, Stop: capacity.Stop, Reason: capacity.Reason, Pressure: capacity.Pressure, Cause: capacity.Cause})
			if err != nil {
				return err
			}
			capacity.Ready, capacity.Stop = adjusted.Ready, adjusted.Stop
		}
		// Memory pressure only holds starts, which claim releases by itself
		// when the host reads normal again; a disk stop pauses.
		if capacity.Stop && !memoryHold(capacity.Cause) {
			if err := s.Pause(ctx, capacity.Reason); err != nil {
				return err
			}
		}
		job, err := s.claimMode(ctx, rand.Text(), capacity, time.Now(), mode)
		switch {
		case err == nil:
			owned[job.Sequence] = true
			workers.Add(1)
			go func() {
				defer workers.Done()
				result := dispatched{job.Sequence, s.run(runCtx, executor, job)}
				select {
				case finished <- result:
				case <-runCtx.Done():
				}
			}()
		case errors.Is(err, ErrEmpty):
			if !serve && len(owned) == 0 {
				return nil
			}
		case errors.Is(err, ErrActive):
		case errors.Is(err, ErrPaused):
			if !serve {
				state, err := s.Status(ctx)
				if err != nil {
					return err
				}
				active := false
				for _, job := range state.Jobs {
					if job.State == Running && mode.accepts(job) {
						active = true
					}
				}
				if !active {
					return nil
				}
			}
		default:
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case result := <-finished:
			delete(owned, result.sequence)
			if result.err != nil && !errors.Is(result.err, ErrActive) {
				return result.err
			}
		case <-ticker.C:
		}
	}
}

// reconcile requeues unstarted attempts and observes children of a prior worker.
func (s Store) reconcile(ctx context.Context, owned map[uint64]bool) error {
	return s.reconcileMode(ctx, owned, allWork)
}

// reconcileMode leaves other coordinators' unstarted claims alone.
func (s Store) reconcileMode(ctx context.Context, owned map[uint64]bool, mode dispatchMode) error {
	state, err := s.Status(ctx)
	if err != nil {
		return err
	}
	for _, job := range state.Jobs {
		if job.State != Running || owned[job.Sequence] || !mode.accepts(job) {
			continue
		}
		lease, err := s.attemptLock(job)
		if errors.Is(err, ErrActive) {
			if watched := s.watchHeldAttempt(ctx, job, time.Now()); watched != nil && !errors.Is(watched, ErrOwner) {
				return watched
			}
			continue
		}
		if err != nil {
			return err
		}
		lease.Close()
		if err := s.recoverAttempt(ctx, job.Sequence, job.Worker, false); err != nil {
			if errors.Is(err, ErrOwner) {
				continue
			}
			if errors.Is(err, ErrActive) {
				if held := s.hold(ctx, job, "recovery: "+err.Error()); held != nil && !errors.Is(held, ErrOwner) {
					return held
				}
				continue
			}
			return err
		}
	}
	return nil
}

// claimAvailable selects the oldest eligible request without blocking CPU on GPU.
func (s Store) claimAvailable(ctx context.Context, owner string, sample Capacity, now time.Time) (Job, error) {
	return s.claimMode(ctx, owner, sample, now, allWork)
}

// claimMode shares one ledger while each coordinator owns only its resource class.
func (s Store) claimMode(ctx context.Context, owner string, sample Capacity, now time.Time, mode dispatchMode) (Job, error) {
	var selected Job
	decision := error(ErrActive)
	err := s.transact(ctx, false, func(state *Snapshot) error {
		defer func() {
			if state.Scheduling == nil {
				return
			}
			for _, job := range state.Jobs {
				if job.State == Running && strings.HasPrefix(job.Held, "recovery:") {
					if state.Scheduling.Held != "" {
						state.Scheduling.Held += "; "
					}
					state.Scheduling.Held += fmt.Sprintf("job %d %s", job.Sequence, job.Held)
				}
			}
		}()
		if state.Paused != "" {
			return ErrPaused
		}
		gpu, cpu, waiting, relevant := 0, 0, 0, 0
		var lastGPU time.Time
		for _, job := range state.Jobs {
			if (job.State == Queued || job.State == Running) && (mode != gpuWork || mode.accepts(job)) {
				relevant++
			}
			// A start time after now came from a clock that has since
			// stepped back; it is long enough ago, not an hour ahead.
			if job.Request.Lane == "gpu" && job.Started.After(lastGPU) && !job.Started.After(now) {
				lastGPU = job.Started
			}
			if job.State == Queued {
				waiting++
			}
			if job.State != Running {
				continue
			}
			if job.Request.Lane == "gpu" {
				gpu++
			} else {
				cpu++
			}
		}
		state.Scheduling = &Scheduling{Observed: now, GPUCounter: "Device Utilization %", GPUPercent: sample.GPU, GPUKnown: sample.GPUKnown, Target: 100, GPUActive: gpu, GPULimit: s.gpuLimit(), CPUActive: cpu, Held: sample.Reason}
		limit, interval := s.gpuLimit(), gpuAdmissionInterval
		if state.Tuning.GPUJobs != 0 {
			limit = state.Tuning.GPUJobs
		}
		if state.Tuning.GPUStartSeconds != 0 {
			interval = time.Duration(state.Tuning.GPUStartSeconds) * time.Second
		}
		state.Scheduling.GPULimit = limit
		cpuLimit := s.cpuCeiling(state.Tuning.CPUJobs)
		state.Scheduling.CPULimit = cpuLimit
		state.Scheduling.Load, state.Scheduling.LoadKnown = sample.Load, sample.LoadKnown
		if relevant == 0 {
			decision = ErrEmpty
			return nil
		}
		if !sample.Ready {
			return nil
		}
		gpuRoom := sample.GPUKnown && sample.GPU >= 0 && sample.GPU < 100 && gpu < limit && now.Sub(lastGPU) >= interval
		cpuReason := cpuRoom(sample, state.Jobs, cpu, cpuLimit, now)
		cpuFree := cpuReason == ""
		cpuWaiting := false
		for i := range state.Jobs {
			job := &state.Jobs[i]
			if job.State != Queued || !mode.accepts(*job) {
				continue
			}
			busy := job.Request.Lane != "gpu" && laneBusy(state.Jobs, job.Request.Lane)
			if busy && cpuFree {
				cpuReason = fmt.Sprintf("a %s attempt is %s", job.Request.Lane, laneWait)
			}
			if job.Request.Lane == "gpu" && !gpuRoom || job.Request.Lane != "gpu" && (!cpuFree || busy) {
				if job.Request.Lane != "gpu" {
					cpuWaiting = true
				}
				continue
			}
			job.State, job.Worker, job.Started = Running, owner, now.UTC()
			job.Attempt++
			job.LeaseUntil = now.UTC().Add(renderLeaseDuration)
			// A laned attempt waits for its lane from the claim on, so no
			// other attempt of that lane is claimed before it starts.
			job.Executing, job.ProcessGroup, job.Held, job.Lane = false, 0, "", LaneProcess{}
			if lanedJob(*job) {
				job.Held = laneWait
			}
			job.ProcessStartSeconds, job.ProcessStartMicroseconds, job.ProcessBootID = 0, 0, ""
			selected, decision = *job, nil
			if job.Request.Lane == "gpu" {
				state.Scheduling.GPUActive++
			} else {
				state.Scheduling.CPUActive++
			}
			return nil
		}
		if waiting > 0 {
			if cpuWaiting && cpuReason != "" {
				state.Scheduling.Held = cpuReason
			} else {
				state.Scheduling.Held = "waiting for GPU utilization, staging interval, or free CPU/GPU slots"
			}
		}
		return nil
	})
	if err != nil {
		return Job{}, err
	}
	return selected, decision
}
