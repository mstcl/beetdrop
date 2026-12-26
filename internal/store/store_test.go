package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// synthLibrary creates a tiny beets-like database in a temporary directory
// and returns its path.
func synthLibrary(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "library.db")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ddl := `
create table albums (
    id integer primary key,
    added real not null default 0.0,
    album text not null default '',
    albumartist text not null default '',
    year integer not null default 0,
    mb_albumid text not null default ''
);
create table items (
    id integer primary key,
    album_id integer not null default 0
);
insert into albums (id, added, album, albumartist, year, mb_albumid)
values (1, 1766000000.0, 'Sunbather', 'Deafheaven', 2013, 'abc-123');
insert into items (id, album_id) values (1, 1), (2, 1);
`
	if _, err := db.Exec(ddl); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestOpenMissingDatabase(t *testing.T) {
	_, err := Open(t.TempDir() + "/library.db")
	if err == nil {
		t.Fatal("expected an error for a missing database")
	}

	if !strings.Contains(err.Error(), "no such file or directory") {
		t.Errorf("error should mention the missing file, got: %v", err)
	}
}

func TestOpenSyntheticDatabase(t *testing.T) {
	s, err := Open(synthLibrary(t))
	if err != nil {
		t.Fatalf("open synthetic database: %v", err)
	}

	defer s.Close()

	albums, err := s.Queries.CountAlbums(context.Background())
	if err != nil {
		t.Fatalf("count albums: %v", err)
	}

	if albums != 1 {
		t.Errorf("albums = %d, want 1", albums)
	}
}
