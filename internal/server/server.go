// Package server wraps the pure game engine in an HTTP interface. For the local
// hotseat phase it holds a single in-memory game that two humans share at the
// same browser, taking turns. Later phases will generalize this to many games
// keyed by room code.
package server

import (
	"log/slog"
	"net/http"
	"sync"

	"github.com/Aidik0/gomoku/internal/game"
)

// Server holds the shared state and dependencies for the HTTP handlers. The
// mutex guards the game: even in local play, the browser can fire overlapping
// requests, and the Go HTTP server runs each request in its own goroutine, so
// two requests could touch the game at once. The mutex makes those accesses
// safe. This is the same pattern we will reuse per-game when there are many.
type Server struct {
	log *slog.Logger

	mu   sync.Mutex
	game *game.Game
}

// New creates a Server with a fresh game ready to play.
func New(log *slog.Logger) *Server {
	return &Server{
		log:  log,
		game: game.New(),
	}
}

// Routes builds the HTTP handler for the whole server. Returning an
// http.Handler (rather than registering on the global mux) keeps the server
// self-contained and easy to test. staticFS serves the web assets.
func (s *Server) Routes(staticFS http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", staticFS)
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("POST /api/move", s.handleMove)
	mux.HandleFunc("POST /api/reset", s.handleReset)
	return mux
}
