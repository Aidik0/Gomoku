package room

import (
	"time"

	"github.com/Aidik0/gomoku/internal/game"
)

// This file exposes a room's durable state so the store can save and reload it.
// The room's live state (the engine game plus the two seat tokens) is captured
// as a plain RoomSnapshot; a room can be rebuilt from one on startup.

// RoomSnapshot is the persistable state of a room: its code, the game snapshot,
// and which token holds each seat. It is plain data for the store to serialize.
type RoomSnapshot struct {
	Code       string
	Game       game.Snapshot
	BlackToken string // "" if the seat is empty
	WhiteToken string
}

// Snapshot captures the room's state under lock.
func (r *Room) Snapshot() RoomSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return RoomSnapshot{
		Code:       r.Code,
		Game:       r.game.Snapshot(),
		BlackToken: r.seats[SeatBlack],
		WhiteToken: r.seats[SeatWhite],
	}
}

// roomFromSnapshot rebuilds a room from persisted state. It is used by the
// registry when loading rooms at startup. A bad game snapshot is an error.
func roomFromSnapshot(s RoomSnapshot) (*Room, error) {
	g, err := game.Restore(s.Game)
	if err != nil {
		return nil, err
	}
	r := &Room{
		Code:     s.Code,
		game:     g,
		seats:    make(map[Seat]string),
		lastSeen: time.Now(), // reset activity clock on reload
	}
	if s.BlackToken != "" {
		r.seats[SeatBlack] = s.BlackToken
	}
	if s.WhiteToken != "" {
		r.seats[SeatWhite] = s.WhiteToken
	}
	return r, nil
}
