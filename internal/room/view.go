package room

import "github.com/Aidik0/gomoku/internal/game"

// RoomView is the lobby-facing summary of a room: enough to list and decide
// whether to join, without exposing the board. JSON tags name the fields for
// the browser.
type RoomView struct {
	Code    string `json:"code"`
	Players int    `json:"players"` // 0, 1, or 2 seats occupied
	Status  string `json:"status"`  // "waiting" or "in progress"
}

// View returns the lobby summary for this room. "waiting" means a seat is still
// open and joinable; "in progress" means both seats are taken.
func (r *Room) View() RoomView {
	r.mu.Lock()
	defer r.mu.Unlock()
	status := "waiting"
	if len(r.seats) >= 2 {
		status = "in progress"
	}
	return RoomView{Code: r.Code, Players: len(r.seats), Status: status}
}

// GameState is the full per-player view of a game, sent over the WebSocket. It
// includes the board, whose turn it is, the game status, and — crucially — the
// seat of the player this message is being sent to, so each client knows which
// side it controls.
type GameState struct {
	Board    [game.BoardSize][game.BoardSize]string `json:"board"`
	Turn     string                                 `json:"turn"`
	Status   string                                 `json:"status"`
	YourSeat string                                 `json:"yourSeat"`
	Players  int                                    `json:"players"`
	// Closed is true only in the final message sent when a player logs out and
	// the game ends. It tells the client to stop and return to the lobby rather
	// than auto-reconnect.
	Closed bool `json:"closed"`
}

// StateFor builds the game state as seen by the player holding the given token.
// The board/turn/status are the same for everyone; yourSeat is personalized.
func (r *Room) StateFor(token string) GameState {
	r.mu.Lock()
	defer r.mu.Unlock()

	board := r.game.Board()
	var gs GameState
	for y := 0; y < game.BoardSize; y++ {
		for x := 0; x < game.BoardSize; x++ {
			gs.Board[y][x] = board[y][x].String()
		}
	}
	gs.Turn = r.game.Turn().String()
	gs.Status = r.game.Status().String()
	gs.YourSeat = r.seatOf(token).String()
	gs.Players = len(r.seats)
	return gs
}
