package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/beetdrop/internal/watcher"
	"github.com/mstcl/beetdrop/internal/worker"
)

// albumView is a row in the library table.
type albumView struct {
	Artist string
	Album  string
	Year   int64
	Added  string
	MBID   string
}

type libraryData struct {
	NoDB        bool
	CountAlbums int64
	CountItems  int64
	Query       string
	Albums      []albumView
}

type watchData struct {
	Listing  watcher.Listing
	Snapshot worker.Snapshot
}

// mbidField represents the musicbrainz id input fragment
type mbidField struct {
	MBID    string
	Status  string // "valid" / "error" / "empty"
	Message string
}

// Watch renders the watch directory list with per-directory resolve actions.
// ?refresh=1 forces an immediate rescan; otherwise the watcher's cached
// listing (polled every -poll interval) is served.
func (a *App) Watch(e echo.Context) error {
	if e.QueryParam("refresh") != "" {
		a.Watcher.Refresh()
	}

	d := watchData{
		Listing:  a.Watcher.Listing(),
		Snapshot: a.Worker.Snapshot(),
	}

	if err := e.Render(http.StatusOK, "watch", d); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "render watch: "+err.Error())
	}

	return nil
}

// Rejected renders the collapsible list of quarantined directories with
// per-directory unreject actions.
func (a *App) Rejected(e echo.Context) error {
	d := watchData{
		Listing:  a.Watcher.Listing(),
		Snapshot: a.Worker.Snapshot(),
	}

	if err := e.Render(http.StatusOK, "rejected", d); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "render rejected: "+err.Error())
	}

	return nil
}

// Library renders recent imports, or search results when ?q= is present.
// Without a database (-db unset) it shows a placeholder instead.
func (a *App) Library(e echo.Context) error {
	var d libraryData

	if a.Store == nil {
		d.NoDB = true

		if err := e.Render(http.StatusOK, "library", d); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "render library: "+err.Error())
		}

		return nil
	}

	ctx := e.Request().Context()

	counts, err := a.Store.Queries.CountAlbums(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "count albums: "+err.Error())
	}

	d.CountAlbums = counts

	items, err := a.Store.Queries.CountItems(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "count items: "+err.Error())
	}

	d.CountItems = items

	q := strings.TrimSpace(e.QueryParam("q"))
	d.Query = q
	d.Albums = []albumView{}

	if q == "" {
		rows, err := a.Store.Queries.ListRecentAlbums(ctx, 20)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "list albums: "+err.Error())
		}

		for _, r := range rows {
			d.Albums = append(d.Albums, albumView{
				Artist: r.Albumartist,
				Album:  r.Album,
				Year:   r.Year,
				Added:  fmtAdded(r.Added),
				MBID:   r.MbAlbumid,
			})
		}
	} else {
		rows, err := a.Store.Queries.SearchAlbums(ctx, q)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "search albums: "+err.Error())
		}

		for _, r := range rows {
			d.Albums = append(d.Albums, albumView{
				Artist: r.Albumartist,
				Album:  r.Album,
				Year:   r.Year,
				Added:  fmtAdded(r.Added),
				MBID:   r.MbAlbumid,
			})
		}
	}

	if err := e.Render(http.StatusOK, "library", d); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "render library: "+err.Error())
	}

	return nil
}

// ValidateMBID renders the mbid input fragment with inline validation state.
func (a *App) ValidateMBID(e echo.Context) error {
	mbid := strings.TrimSpace(e.FormValue("mbid"))

	d := mbidField{MBID: mbid}

	switch {
	case mbid == "":
	case validMBID(mbid):
		d.Status = "valid"
	default:
		d.Status = "error"
		d.Message = "invalid mbid"
	}

	if err := e.Render(http.StatusOK, "mbidfield", d); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "render mbidfield: "+err.Error())
	}

	return nil
}

// Logs renders the live tail of the current/last beet job.
func (a *App) Logs(e echo.Context) error {
	if err := e.Render(http.StatusOK, "logs", a.Worker.Snapshot()); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "render logs: "+err.Error())
	}

	return nil
}

// fmtAdded renders a beets unix timestamp in human-readable format.
func fmtAdded(f float64) string {
	if f <= 0 {
		return ""
	}

	return time.Unix(int64(f), 0).UTC().Format("2006-01-02")
}

// fmtCreated renders a watch directory's creation time in human-readable format.
func fmtCreated(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.Format("2006-01-02")
}
