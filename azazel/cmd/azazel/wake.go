package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// WorkerStarter starts a worker for a queue.
type WorkerStarter interface {
	// Start starts a worker for the queue at root and gives its process
	// id.
	Start(root string) (int, error)
}

// WorkerLock says whether a worker holds a queue; queue.Store is one.
type WorkerLock interface {
	// WorkerServing reports whether a worker holds the queue's lock.
	WorkerServing() (bool, error)
}

// waker starts a worker after a submission when none holds the queue,
// and says so on notices.
type waker struct {
	// start starts the worker; tests give a generated mock.
	start WorkerStarter
	// notices is where the started worker's process id is said.
	notices io.Writer
}

// wake is the waker submit uses: a detached worker, said on stderr.
var wake = waker{start: detachedStarter{}, notices: os.Stderr}

// workerLog is the file in the queue a started worker writes to.
const workerLog = "worker.log"

// ensure starts a worker for the queue at root unless one holds lock. A
// worker that loses a race for the lock exits quietly, so two submissions
// that both start one leave one worker.
func (w waker) ensure(lock WorkerLock, root string) error {
	serving, err := lock.WorkerServing()
	if err != nil || serving {
		return err
	}
	pid, err := w.start.Start(root)
	if err != nil {
		return fmt.Errorf("submitted, but no worker could be started: %w", err)
	}
	_, err = fmt.Fprintf(w.notices, "azazel: no worker held %s; started one, "+
		"pid %d, writing to %s\n", root, pid, filepath.Join(root, workerLog))
	return err
}

// detachedStarter starts workers that outlive the submission.
type detachedStarter struct{}

// Start runs this executable's work verb for root in a new session,
// reading nothing and appending to the queue's worker log, which is
// private as the queue's files must be. It does not wait for it.
func (detachedStarter) Start(root string) (int, error) {
	executable, err := os.Executable()
	if err != nil {
		return 0, err
	}
	log, err := os.OpenFile(filepath.Join(root, workerLog),
		os.O_WRONLY|os.O_APPEND|os.O_CREATE|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return 0, err
	}
	defer log.Close()
	input, err := os.Open(os.DevNull)
	if err != nil {
		return 0, err
	}
	defer input.Close()
	worker := exec.Command(executable, "work", "--queue", root)
	worker.Stdin, worker.Stdout, worker.Stderr = input, log, log
	worker.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := worker.Start(); err != nil {
		return 0, err
	}
	pid := worker.Process.Pid
	return pid, worker.Process.Release()
}
