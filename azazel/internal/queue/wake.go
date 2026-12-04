package queue

import (
	"context"
	"errors"
)

// WorkerServing reports whether a worker holds worker.lock. It takes the
// lock without waiting and gives it back at once, so it never stands in
// for a worker.
func (s Store) WorkerServing() (bool, error) {
	lock, err := s.workerLock()
	if errors.Is(err, ErrActive) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, lock.Close()
}

// Drain dispatches until the queue is empty, without serving. A
// submission that found the lock held while the worker was leaving would
// otherwise wait for nobody; so after each round gives the lock back,
// Drain reads the ledger and dispatches again while a job is queued.
// ErrActive from any round means another worker holds the queue.
func (s Store) Drain(ctx context.Context, executor Executor, probe CapacityProbe) error {
	return s.drain(ctx, dispatchRound{s, executor, probe})
}

// DrainRound is one round of dispatch, which Drain repeats.
type DrainRound interface {
	// Run dispatches until the queue looks empty, then lets go of the
	// worker lock.
	Run(context.Context) error
}

// dispatchRound is the round a worker runs: Dispatch without serving.
type dispatchRound struct {
	store    Store
	executor Executor
	probe    CapacityProbe
}

// Run dispatches once, without serving.
func (round dispatchRound) Run(ctx context.Context) error {
	return round.store.Dispatch(ctx, round.executor, round.probe, false)
}

// drain is Drain with its round given, so a test can hold the lock across
// a submission the way a leaving worker does.
func (s Store) drain(ctx context.Context, round DrainRound) error {
	for {
		if err := round.Run(ctx); err != nil {
			return err
		}
		waiting, err := s.waiting(ctx)
		if err != nil || !waiting {
			return err
		}
	}
}

// waiting reports whether a job is queued on an unpaused queue. A paused
// queue waits for resume, not for another round.
func (s Store) waiting(ctx context.Context) (bool, error) {
	state, err := s.Status(ctx)
	if err != nil || state.Paused != "" {
		return false, err
	}
	for _, job := range state.Jobs {
		if job.State == Queued {
			return true, nil
		}
	}
	return false, nil
}
