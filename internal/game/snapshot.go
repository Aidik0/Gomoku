package game

// This file exposes read-only views of the game for the server layer to
// serialize. The engine still knows nothing about JSON — it just hands back
// plain Go values and the server decides how to encode them.

// Board returns a copy of the board grid, indexed as [y][x] (row, then column).
// It is a copy, so a caller cannot mutate the game's internal state through it.
// Arrays in Go are value types, so returning the array already copies it.
func (g *Game) Board() [BoardSize][BoardSize]Stone {
	return g.board
}

// String gives each Stone a readable name, used in logs and tests. Implementing
// the fmt.Stringer interface means fmt verbs like %v print these automatically.
func (s Stone) String() string {
	switch s {
	case Black:
		return "black"
	case White:
		return "white"
	default:
		return "empty"
	}
}

// String gives each Status a readable name.
func (s Status) String() string {
	switch s {
	case BlackWon:
		return "black wins"
	case WhiteWon:
		return "white wins"
	case Draw:
		return "draw"
	default:
		return "in progress"
	}
}
