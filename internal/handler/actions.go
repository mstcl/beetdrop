package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/beetdrop/internal/watcher"
	"github.com/mstcl/beetdrop/internal/worker"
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

// Resolve enqueues second pass for a single directory, either with a musicbrainz id
// or as-is.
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
	case worker.ModeAsIs:
		j = worker.Job{Mode: worker.ModeAsIs, Folder: path}
	case worker.ModeMBID:
		if mbid == "" {
			return e.String(http.StatusBadRequest, "a musicbrainz id is required for mbid mode")
		}

		j = worker.Job{Mode: worker.ModeMBID, Folder: path, MBID: mbid}
	default:
		return e.String(http.StatusBadRequest, fmt.Sprintf("unknown mode %q", mode))
	}

	if err := a.Worker.Enqueue(j); err != nil {
		return e.String(http.StatusConflict, "a job is already queued")
	}

	a.bumpWatch(e)

	return e.String(http.StatusAccepted, "queued "+j.String())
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

// bumpWatch rescans the watch root immediately and asks the client to swap
// in a fresh watch list.
func (a *App) bumpWatch(e echo.Context) {
	a.Watcher.Refresh()
	e.Response().Header().Set("HX-Trigger", "refreshWatch")
}
