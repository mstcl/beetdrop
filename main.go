// beetdrop is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// beetdrop is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with beetdrop.  If not, see <http://www.gnu.org/licenses/>.
package main

import (
	"context"
	"embed"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/mstcl/beetdrop/internal/handler"
	"github.com/mstcl/beetdrop/internal/store"
	"github.com/mstcl/beetdrop/internal/watcher"
	"github.com/mstcl/beetdrop/internal/worker"
)

var (
	addr     = flag.String("addr", "0.0.0.0:8080", "address to listen on")
	watchDir = flag.String("watch", "/watch", "path watched for incoming directories")
	dbPath   = flag.String(
		"db",
		"",
		"path to the beets library database for read-only library search (optional)",
	)
	auto     = flag.Bool("auto", false, "auto-queue imports when directories settle")
	debounce = flag.Duration(
		"debounce",
		5*time.Second,
		"how long a directory must stay quiet before it is ready",
	)
)

//go:embed web
var web embed.FS

func main() {
	flag.Parse()

	var st *store.Store
	if *dbPath != "" {
		s, err := store.Open(*dbPath)
		if err != nil {
			log.Fatal("store: ", err)
		}

		defer s.Close()
		st = s
	}

	wk := worker.New()

	var onReady func(dir string)
	if *auto {
		onReady = func(dir string) {
			if err := wk.Enqueue(worker.Job{Mode: worker.ModeAuto, Folder: dir}); err != nil {
				log.Printf("auto import %s: %v", dir, err)
			}
		}
	}

	if err := os.MkdirAll(*watchDir, 0o755); err != nil {
		log.Fatal("watch dir: ", err)
	}

	wt, err := watcher.New(*watchDir, *debounce, onReady)
	if err != nil {
		log.Fatal("watcher: ", err)
	}
	defer wt.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go wt.Start(ctx)

	a := &handler.App{
		Store:    st,
		Worker:   wk,
		Watcher:  wt,
		WatchDir: *watchDir,
	}

	r := echo.New()
	r.Use(middleware.Logger())
	r.Use(middleware.Recover())
	r.Use(middleware.StaticWithConfig(middleware.StaticConfig{
		HTML5:      true,
		Root:       "web",
		Filesystem: http.FS(web),
	}))
	r.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Level: 5,
	}))

	r.Renderer = handler.NewTemplate(web)

	r.GET("/", a.Index)
	r.GET("/partials/watch", a.Watch)
	r.GET("/partials/library", a.Library)
	r.GET("/partials/logs", a.Logs)
	r.POST("/import/scan", a.Scan)
	r.POST("/import/resolve", a.Resolve)
	r.POST("/watch/reject", a.Reject)

	r.IPExtractor = echo.ExtractIPDirect()
	r.Server.ReadHeaderTimeout = 5 * time.Second
	r.Server.ReadTimeout = 5 * time.Second
	r.Server.WriteTimeout = 5 * time.Second
	r.Server.IdleTimeout = 60 * time.Second

	go func() {
		if err := r.Start(*addr); err != nil && err != http.ErrServerClosed {
			log.Fatal("http error: ", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := r.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
