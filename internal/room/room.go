// Package room manages online Gomoku games: it maps room codes to rooms, seats
// players into them, and broadcasts moves between the two players. Each Room
// wraps one pure game.Game and owns the mutex that makes concurrent access from
// multiple connection goroutines safe (the concurrency model chosen in design:
// one mutex per game, plus a guarded registry).
package room

import (
	"errors"
	"sync"
	"time"

	"github.com/Aidik0/gomoku/internal/game"
)

// Seat identifies one of the two sides. The zero value SeatNone means "no seat"
// (e.g. a spectator or an unassigned visitor).
type Seat uint8

const (
	SeatNone Seat = iota
	SeatBlack
	SeatWhite
)

func (s Seat) String() string {
	switch s {
	case SeatBlack:
		return "black"
	case SeatWhite:
		return "white"
	default:
		return "none"
	}
}

// Errors returned by Room/Registry operations.
var (
	ErrRoomFull     = errors.New("room is full")
	ErrNotYourTurn  = errors.New("not your turn")
	ErrNotInRoom    = errors.New("player is not in this room")
	ErrNotPlaying   = errors.New("player has no seat in this room")
)

// Room is one online game. The mutex guards every field below it; any method
// that reads or writes room state must hold it. The game pointer is the pure
// engine from internal/game — the room adds the multiplayer concerns (who holds
// which seat, whose token is whose) around it.
type Room struct {
	Code string

	mu       sync.Mutex
	game     *game.Game
	seats    map[Seat]string  // seat -> player token occupying it
	conns    map[Conn]struct{} // live connections currently watching this room
	lastSeen time.Time         // last time a connection was present or active
}

// touch records activity. Caller must hold r.mu.
func (r *Room) touch() { r.lastSeen = time.Now() }

// idleSince reports whether the room has had no connections and no activity
// since the cutoff. Used by the expiry janitor. A room with a live connection
// is never idle.
func (r *Room) idleSince(cutoff time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.conns) == 0 && r.lastSeen.Before(cutoff)
}

// newRoom creates an empty room with the given code and a fresh game.
func newRoom(code string) *Room {
	return &Room{
		Code:     code,
		game:     game.New(),
		seats:    make(map[Seat]string),
		lastSeen: time.Now(),
	}
}

// Join seats a player (identified by token) into the room. If the player
// already holds a seat (e.g. they reloaded the page), it returns that same seat
// — this is what makes rejoining idempotent and sets up reconnection later.
// Otherwise it assigns the first free seat: black, then white. A third distinct
// player gets ErrRoomFull.
func (r *Room) Join(token string) (Seat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Already seated? Return the existing seat.
	for seat, tok := range r.seats {
		if tok == token {
			return seat, nil
		}
	}
	// Assign black first, then white.
	for _, seat := range []Seat{SeatBlack, SeatWhite} {
		if _, taken := r.seats[seat]; !taken {
			r.seats[seat] = token
			return seat, nil
		}
	}
	return SeatNone, ErrRoomFull
}

// seatOf returns the seat held by token, or SeatNone. Caller must hold r.mu.
func (r *Room) seatOf(token string) Seat {
	for seat, tok := range r.seats {
		if tok == token {
			return seat
		}
	}
	return SeatNone
}

// Reset starts a fresh game in the room, keeping the same players in their
// seats. Used for a rematch.
func (r *Room) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.game = game.New()
}

// Play applies a move on behalf of the player holding the given token. It
// enforces the multiplayer rules the pure engine does not know about: you must
// hold a seat, and it must be your turn. The actual move legality (bounds,
// occupancy, game-over) is delegated to the engine. It returns an error for any
// rejection; nil means the move was applied.
func (r *Room) Play(token string, x, y int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	seat := r.seatOf(token)
	if seat == SeatNone {
		return ErrNotPlaying
	}
	// Map the player's seat to the engine's stone and check it is their turn.
	want := game.Black
	if seat == SeatWhite {
		want = game.White
	}
	if r.game.Turn() != want {
		return ErrNotYourTurn
	}
	if err := r.game.Play(x, y); err != nil {
		return err
	}
	r.touch()
	return nil
}
