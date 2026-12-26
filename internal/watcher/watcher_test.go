package watcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSafeJoin(t *testing.T) {
	root := t.TempDir()

	if err := os.MkdirAll(filepath.Join(root, "album"), 0o755); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		wantErr bool
	}{
		{"album", false},
		{" album ", false},
		{"", true},
		{".", true},
		{"..", true},
		{".hidden", true},
		{"nested/path", true},
		{`back\slash`, true},
	}

	for _, c := range cases {
		_, err := SafeJoin(root, c.name)
		if (err != nil) != c.wantErr {
			t.Errorf("SafeJoin(%q) err = %v, wantErr %v", c.name, err, c.wantErr)
		}
	}

	p, err := SafeJoin(root, "album")
	if err != nil {
		t.Fatal(err)
	}

	if p != filepath.Join(root, "album") {
		t.Errorf("SafeJoin = %q", p)
	}

	// traversal attempts never escape the root
	if _, err := SafeJoin(root, "..%2f.."); err == nil {
		t.Error("encoded traversal unexpectedly allowed")
	}
}

func TestIsTempFile(t *testing.T) {
	cases := map[string]bool{
		"album.part":       true,
		"album.tmp":        true,
		"album.crdownload": true,
		"album.PART":       true,
		"album.mp3":        false,
		"album":            false,
	}

	for name, want := range cases {
		if got := IsTempFile(name); got != want {
			t.Errorf("IsTempFile(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestList(t *testing.T) {
	root := t.TempDir()

	for _, dir := range []string{"album-a", "album-b", ".rejected", ".hidden", "skip.part"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.MkdirAll(filepath.Join(root, ".rejected", "bad-album"), 0o755); err != nil {
		t.Fatal(err)
	}

	w := &Watcher{root: root}
	l := w.List()

	if len(l.Dirs) != 2 || l.Dirs[0] != "album-a" || l.Dirs[1] != "album-b" {
		t.Errorf("Dirs = %v", l.Dirs)
	}

	if len(l.Rejected) != 1 || l.Rejected[0] != "bad-album" {
		t.Errorf("Rejected = %v", l.Rejected)
	}
}

func TestDebounce(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "album")

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	ready := make(chan string, 1)

	w, err := New(root, 30*time.Millisecond, func(d string) { ready <- d })
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	w.touch("album")

	select {
	case got := <-ready:
		if got != dir {
			t.Errorf("onReady got %q, want %q", got, dir)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("onReady never fired")
	}
}
