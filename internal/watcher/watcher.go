// Package watcher tracks incoming directories
package watcher

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// RejectedDirName is the quarantine directory inside the watch root.
const RejectedDirName = ".rejected"

var (
	// tempExts are partial download suffixes to ignore.
	tempExts = []string{".part", ".tmp", ".crdownload"}

	errInvalidName = errors.New("not a top-level directory name")
)

// Watcher debounces filesystem activity in the watch root.
type Watcher struct {
	root     string
	debounce time.Duration
	onReady  func(dir string)
	fsw      *fsnotify.Watcher

	mu     sync.Mutex
	timers map[string]*time.Timer
}

// New creates a watcher for root; onReady is called with the absolute path
// of each directory after it has been quiet for the debounce duration.
func New(root string, debounce time.Duration, onReady func(dir string)) (*Watcher, error) {
	root = filepath.Clean(root)

	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create watcher: %w", err)
	}

	if err := fsw.Add(root); err != nil {
		fsw.Close()

		return nil, fmt.Errorf("watch %s: %w", root, err)
	}

	if debounce <= 0 {
		debounce = 5 * time.Second
	}

	return &Watcher{
		root:     root,
		debounce: debounce,
		onReady:  onReady,
		fsw:      fsw,
		timers:   make(map[string]*time.Timer),
	}, nil
}

// Start consumes events until ctx is cancelled. It should run in its own
// goroutine.
func (w *Watcher) Start(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-w.fsw.Events:
			if !ok {
				return
			}

			w.handle(ev)
		case err, ok := <-w.fsw.Errors:
			if !ok {
				return
			}

			log.Printf("watcher: %v", err)
		}
	}
}

// Close stops the watcher and cancels pending debounces.
func (w *Watcher) Close() error {
	w.mu.Lock()
	for _, t := range w.timers {
		t.Stop()
	}

	w.timers = make(map[string]*time.Timer)
	w.mu.Unlock()

	return w.fsw.Close()
}

// Listing is a snapshot of the watch root contents.
type Listing struct {
	Dirs     []string
	Rejected []string
}

// List returns the top-level directories waiting in the watch root and the
// directories quarantined under .rejected.
func (w *Watcher) List() Listing {
	l := Listing{Dirs: []string{}, Rejected: []string{}}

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

		l.Dirs = append(l.Dirs, name)
	}

	sort.Strings(l.Dirs)
	sort.Strings(l.Rejected)

	return l
}

func (w *Watcher) listDir(name string) []string {
	entries, err := os.ReadDir(filepath.Join(w.root, name))
	if err != nil {
		return nil
	}

	var out []string

	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			out = append(out, e.Name())
		}
	}

	return out
}

func (w *Watcher) handle(ev fsnotify.Event) {
	rel, err := filepath.Rel(w.root, ev.Name)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return
	}

	if strings.HasPrefix(rel, ".") || IsTempFile(rel) {
		return
	}

	fi, err := os.Stat(ev.Name)
	if err != nil || !fi.IsDir() {
		return
	}

	switch {
	case ev.Has(fsnotify.Create), ev.Has(fsnotify.Write):
		w.touch(rel)
	case ev.Has(fsnotify.Remove), ev.Has(fsnotify.Rename):
		w.cancel(rel)
	}
}

// touch (re)starts the debounce timer for a directory.
func (w *Watcher) touch(rel string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if t, ok := w.timers[rel]; ok {
		t.Reset(w.debounce)

		return
	}

	w.timers[rel] = time.AfterFunc(w.debounce, func() {
		w.mu.Lock()
		delete(w.timers, rel)
		w.mu.Unlock()

		if w.onReady != nil {
			w.onReady(filepath.Join(w.root, rel))
		}
	})
}

func (w *Watcher) cancel(rel string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if t, ok := w.timers[rel]; ok {
		t.Stop()
		delete(w.timers, rel)
	}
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
