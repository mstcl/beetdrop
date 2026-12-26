package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/beetdrop/internal/watcher"
	"github.com/mstcl/beetdrop/internal/worker"
)

func newActionApp(t *testing.T) *App {
	t.Helper()

	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}

	return &App{
		Worker:   worker.New(),
		Watcher:  watcher.New(dir, time.Hour),
		WatchDir: dir,
	}
}

func postResolve(t *testing.T, a *App, form url.Values) *httptest.ResponseRecorder {
	t.Helper()

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/import/resolve", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c := e.NewContext(req, httptest.NewRecorder())

	if err := a.Resolve(c); err != nil {
		t.Fatalf("resolve: %v", err)
	}

	return c.Response().Writer.(*httptest.ResponseRecorder)
}

func postUnreject(t *testing.T, a *App, form url.Values) *httptest.ResponseRecorder {
	t.Helper()

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/watch/unreject", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c := e.NewContext(req, httptest.NewRecorder())

	if err := a.Unreject(c); err != nil {
		t.Fatalf("unreject: %v", err)
	}

	return c.Response().Writer.(*httptest.ResponseRecorder)
}

func TestResolveAutoImportsSingleFolder(t *testing.T) {
	a := newActionApp(t)

	w := postResolve(t, a, url.Values{"folder": {"demo"}, "mode": {"auto"}})

	if w.Code != http.StatusAccepted {
		t.Errorf("status = %d, want %d", w.Code, http.StatusAccepted)
	}

	if !strings.Contains(w.Body.String(), "import -q") {
		t.Errorf("expected quiet import in body, got: %s", w.Body.String())
	}
}

func TestResolveAsIs(t *testing.T) {
	a := newActionApp(t)

	w := postResolve(t, a, url.Values{"folder": {"demo"}, "mode": {"asis"}})

	if w.Code != http.StatusAccepted {
		t.Errorf("status = %d, want %d", w.Code, http.StatusAccepted)
	}
}

func TestResolveImportUsesMBIDWhenProvided(t *testing.T) {
	a := newActionApp(t)

	mbid := "1b52af72-56e7-4a03-b6d1-1e3a4f6e2f5a"
	w := postResolve(t, a, url.Values{"folder": {"demo"}, "mode": {"auto"}, "mbid": {mbid}})

	if w.Code != http.StatusAccepted {
		t.Errorf("status = %d, want %d: %s", w.Code, http.StatusAccepted, w.Body.String())
	}

	if !strings.Contains(w.Body.String(), "search-id "+mbid) {
		t.Errorf("expected search id in body, got: %s", w.Body.String())
	}
}

func TestResolveImportIgnoresEmptyMBID(t *testing.T) {
	a := newActionApp(t)

	w := postResolve(t, a, url.Values{"folder": {"demo"}, "mode": {"auto"}, "mbid": {"   "}})

	if w.Code != http.StatusAccepted {
		t.Errorf("status = %d, want %d: %s", w.Code, http.StatusAccepted, w.Body.String())
	}

	if strings.Contains(w.Body.String(), "search-id") {
		t.Errorf("empty mbid must not trigger search-id, got: %s", w.Body.String())
	}
}

func TestResolveMBIDInvalid(t *testing.T) {
	for _, mbid := range []string{
		"not-a-uuid",
		"1b52af7256e74a03b6d11e3a4f6e2f5a",
		"1b52af72-56e7-4a03-b6d1-1e3a4f6e2f5",
		"1b52af72-56e7-4a03-b6d1-1e3a4f6e2f5aa",
		"1b52af72-56e7-4a03-b6d1-1e3a4f6e2f5g",
		"1b52af72_56e7_4a03_b6d1_1e3a4f6e2f5a",
	} {
		a := newActionApp(t)

		w := postResolve(t, a, url.Values{"folder": {"demo"}, "mode": {"auto"}, "mbid": {mbid}})

		if w.Code != http.StatusBadRequest {
			t.Errorf("mbid %q: status = %d, want %d", mbid, w.Code, http.StatusBadRequest)
		}
	}
}

func TestResolveUnknownMode(t *testing.T) {
	a := newActionApp(t)

	w := postResolve(t, a, url.Values{"folder": {"demo"}, "mode": {"nope"}})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUnrejectMovesFolderBack(t *testing.T) {
	a := newActionApp(t)

	if err := os.RemoveAll(filepath.Join(a.WatchDir, "demo")); err != nil {
		t.Fatal(err)
	}

	rejected := filepath.Join(a.WatchDir, watcher.RejectedDirName, "demo")

	if err := os.MkdirAll(rejected, 0o755); err != nil {
		t.Fatal(err)
	}

	w := postUnreject(t, a, url.Values{"folder": {"demo"}})

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d: %s", w.Code, http.StatusOK, w.Body.String())
	}

	if _, err := os.Stat(filepath.Join(a.WatchDir, "demo")); err != nil {
		t.Errorf("folder not restored to watch root: %v", err)
	}

	if _, err := os.Stat(rejected); !os.IsNotExist(err) {
		t.Errorf("folder still in .rejected: %v", err)
	}
}

func TestUnrejectInvalidFolder(t *testing.T) {
	a := newActionApp(t)

	for _, name := range []string{"", ".", "..", "a/b", ".hidden", "../demo"} {
		w := postUnreject(t, a, url.Values{"folder": {name}})

		if w.Code != http.StatusBadRequest {
			t.Errorf("folder %q: status = %d, want %d", name, w.Code, http.StatusBadRequest)
		}
	}
}

func TestValidateMBIDFragment(t *testing.T) {
	e := echo.New()
	e.Renderer = NewTemplate(os.DirFS("../.."))
	a := newActionApp(t)

	post := func(mbid string) string {
		req := httptest.NewRequest(http.MethodPost, "/partials/mbid", strings.NewReader(url.Values{"mbid": {mbid}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		if err := a.ValidateMBID(e.NewContext(req, w)); err != nil {
			t.Fatalf("validate: %v", err)
		}
		return w.Body.String()
	}

	if out := post("1b52af72-56e7-4a03-b6d1-1e3a4f6e2f5a"); !strings.Contains(out, `class="mbid-field valid"`) || !strings.Contains(out, "✓") {
		t.Errorf("valid mbid fragment wrong:\n%s", out)
	}

	if out := post("nope"); !strings.Contains(out, `class="mbid-field error"`) || !strings.Contains(out, "error-message") {
		t.Errorf("invalid mbid fragment wrong:\n%s", out)
	}

	if out := post(""); strings.Contains(out, `class="mbid-field valid"`) || strings.Contains(out, `class="mbid-field error"`) {
		t.Errorf("empty mbid should have no state:\n%s", out)
	}
}
