package queue

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
)

// TestWorkerServingSeesAHeldLock: a held worker.lock reads as serving, and
// asking never leaves the lock held.
func TestWorkerServingSeesAHeldLock(t *testing.T) {
	s, _ := fixture(t)
	if serving, err := s.WorkerServing(); err != nil || serving {
		t.Fatalf("an idle queue reads as served: %v, %v", serving, err)
	}
	lock, err := s.workerLock()
	if err != nil {
		t.Fatal("asking left the lock held:", err)
	}
	if serving, err := s.WorkerServing(); err != nil || !serving {
		t.Fatalf("a held lock reads as idle: %v, %v", serving, err)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	if serving, err := s.WorkerServing(); err != nil || serving {
		t.Fatalf("a released lock reads as served: %v, %v", serving, err)
	}
}

// leavingRound is one round of a worker that has seen the queue empty and
// still holds worker.lock when a submission commits. The submission finds
// the lock held, so it starts nobody; then the worker lets go.
func leavingRound(t *testing.T, s Store, request Request) func(context.Context) error {
	return func(ctx context.Context) error {
		lock, err := s.workerLock()
		if err != nil {
			return err
		}
		if _, err := s.claimAvailable(ctx, "leaving", Capacity{}, time.Now()); !errors.Is(err, ErrEmpty) {
			t.Fatalf("the leaving worker did not see an empty queue: %v", err)
		}
		if _, err := s.Submit(ctx, request); err != nil {
			t.Fatal(err)
		}
		serving, err := s.WorkerServing()
		if err != nil || !serving {
			t.Fatalf("the submission did not see the lock held: %v, %v", serving, err)
		}
		return lock.Close()
	}
}

// TestDrainRunsAJobSubmittedWhileTheWorkerLeaves interleaves the handoff:
// the worker sees the queue empty, a submission commits and sees the lock
// held, the worker lets go. Drain reads the ledger and runs the job.
func TestDrainRunsAJobSubmittedWhileTheWorkerLeaves(t *testing.T) {
	s, request := fixture(t)
	controller := gomock.NewController(t)
	probe := NewMockCapacityProbe(controller)
	probe.EXPECT().Read(gomock.Any(), s.root).Return(Capacity{Ready: true, GPUKnown: true, GPU: 30}, nil).AnyTimes()
	executor := NewMockExecutor(controller)
	executor.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(context.Context, Job, io.Writer) Result {
		return Result{State: Succeeded}
	}).Times(1)
	round := NewMockDrainRound(controller)
	gomock.InOrder(
		round.EXPECT().Run(gomock.Any()).DoAndReturn(leavingRound(t, s, request)),
		round.EXPECT().Run(gomock.Any()).DoAndReturn(dispatchRound{s, executor, probe}.Run),
	)
	if err := s.drain(t.Context(), round); err != nil {
		t.Fatal(err)
	}
	state, err := s.Status(t.Context())
	if err != nil || len(state.Jobs) != 1 || state.Jobs[0].State != Succeeded {
		t.Fatalf("%+v, %v", state.Jobs, err)
	}
}

// anti-test of TestDrainRunsAJobSubmittedWhileTheWorkerLeaves: the same
// round alone, as a worker that did not look again, leaves the job queued
// and the lock free, with no worker to run it.
func TestOneRoundLeavesTheLateJobQueuedForNobody(t *testing.T) {
	s, request := fixture(t)
	if err := leavingRound(t, s, request)(t.Context()); err != nil {
		t.Fatal(err)
	}
	state, err := s.Status(t.Context())
	if err != nil || len(state.Jobs) != 1 || state.Jobs[0].State != Queued {
		t.Fatalf("%+v, %v", state.Jobs, err)
	}
	if serving, err := s.WorkerServing(); err != nil || serving {
		t.Fatalf("a worker still serves: %v, %v", serving, err)
	}
}

// TestDrainStopsAtAPausedQueue: a queued job on a paused queue waits for
// resume, so Drain does not go round again.
func TestDrainStopsAtAPausedQueue(t *testing.T) {
	s, request := fixture(t)
	if _, err := s.Submit(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	if err := s.Pause(t.Context(), "test"); err != nil {
		t.Fatal(err)
	}
	round := NewMockDrainRound(gomock.NewController(t))
	round.EXPECT().Run(gomock.Any()).Return(nil).Times(1)
	if err := s.drain(t.Context(), round); err != nil {
		t.Fatal(err)
	}
}

// TestDrainGivesBackAnotherWorkersLock: when another worker holds the
// queue, Drain says so with ErrActive and runs nothing.
func TestDrainGivesBackAnotherWorkersLock(t *testing.T) {
	s, request := fixture(t)
	if _, err := s.Submit(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	lock, err := s.workerLock()
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	controller := gomock.NewController(t)
	err = s.Drain(t.Context(), NewMockExecutor(controller), NewMockCapacityProbe(controller))
	if !errors.Is(err, ErrActive) {
		t.Fatal(err)
	}
}
