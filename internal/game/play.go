package game

// Play attempts to place the current player's stone at (x, y). Coordinates are
// zero-based: x is the column (0 is leftmost), y is the row (0 is top).
//
// It returns nil on a legal move. On an illegal move it returns one of the
// package's error values and leaves the game unchanged — the caller can inspect
// which error with errors.Is. This "validate, then mutate" shape means a failed
// move never half-updates the board.
func (g *Game) Play(x, y int) error {
	// Order matters: reject a finished game first, then bad coordinates, then
	// an occupied cell. Each check guards the assumptions of the next.
	if g.status != InProgress {
		return ErrGameOver
	}
	if !inBounds(x, y) {
		return ErrOutOfBounds
	}
	if g.board[y][x] != Empty {
		return ErrCellOccupied
	}

	// Place the stone.
	g.board[y][x] = g.turn

	// Did that move complete a line of WinLength or more through (x, y)? We
	// only need to check lines passing through the just-placed stone, because
	// the board was legal before this move.
	if g.winsAt(x, y) {
		if g.turn == Black {
			g.status = BlackWon
		} else {
			g.status = WhiteWon
		}
		return nil
	}

	// No win — if the board is now full, it's a draw.
	if g.isFull() {
		g.status = Draw
		return nil
	}

	// Otherwise hand the turn to the other player.
	g.turn = otherStone(g.turn)
	return nil
}

// winsAt reports whether the stone at (x, y) is part of a run of WinLength or
// more in any of the four line directions. We check horizontal, vertical, and
// the two diagonals. For each we count how far the same-colored run extends in
// both opposite directions and add one for the stone itself.
func (g *Game) winsAt(x, y int) bool {
	me := g.board[y][x]
	if me == Empty {
		return false
	}

	// The four directions, each as a (dx, dy) step. We only list one of each
	// opposing pair because countRun walks both ways from the stone.
	directions := [4][2]int{
		{1, 0}, // horizontal  —
		{0, 1}, // vertical    |
		{1, 1}, // diagonal    \
		{1, -1}, // diagonal   /
	}

	for _, d := range directions {
		count := 1 // the stone at (x, y) itself
		count += g.countRun(x, y, d[0], d[1], me)   // forward along the line
		count += g.countRun(x, y, -d[0], -d[1], me) // backward along the line
		if count >= WinLength {
			return true
		}
	}
	return false
}

// countRun counts consecutive cells of color `me`, starting from the cell just
// past (x, y) in direction (dx, dy), stopping at the first non-matching or
// off-board cell. It does not count the starting cell.
func (g *Game) countRun(x, y, dx, dy int, me Stone) int {
	n := 0
	cx, cy := x+dx, y+dy
	for inBounds(cx, cy) && g.board[cy][cx] == me {
		n++
		cx += dx
		cy += dy
	}
	return n
}

// isFull reports whether every cell is occupied (no legal moves remain).
func (g *Game) isFull() bool {
	for y := 0; y < BoardSize; y++ {
		for x := 0; x < BoardSize; x++ {
			if g.board[y][x] == Empty {
				return false
			}
		}
	}
	return true
}

// otherStone returns the opposing color.
func otherStone(s Stone) Stone {
	if s == Black {
		return White
	}
	return Black
}
