package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Aidik0/gomoku/internal/game"
	"github.com/Aidik0/gomoku/internal/player"
	"github.com/Aidik0/gomoku/internal/room"
)

// writeJSON encodes v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// handleListRooms returns every room as a lobby summary. The browser polls this
// every few seconds. It also ensures the visitor has a player token cookie so
// they have an identity before creating or joining.
func (s *Server) handleListRooms(w http.ResponseWriter, r *http.Request) {
	if _, _, err := player.Ensure(w, r); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not assign identity"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rooms": s.registry.List()})
}

// handleCreateRoom makes a new room and returns its code. The creator is not
// seated here — seating happens when they open the game page and the WebSocket
// connects. This keeps "create" and "join" uniform.
func (s *Server) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	if _, _, err := player.Ensure(w, r); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not assign identity"})
		return
	}
	rm := s.registry.Create()
	s.log.Info("room created", "code", rm.Code)
	writeJSON(w, http.StatusCreated, map[string]string{"code": rm.Code})
}

// handleWS upgrades the connection to a WebSocket for playing inside a room.
// The room code comes from the ?code= query parameter and the player identity
// from the cookie. The player is seated on connect (idempotently), then the
// connection is registered so moves broadcast to both sides.
func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	rm, ok := s.registry.Get(code)
	if !ok {
		http.Error(w, "no such room", http.StatusNotFound)
		return
	}
	token := player.FromRequest(r)
	if token == "" {
		// A player must have visited the lobby first to get a token.
		http.Error(w, "no player identity; visit the lobby first", http.StatusForbidden)
		return
	}

	// Seat the player. A full room rejects a third distinct player.
	seat, err := rm.Join(token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	// Only upgrade after seating succeeds, so a rejected join gets a clean HTTP
	// error rather than a WebSocket that immediately closes.
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.log.Info("websocket upgrade failed", "err", err)
		return
	}

	conn := newWSConn(ws, token, s.log)
	s.log.Info("player connected", "code", code, "seat", seat.String())

	// The write pump runs in its own goroutine; AddConn sends initial state and
	// then we broadcast so the opponent sees the new player count.
	go conn.writePump()
	rm.AddConn(conn)
	rm.Broadcast()

	// This goroutine becomes the read pump: it blocks reading moves until the
	// client disconnects.
	s.readPump(rm, conn)
}

// clientMessage is what the browser sends over the WebSocket. For now the only
// action is "move"; "reset" restarts the game.
type clientMessage struct {
	Action string `json:"action"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
}

// readPump reads messages from one client until the connection closes, applying
// moves to the room and broadcasting the result. On exit it unregisters the
// connection (the seat is kept for reconnection) and cleans up empty rooms.
func (s *Server) readPump(rm *room.Room, conn *wsConn) {
	defer func() {
		conn.close()
		if remaining := rm.RemoveConn(conn); remaining == 0 {
			s.log.Info("room empty, removing", "code", rm.Code)
			s.registry.Remove(rm.Code)
		}
		s.log.Info("player disconnected", "code", rm.Code, "token", conn.token)
	}()

	for {
		var msg clientMessage
		if err := conn.ws.ReadJSON(&msg); err != nil {
			return // connection closed or garbage; end the pump
		}
		switch msg.Action {
		case "move":
			if err := rm.Play(conn.token, msg.X, msg.Y); err != nil {
				// Illegal move: tell just this client by re-sending their state.
				// (A richer protocol could send an explicit error; re-sync is
				// enough to keep the board correct.)
				if errors.Is(err, game.ErrGameOver) || errors.Is(err, room.ErrNotYourTurn) {
					conn.Send(rm.StateFor(conn.token))
					continue
				}
				conn.Send(rm.StateFor(conn.token))
				continue
			}
			rm.Broadcast()
		case "reset":
			rm.Reset()
			rm.Broadcast()
		default:
			// Unknown action: ignore.
		}
	}
}
