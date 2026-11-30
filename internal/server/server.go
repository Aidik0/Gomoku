// Package server wraps the game engine and room registry in an HTTP interface.
// It serves two things: a plain HTTP/JSON API for the lobby (list/create rooms)
// and a WebSocket endpoint for playing inside a room (so moves push live to
// both players). The pure engine (internal/game) and room logic (internal/room)
// hold the rules; this package is only the transport.
package server

import (
	"log/slog"
	"net/http"

	"github.com/Aidik0/gomoku/internal/room"
	"github.com/gorilla/websocket"
)

// Server holds the shared dependencies for all handlers: the logger and the
// room registry. There is no single game anymore — games live in rooms.
type Server struct {
	log      *slog.Logger
	registry *room.Registry
	upgrader websocket.Upgrader
}

// New creates a Server with an empty room registry.
func New(log *slog.Logger) *Server {
	return &Server{
		log:      log,
		registry: room.NewRegistry(),
		upgrader: websocket.Upgrader{
			// Same-origin only in this setup (the page and the WebSocket are
			// served from the same host), so the default origin check is fine.
			// We accept the default, which permits same-origin requests.
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
	}
}

// Routes builds the HTTP handler. staticFS serves the web assets (lobby + game
// pages). The lobby API is plain HTTP/JSON; /ws is the WebSocket upgrade.
func (s *Server) Routes(staticFS http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", staticFS)
	mux.HandleFunc("GET /api/rooms", s.handleListRooms)
	mux.HandleFunc("POST /api/rooms", s.handleCreateRoom)
	mux.HandleFunc("GET /ws", s.handleWS)
	return mux
}
