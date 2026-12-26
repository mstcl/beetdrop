package handler

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/beetdrop/internal/store"
	"github.com/mstcl/beetdrop/internal/watcher"
	"github.com/mstcl/beetdrop/internal/worker"
	_ "modernc.org/sqlite"
)

func newTestContext(t *testing.T) (*echo.Echo, *App) {
	t.Helper()

	e := echo.New()
	e.Renderer = NewTemplate(os.DirFS("../.."))

	return e, &App{}
}

// synthLibrary creates a tiny beets-like database in a temporary directory
// and returns an open store over it.
func synthLibrary(t *testing.T) *store.Store {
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

	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("open synthetic library: %v", err)
	}

	t.Cleanup(func() { st.Close() })

	return st
}

func TestRejectedPartialListsQuarantine(t *testing.T) {
	e := echo.New()
	e.Renderer = NewTemplate(os.DirFS("../.."))

	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, watcher.RejectedDirName, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}

	a := &App{Watcher: watcher.New(dir, time.Hour), Worker: worker.New()}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/partials/rejected", nil)
	c := e.NewContext(req, w)

	if err := a.Rejected(c); err != nil {
		t.Fatalf("rejected: %v", err)
	}

	body := w.Body.String()

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}

	for _, want := range []string{"<details", "demo", "unreject", "files"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
}

func TestRejectedPartialEmpty(t *testing.T) {
	e := echo.New()
	e.Renderer = NewTemplate(os.DirFS("../.."))
	a := &App{Watcher: watcher.New(t.TempDir(), time.Hour), Worker: worker.New()}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/partials/rejected", nil)
	c := e.NewContext(req, w)

	if err := a.Rejected(c); err != nil {
		t.Fatalf("rejected: %v", err)
	}

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}

	if body := w.Body.String(); strings.Contains(body, "<details") {
		t.Errorf("empty quarantine should render nothing, got:\n%s", body)
	}
}

func TestLibraryWithoutDB(t *testing.T) {
	e, a := newTestContext(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/partials/library?q=puma", nil)
	c := e.NewContext(req, w)

	if err := a.Library(c); err != nil {
		t.Fatalf("library: %v", err)
	}

	body := w.Body.String()

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}

	if !strings.Contains(body, "db not provided") {
		t.Errorf("expected placeholder in body, got: %s", body)
	}

	if strings.Contains(body, "<table>") {
		t.Error("placeholder mode should not render the library table")
	}
}

func TestLibraryWithSyntheticDB(t *testing.T) {
	e := echo.New()
	e.Renderer = NewTemplate(os.DirFS("../.."))

	a := &App{Store: synthLibrary(t)}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/partials/library", nil)
	c := e.NewContext(req, w)

	if err := a.Library(c); err != nil {
		t.Fatalf("library: %v", err)
	}

	body := w.Body.String()

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}

	for _, want := range []string{"<table>", "Deafheaven", "Sunbather", "2013", "1 albums ⋅ 2 tracks"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
}
