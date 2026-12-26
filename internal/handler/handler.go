// Package handler defines available routes.
package handler

import (
	"html/template"
	"io"
	"io/fs"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/beetdrop/internal/store"
	"github.com/mstcl/beetdrop/internal/watcher"
	"github.com/mstcl/beetdrop/internal/worker"
)

// Template adapts html/template to echo's Renderer interface.
type Template struct {
	*template.Template
}

// Render implements echo.Renderer.
func (t Template) Render(w io.Writer, name string, data any, _ echo.Context) error {
	return t.ExecuteTemplate(w, name, data)
}

// NewTemplate parses the embedded templates with the shared func map.
func NewTemplate(fsys fs.FS) *Template {
	return &Template{
		Template: template.Must(
			template.New("").Funcs(template.FuncMap{
				"fmtAdded":   fmtAdded,
				"fmtCreated": fmtCreated,
				"gitVersion": GitVersion,
				"mbidInit":   func(mbid string) mbidField { return mbidField{MBID: mbid} },
			}).ParseFS(fsys, "web/templates/*.tmpl"),
		),
	}
}

// App holds the shared state all handlers need.
type App struct {
	Store    *store.Store
	Worker   *worker.Worker
	Watcher  *watcher.Watcher
	WatchDir string
}

// Index renders the full page; partials load themselves over HTMX.
func (a *App) Index(e echo.Context) error {
	if err := e.Render(http.StatusOK, "index", nil); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "render index: "+err.Error())
	}

	return nil
}
