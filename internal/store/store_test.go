package store

import (
	"strings"
	"testing"
)

func TestOpenMissingDatabase(t *testing.T) {
	_, err := Open(t.TempDir() + "/library.db")
	if err == nil {
		t.Fatal("expected an error for a missing database")
	}

	if !strings.Contains(err.Error(), "no such file or directory") {
		t.Errorf("error should mention the missing file, got: %v", err)
	}
}

func TestOpenRealDatabase(t *testing.T) {
	// A valid sqlite file must open cleanly; an empty/non-sqlite file
	// should fail at ping with a clear error.
	s, err := Open("../../.junk/beets.db")
	if err != nil {
		t.Fatalf("open real database: %v", err)
	}

	defer s.Close()

	if s.Conn == nil || s.Queries == nil {
		t.Error("store not fully initialised")
	}
}
