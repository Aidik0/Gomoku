// Command server runs the Gomoku HTTP server. It wires together config, the web
// assets, and the server package, then runs until interrupted, shutting down
// gracefully so in-flight requests finish and (later) the database closes
// cleanly.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"path/filepath"

	"github.com/Aidik0/gomoku/internal/config"
	"github.com/Aidik0/gomoku/internal/room"
	"github.com/Aidik0/gomoku/internal/server"
	"github.com/Aidik0/gomoku/internal/store"
	"github.com/Aidik0/gomoku/web"
)

// idleTTL is how long a room may sit with no connections before the janitor
// removes it. One day is generous for casual play while still clearing
// abandoned rooms.
const idleTTL = 24 * time.Hour

func main() {
	// Structured logging to stderr. slog is the standard library's structured
	// logger: each line carries key/value pairs, which is easy to read now and
	// easy to parse once this runs in the cloud.
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	cfg := config.Load()

	// Open the SQLite store, creating the directory for the DB file if needed.
	if dir := filepath.Dir(cfg.DBPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Error("could not create data directory", "dir", dir, "err", err)
			os.Exit(1)
		}
	}
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Error("could not open database", "path", cfg.DBPath, "err", err)
		os.Exit(1)
	}
	defer st.Close()

	// Rehydrate any rooms that survived a previous run.
	snaps, err := st.LoadAll()
	if err != nil {
		log.Error("could not load rooms", "err", err)
		os.Exit(1)
	}
	reg := room.NewRegistryWithStore(st, log, snaps)
	log.Info("loaded rooms from store", "count", len(snaps))

	srv := server.NewWithRegistry(log, reg)
	handler := srv.Routes(web.Handler())

	// Janitor: periodically remove rooms idle longer than idleTTL. It stops
	// when janitorCtx is cancelled during shutdown.
	janitorCtx, stopJanitor := context.WithCancel(context.Background())
	defer stopJanitor()
	go runJanitor(janitorCtx, log, reg)

	httpServer := &http.Server{
		Addr:    cfg.Addr,
		Handler: handler,
	}

	// Run the HTTP server in its own goroutine so main can wait for a shutdown
	// signal concurrently. A send on this channel means ListenAndServe stopped.
	serveErr := make(chan error, 1)
	go func() {
		log.Info("server starting", "addr", cfg.Addr)
		// ListenAndServe always returns a non-nil error; ErrServerClosed is the
		// normal one after Shutdown, so we don't treat it as a failure.
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	// Wait for either a fatal serve error or an OS interrupt (Ctrl+C / docker
	// stop sends SIGTERM). signal.NotifyContext cancels ctx when one arrives.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serveErr:
		log.Error("server failed", "err", err)
		os.Exit(1)
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	// Give in-flight requests up to 10 seconds to finish before forcing exit.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}
	log.Info("server stopped cleanly")
}

// runJanitor sweeps idle rooms every hour until its context is cancelled. It
// runs in its own goroutine so cleanup never blocks request handling.
func runJanitor(ctx context.Context, log *slog.Logger, reg *room.Registry) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			removed := reg.SweepIdle(time.Now().Add(-idleTTL))
			if len(removed) > 0 {
				log.Info("swept idle rooms", "count", len(removed), "codes", removed)
			}
		}
	}
}
