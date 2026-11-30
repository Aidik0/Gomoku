package game

import "fmt"

// This file lets a game be saved and restored without the engine knowing about
// databases or JSON. Snapshot exports the full state as plain Go values; the
// store package serializes those however it likes. Restore rebuilds a game from
// such a snapshot. Keeping this in the engine means the save format and the
// rules stay consistent in one place.

// Snapshot is a plain-data copy of a game's full state, enough to reconstruct
// it exactly. It is deliberately simple (no methods, no pointers) so any caller
// can serialize it.
type Snapshot struct {
	Board  [BoardSize][BoardSize]Stone
	Turn   Stone
	Status Status
}

// Snapshot returns the current state as a plain Snapshot value.
func (g *Game) Snapshot() Snapshot {
	return Snapshot{
		Board:  g.board,
		Turn:   g.turn,
		Status: g.status,
	}
}

// Restore builds a Game from a Snapshot, validating that the values are sane so
// a corrupt or tampered save cannot create an impossible game. It returns an
// error rather than a game on bad input.
func Restore(s Snapshot) (*Game, error) {
	if s.Turn != Black && s.Turn != White {
		return nil, fmt.Errorf("invalid turn %d in snapshot", s.Turn)
	}
	if s.Status > Draw {
		return nil, fmt.Errorf("invalid status %d in snapshot", s.Status)
	}
	for y := 0; y < BoardSize; y++ {
		for x := 0; x < BoardSize; x++ {
			if s.Board[y][x] > White {
				return nil, fmt.Errorf("invalid stone %d at (%d,%d)", s.Board[y][x], x, y)
			}
		}
	}
	return &Game{board: s.Board, turn: s.Turn, status: s.Status}, nil
}
