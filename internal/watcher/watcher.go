// Package watcher polls the watch directory and reports the directories
// waiting in it.
package watcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// RejectedDirName is the quarantine directory inside the watch root.
const RejectedDirName = ".rejected"

var (
	// tempExts are partial download suffixes to ignore.
	tempExts = []string{".part", ".tmp", ".crdownload"}

	errInvalidName = errors.New("not a top-level directory name")
)

// Dir is a directory in the watch root or in the quarantine.
type Dir struct {
	Name    string
	Created time.Time
	Files   int
}

// Listing is a snapshot of the watch root contents.
type Listing struct {
	Dirs     []Dir
	Rejected []Dir
}

// Watcher polls the watch root on an interval and keeps the latest listing
// cached for the UI.
type Watcher struct {
	root  string
	every time.Duration

	mu  sync.Mutex
	cur Listing
}

// New creates a watcher for root and performs the initial scan.
func New(root string, every time.Duration) *Watcher {
	if every <= 0 {
		every = 30 * time.Second
	}

	w := &Watcher{root: filepath.Clean(root), every: every}
	w.Refresh()

	return w
}

// Start rescans the watch root on every tick until ctx is cancelled. It
// should run in its own goroutine.
func (w *Watcher) Start(ctx context.Context) {
	ticker := time.NewTicker(w.every)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.Refresh()
		}
	}
}

// Refresh rescans the watch root immediately.
func (w *Watcher) Refresh() {
	l := w.scan()

	w.mu.Lock()
	w.cur = l
	w.mu.Unlock()
}

// Listing returns the cached snapshot of the watch root.
func (w *Watcher) Listing() Listing {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.cur
}

func (w *Watcher) scan() Listing {
	l := Listing{Dirs: []Dir{}, Rejected: []Dir{}}

	entries, err := os.ReadDir(w.root)
	if err != nil {
		return l
	}

	for _, e := range entries {
		name := e.Name()

		if !e.IsDir() {
			continue
		}

		if name == RejectedDirName {
			l.Rejected = w.listDir(name)

			continue
		}

		if strings.HasPrefix(name, ".") || IsTempFile(name) {
			continue
		}

		l.Dirs = append(l.Dirs, Dir{
			Name:    name,
			Created: creationTime(filepath.Join(w.root, name)),
			Files:   countFiles(filepath.Join(w.root, name)),
		})
	}

	sort.Slice(l.Dirs, func(i, j int) bool {
		return l.Dirs[i].Name < l.Dirs[j].Name
	})

	sort.Slice(l.Rejected, func(i, j int) bool {
		return l.Rejected[i].Name < l.Rejected[j].Name
	})

	return l
}

func (w *Watcher) listDir(parent string) []Dir {
	entries, err := os.ReadDir(filepath.Join(w.root, parent))
	if err != nil {
		return nil
	}

	var out []Dir

	for _, e := range entries {
		name := e.Name()

		if !e.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}

		p := filepath.Join(w.root, parent, name)

		out = append(out, Dir{
			Name:    name,
			Created: creationTime(p),
			Files:   countFiles(p),
		})
	}

	return out
}

// countFiles recursively counts regular files under dir, skipping hidden
// entries and partial downloads.
func countFiles(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}

	n := 0

	for _, e := range entries {
		name := e.Name()

		if strings.HasPrefix(name, ".") || IsTempFile(name) {
			continue
		}

		if e.IsDir() {
			n += countFiles(filepath.Join(dir, name))
		} else {
			n++
		}
	}

	return n
}

// SafeJoin validates a user-submitted directory name against the watch root,
// refusing anything that is not a top-level directory inside it.
func SafeJoin(root, name string) (string, error) {
	root = filepath.Clean(root)
	name = strings.TrimSpace(name)

	if name == "" || name == "." || name == ".." ||
		strings.HasPrefix(name, ".") ||
		strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("%q: %w", name, errInvalidName)
	}

	p := filepath.Join(root, name)
	if !strings.HasPrefix(p, root+string(filepath.Separator)) {
		return "", fmt.Errorf("%q: %w", name, errInvalidName)
	}

	fi, err := os.Stat(p)
	if err != nil {
		return "", fmt.Errorf("stat %s: %w", p, err)
	}

	if !fi.IsDir() {
		return "", fmt.Errorf("%s: not a directory", p)
	}

	return p, nil
}

// IsTempFile reports whether name looks like a partially written file.
func IsTempFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))

	for _, e := range tempExts {
		if ext == e {
			return true
		}
	}

	return false
}
