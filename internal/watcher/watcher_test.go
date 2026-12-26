package watcher

import (
	"context"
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

func TestListing(t *testing.T) {
	root := t.TempDir()

	for _, dir := range []string{"album-a", "album-b", ".rejected", ".hidden", "skip.part"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.MkdirAll(filepath.Join(root, ".rejected", "bad-album"), 0o755); err != nil {
		t.Fatal(err)
	}

	l := New(root, time.Minute).Listing()

	if len(l.Dirs) != 2 || l.Dirs[0].Name != "album-a" || l.Dirs[1].Name != "album-b" {
		t.Fatalf("Dirs = %v", l.Dirs)
	}

	for _, d := range l.Dirs {
		if d.Created.IsZero() {
			t.Errorf("directory %q has no creation time", d.Name)
		}
	}

	if len(l.Rejected) != 1 || l.Rejected[0].Name != "bad-album" {
		t.Errorf("Rejected = %v", l.Rejected)
	}
}

func TestPollPicksUpNewDirectories(t *testing.T) {
	root := t.TempDir()

	w := New(root, 30*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go w.Start(ctx)

	dir := filepath.Join(root, "brand-new")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		l := w.Listing()

		found := false
		for _, d := range l.Dirs {
			if d.Name == "brand-new" {
				found = true
			}
		}

		if found {
			return
		}

		if time.Now().After(deadline) {
			t.Fatal("poller never picked up the new directory")
		}

		time.Sleep(20 * time.Millisecond)
	}
}

func TestRefreshForcesRescan(t *testing.T) {
	root := t.TempDir()

	w := New(root, time.Hour) // effectively never ticks

	if err := os.MkdirAll(filepath.Join(root, "late"), 0o755); err != nil {
		t.Fatal(err)
	}

	if len(w.Listing().Dirs) != 0 {
		t.Fatal("listing should be empty before refresh")
	}

	w.Refresh()

	l := w.Listing()
	if len(l.Dirs) != 1 || l.Dirs[0].Name != "late" {
		t.Errorf("Dirs = %v", l.Dirs)
	}
}
