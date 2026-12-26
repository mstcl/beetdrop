// Package worker runs beet import jobs one at a time behind a queue
package worker

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	// jobCap is the job channel buffer; it only needs to hold the single
	// pending job.
	jobCap = 2
	// ringLines is how many output lines the log ring buffer keeps.
	ringLines = 1000
	// beetTimeout bounds a single beet invocation.
	beetTimeout = 2 * time.Hour
)

// Mode is the kind of import job to run.
type Mode string

const (
	// ModeAuto runs first pass: beet import -q <folder>.
	ModeAuto Mode = "auto"
	// ModeMBID runs second pass: with an explicit musicbrainz id.
	ModeMBID Mode = "mbid"
	// ModeAsIs imports a folder without autotagging.
	ModeAsIs Mode = "asis"
)

// Job is a single beet import invocation.
type Job struct {
	Mode   Mode
	Folder string
	MBID   string
}

// String renders the beet arguments for display.
func (j Job) String() string {
	return fmt.Sprintf("beet %s", strings.Join(importArgs(j), " "))
}

// Status is the worker state.
type Status string

const (
	StatusIdle    Status = "idle"
	StatusQueued  Status = "queued"
	StatusRunning Status = "running"
)

// Snapshot is a point-in-time view of the worker for the UI.
type Snapshot struct {
	Status    Status
	Queued    int
	Job       *Job
	Log       []string
	LastError string
	Finished  time.Time
}

// Busy reports whether a job is queued or running.
func (s Snapshot) Busy() bool {
	return s.Status == StatusQueued || s.Status == StatusRunning
}

// ErrBusy is returned when a job is already queued or running.
var ErrBusy = errors.New("a job is already queued")

// Worker serialises beet executions behind a single goroutine.
type Worker struct {
	bin  string
	jobs chan Job
	log  *ring

	mu        sync.Mutex
	pending   bool
	status    Status
	job       *Job
	lastError string
	finished  time.Time
}

// New starts a worker consuming queued jobs.
func New() *Worker {
	return NewWithBin("beet")
}

// NewWithBin starts a worker running the given beet executable; mostly
// useful for tests.
func NewWithBin(bin string) *Worker {
	w := &Worker{
		bin:    bin,
		jobs:   make(chan Job, jobCap),
		log:    newRing(ringLines),
		status: StatusIdle,
	}

	go w.loop()

	return w
}

// Enqueue queues a job; it fails with ErrBusy when a job is already
// waiting to run. At most one job may be queued at a time.
func (w *Worker) Enqueue(j Job) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.pending {
		return ErrBusy
	}

	w.pending = true
	w.job = &j

	if w.status != StatusRunning {
		w.status = StatusQueued
	}

	// the buffer absorbs the single pending job; execution stays
	// single-flight because only this goroutine's loop consumes it
	w.jobs <- j

	return nil
}

// Snapshot returns the current worker state.
func (w *Worker) Snapshot() Snapshot {
	w.mu.Lock()
	defer w.mu.Unlock()

	return Snapshot{
		Status:    w.status,
		Queued:    len(w.jobs),
		Job:       w.job,
		Log:       w.log.Lines(),
		LastError: w.lastError,
		Finished:  w.finished,
	}
}

func (w *Worker) loop() {
	for j := range w.jobs {
		w.mu.Lock()
		w.pending = false
		w.status = StatusRunning
		w.job = &j
		w.mu.Unlock()

		w.run(j)
	}
}

func (w *Worker) run(j Job) {
	ctx, cancel := context.WithTimeout(context.Background(), beetTimeout)
	defer cancel()

	args := importArgs(j)
	w.log.Push(fmt.Sprintf("--- %s ---", j))

	cmd := exec.CommandContext(ctx, w.bin, args...)
	cmd.Stdout = w.log
	cmd.Stderr = w.log

	err := cmd.Run()
	if err != nil && ctx.Err() == context.DeadlineExceeded {
		err = fmt.Errorf("timed out after %s: %w", beetTimeout, err)
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	w.status = StatusIdle
	w.finished = time.Now()

	if err != nil {
		w.lastError = fmt.Sprintf("%s: %v", j, err)
	}
}

func importArgs(j Job) []string {
	switch j.Mode {
	case ModeMBID:
		return []string{"import", "-q", "--search-id", j.MBID, j.Folder}
	case ModeAsIs:
		return []string{"import", "-qA", j.Folder}
	default:
		return []string{"import", "-q", j.Folder}
	}
}
