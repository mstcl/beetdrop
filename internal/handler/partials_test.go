package handler

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/beetdrop/internal/store"
)

func newTestContext(t *testing.T) (echo.Echo, *App) {
	t.Helper()

	e := echo.New()
	e.Renderer = NewTemplate(os.DirFS("../.."))

	return *e, &App{}
}

// openTestStore opens the repo's sample database if it exists.
func openTestStore() (*store.Store, error) {
	if _, err := os.Stat("../../.junk/beets.db"); err != nil {
		return nil, err
	}

	return store.Open("../../.junk/beets.db")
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

func TestLibraryWithDB(t *testing.T) {
	e := echo.New()
	e.Renderer = NewTemplate(os.DirFS("../.."))

	st, err := openTestStore()
	if err != nil {
		t.Skipf("no local beets database: %v", err)
	}

	defer st.Close()

	a := &App{Store: st}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/partials/library", nil)
	c := e.NewContext(req, w)

	if err := a.Library(c); err != nil {
		t.Fatalf("library: %v", err)
	}

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}

	if !strings.Contains(w.Body.String(), "<table>") {
		t.Errorf("expected library table, got: %s", w.Body.String())
	}
}
