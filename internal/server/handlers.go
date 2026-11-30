package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Aidik0/gomoku/internal/game"
)

// stateResponse is the JSON shape sent to the browser. Struct tags control the
// JSON field names (lower-case, as JavaScript expects). The board is a 2D array
// of strings ("empty"/"black"/"white") so the frontend needs no lookup table.
type stateResponse struct {
	Board  [game.BoardSize][game.BoardSize]string `json:"board"`
	Turn   string                                 `json:"turn"`
	Status string                                 `json:"status"`
}

// moveRequest is the JSON the browser POSTs to make a move.
type moveRequest struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// snapshot builds a stateResponse from the current game. The caller must hold
// s.mu — this reads the game state.
func (s *Server) snapshot() stateResponse {
	board := s.game.Board()
	var out stateResponse
	for y := 0; y < game.BoardSize; y++ {
		for x := 0; x < game.BoardSize; x++ {
			out.Board[y][x] = board[y][x].String()
		}
	}
	out.Turn = s.game.Turn().String()
	out.Status = s.game.Status().String()
	return out
}

// writeJSON encodes v as JSON with the given status code. Centralizing this
// keeps the handlers short and the Content-Type consistent.
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// handleState returns the current board. The browser calls this on load.
func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.snapshot())
}

// handleMove applies a move and returns the new state, or an error.
func (s *Server) handleMove(w http.ResponseWriter, r *http.Request) {
	var req moveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	err := s.game.Play(req.X, req.Y)
	if err != nil {
		// Map engine errors to HTTP status codes. errors.Is lets us match the
		// sentinel errors the engine exports.
		code := http.StatusBadRequest
		if errors.Is(err, game.ErrGameOver) {
			code = http.StatusConflict
		}
		s.log.Info("rejected move", "x", req.X, "y", req.Y, "reason", err)
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}

	s.log.Info("move played", "x", req.X, "y", req.Y, "status", s.game.Status().String())
	writeJSON(w, http.StatusOK, s.snapshot())
}

// handleReset starts a new game. Handy during local play to replay.
func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.game = game.New()
	s.log.Info("game reset")
	writeJSON(w, http.StatusOK, s.snapshot())
}
