package worker

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestImportArgs(t *testing.T) {
	cases := []struct {
		job  Job
		want []string
	}{
		{Job{Mode: ModeAuto, Folder: "/watch"}, []string{"import", "-q", "/watch"}},
		{Job{Mode: ModeAsIs, Folder: "/watch/foo"}, []string{"import", "-qA", "/watch/foo"}},
		{
			Job{Mode: ModeMBID, Folder: "/watch/foo", MBID: "abc"},
			[]string{"import", "-q", "--search-id", "abc", "/watch/foo"},
		},
	}

	for _, c := range cases {
		if got := importArgs(c.job); !reflect.DeepEqual(got, c.want) {
			t.Errorf("importArgs(%v) = %v, want %v", c.job, got, c.want)
		}
	}
}

func TestRing(t *testing.T) {
	r := newRing(3)

	for _, line := range []string{"a", "b", "c", "d", "e"} {
		r.Write([]byte(line + "\n"))
	}

	got := r.Lines()
	want := []string{"c", "d", "e"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Lines() = %v, want %v", got, want)
	}

	// partial line is exposed but not yet committed
	r.Write([]byte("par"))

	got = r.Lines()
	if !reflect.DeepEqual(got, []string{"c", "d", "e", "par"}) {
		t.Errorf("Lines() with partial = %v", got)
	}

	// completing the partial keeps the ring bounded
	r.Write([]byte("tial\n"))

	if got := r.Lines(); !reflect.DeepEqual(got, []string{"d", "e", "partial"}) {
		t.Errorf("Lines() after complete = %v", got)
	}
}

func TestWorkerRun(t *testing.T) {
	dir := t.TempDir()

	fake := filepath.Join(dir, "beet")
	script := "#!/bin/sh\necho out-$1\necho err-$2 >&2\nexit 0\n"

	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	w := NewWithBin(fake)

	if err := w.Enqueue(Job{Mode: ModeAsIs, Folder: "/watch/x"}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		if w.Snapshot().Status == StatusIdle {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("worker never went idle")
		}

		time.Sleep(20 * time.Millisecond)
	}

	snap := w.Snapshot()

	joined := strings.Join(snap.Log, "\n")
	for _, want := range []string{"out-", "err-", "--- beet"} {
		if !strings.Contains(joined, want) {
			t.Errorf("log missing %q: %q", want, joined)
		}
	}

	if snap.LastError != "" {
		t.Errorf("unexpected last error: %q", snap.LastError)
	}
}

func TestWorkerFailureCaptured(t *testing.T) {
	dir := t.TempDir()

	fake := filepath.Join(dir, "beet")

	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	w := NewWithBin(fake)

	if err := w.Enqueue(Job{Mode: ModeAuto, Folder: "/watch"}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for w.Snapshot().Status != StatusIdle {
		if time.Now().After(deadline) {
			t.Fatal("worker never went idle")
		}

		time.Sleep(20 * time.Millisecond)
	}

	snap := w.Snapshot()
	if snap.LastError == "" {
		t.Error("expected last error to be set")
	}

	if !strings.Contains(snap.LastError, "exit status 3") {
		t.Errorf("last error = %q", snap.LastError)
	}
}

func TestEnqueueBusy(t *testing.T) {
	dir := t.TempDir()

	started := filepath.Join(dir, "started")
	release := filepath.Join(dir, "release")

	fake := filepath.Join(dir, "beet")
	script := "#!/bin/sh\ntouch " + started + "\n" +
		"while [ ! -f " + release + " ]; do sleep 0.02; done\nexit 0\n"

	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	w := NewWithBin(fake)

	if err := w.Enqueue(Job{Mode: ModeAuto, Folder: "/watch"}); err != nil {
		t.Fatalf("first enqueue: %v", err)
	}

	// wait until the worker picked the job up and is running it
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("worker never started the job")
		}

		time.Sleep(20 * time.Millisecond)
	}

	// one job may wait behind the running one
	if err := w.Enqueue(Job{Mode: ModeAuto, Folder: "/watch"}); err != nil {
		t.Fatalf("second enqueue: %v", err)
	}

	// but no more
	if err := w.Enqueue(Job{Mode: ModeAuto, Folder: "/watch"}); !errors.Is(err, ErrBusy) {
		t.Errorf("third enqueue = %v, want ErrBusy", err)
	}

	// let everything finish
	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	deadline = time.Now().Add(5 * time.Second)
	for w.Snapshot().Status != StatusIdle {
		if time.Now().After(deadline) {
			t.Fatal("worker never went idle")
		}

		time.Sleep(20 * time.Millisecond)
	}
}
