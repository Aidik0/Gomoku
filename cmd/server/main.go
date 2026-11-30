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

	"github.com/Aidik0/gomoku/internal/config"
	"github.com/Aidik0/gomoku/internal/server"
	"github.com/Aidik0/gomoku/web"
)

func main() {
	// Structured logging to stderr. slog is the standard library's structured
	// logger: each line carries key/value pairs, which is easy to read now and
	// easy to parse once this runs in the cloud.
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	cfg := config.Load()

	srv := server.New(log)
	handler := srv.Routes(web.Handler())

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
