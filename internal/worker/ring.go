package worker

import (
	"strings"
	"sync"
)

// ring is a fixed-capacity FIFO of log lines with a partially received
// trailing line, safe for concurrent writes from beet's stdout and stderr.
type ring struct {
	mu      sync.Mutex
	max     int
	buf     []string
	start   int
	count   int
	partial string
}

func newRing(max int) *ring {
	return &ring{max: max, buf: make([]string, max)}
}

// Write implements io.Writer, splitting input on newlines.
func (r *ring) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.partial += string(p)

	for {
		i := strings.IndexByte(r.partial, '\n')
		if i < 0 {
			break
		}

		r.push(strings.TrimRight(r.partial[:i], "\r"))
		r.partial = r.partial[i+1:]
	}

	return len(p), nil
}

// Lines returns a copy of the buffered lines, oldest first, plus the
// trailing partial line if one is pending.
func (r *ring) Lines() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]string, 0, r.count+1)

	for i := range r.count {
		out = append(out, r.buf[(r.start+i)%r.max])
	}

	if r.partial != "" {
		out = append(out, r.partial)
	}

	return out
}

// Push appends a single complete line.
func (r *ring) Push(line string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.push(line)
}

func (r *ring) push(line string) {
	if r.count == r.max {
		r.buf[r.start] = line
		r.start = (r.start + 1) % r.max

		return
	}

	r.buf[(r.start+r.count)%r.max] = line
	r.count++
}
