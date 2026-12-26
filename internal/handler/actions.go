package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/beetdrop/internal/watcher"
	"github.com/mstcl/beetdrop/internal/worker"
)

// mbidPattern https://musicbrainz.org/doc/MusicBrainz_Identifier
var mbidPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

// Scan enqueues first pass (quiet import over the whole watch directory).
func (a *App) Scan(e echo.Context) error {
	j := worker.Job{Mode: worker.ModeAuto, Folder: a.WatchDir}

	if err := a.Worker.Enqueue(j); err != nil {
		return e.String(http.StatusConflict, "a job is already queued")
	}

	a.bumpWatch(e)

	return e.String(http.StatusAccepted, "queued "+j.String())
}

// Resolve enqueues a job for a single directory: plain import, with a
// musicbrainz id, or as-is.
func (a *App) Resolve(e echo.Context) error {
	folder := e.FormValue("folder")
	mode := e.FormValue("mode")
	mbid := strings.TrimSpace(e.FormValue("mbid"))

	path, err := watcher.SafeJoin(a.WatchDir, folder)
	if err != nil {
		return e.String(http.StatusBadRequest, "bad folder: "+err.Error())
	}

	var j worker.Job

	switch worker.Mode(mode) {
	case worker.ModeAuto:
		if mbid != "" {
			if !validMBID(mbid) {
				return e.String(
					http.StatusBadRequest,
					"a valid 36 character musicbrainz id (uuid) is required for mbid mode",
				)
			}

			j = worker.Job{Mode: worker.ModeMBID, Folder: path, MBID: mbid}
		} else {
			j = worker.Job{Mode: worker.ModeAuto, Folder: path}
		}
	case worker.ModeAsIs:
		j = worker.Job{Mode: worker.ModeAsIs, Folder: path}
	default:
		return e.String(http.StatusBadRequest, fmt.Sprintf("unknown mode %q", mode))
	}

	if err := a.Worker.Enqueue(j); err != nil {
		return e.String(http.StatusConflict, "a job is already queued")
	}

	a.bumpWatch(e)

	return e.String(http.StatusAccepted, "queued "+j.String())
}

// validMBID reports whether s is a non-empty, canonical 36 character uuid
// as documented at https://musicbrainz.org/doc/MusicBrainz_Identifier.
func validMBID(s string) bool {
	return mbidPattern.MatchString(s)
}

// Reject quarantines a stuck folder under /watch/.rejected.
func (a *App) Reject(e echo.Context) error {
	folder := e.FormValue("folder")

	path, err := watcher.SafeJoin(a.WatchDir, folder)
	if err != nil {
		return e.String(http.StatusBadRequest, "bad folder: "+err.Error())
	}

	dst := filepath.Join(a.WatchDir, watcher.RejectedDirName, folder)

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return e.String(http.StatusInternalServerError, "mkdir .rejected: "+err.Error())
	}

	if err := os.Rename(path, dst); err != nil {
		return e.String(http.StatusInternalServerError, "reject "+folder+": "+err.Error())
	}

	a.bumpWatch(e)

	return e.String(http.StatusOK, "moved "+folder+" to "+watcher.RejectedDirName)
}

// Unreject moves a quarantined folder from /watch/.rejected back to the
// watch root.
func (a *App) Unreject(e echo.Context) error {
	folder := e.FormValue("folder")

	path, err := watcher.SafeJoin(
		filepath.Join(a.WatchDir, watcher.RejectedDirName), folder,
	)
	if err != nil {
		return e.String(http.StatusBadRequest, "bad folder: "+err.Error())
	}

	if err := os.Rename(path, filepath.Join(a.WatchDir, folder)); err != nil {
		return e.String(http.StatusInternalServerError, "unreject "+folder+": "+err.Error())
	}

	a.bumpWatch(e)

	return e.String(http.StatusOK, "moved "+folder+" out of "+watcher.RejectedDirName)
}

// bumpWatch rescans the watch root immediately and asks the client to swap
// in a fresh watch list.
func (a *App) bumpWatch(e echo.Context) {
	a.Watcher.Refresh()
	e.Response().Header().Set("HX-Trigger", "refreshWatch")
}
