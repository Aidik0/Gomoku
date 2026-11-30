package room

// This file adds live connection tracking to a Room. When a player opens the
// game page, their browser holds a WebSocket to the server; the server registers
// that connection here. After any state change (a move, a player joining), the
// room pushes the new state to every connected player, so the opponent sees a
// move the instant it is made.
//
// The Room does not import gorilla/websocket. Instead it depends on this tiny
// Conn interface, which the server's real WebSocket connection satisfies. That
// keeps the room unit-testable with a fake connection and free of transport
// details.

// Conn is the minimal view of a client connection the room needs: send one
// game-state message, addressed to a particular player token (so each client
// can be told its own seat).
type Conn interface {
	// Send delivers a state snapshot to this connection. Implementations should
	// not block indefinitely; a slow or dead client must not stall the room.
	Send(GameState)
	// Token returns the player token this connection belongs to.
	Token() string
}

// AddConn registers a live connection. It does not send anything itself; the
// caller follows up with Broadcast, which delivers the current state to every
// connection (the newcomer included) in a single pass. That gives exactly one
// message per connect event and keeps message ordering simple to reason about.
func (r *Room) AddConn(c Conn) {
	r.mu.Lock()
	if r.conns == nil {
		r.conns = make(map[Conn]struct{})
	}
	r.conns[c] = struct{}{}
	r.touch()
	r.mu.Unlock()
}

// RemoveConn unregisters a connection (on disconnect). The player keeps their
// seat — only the live connection is dropped — which is what lets them
// reconnect later. It reports whether any connections remain.
func (r *Room) RemoveConn(c Conn) (remaining int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.conns, c)
	r.touch() // mark the moment the room went (possibly) idle
	return len(r.conns)
}

// Broadcast sends the current state to every connected player, each with their
// own seat filled in. Call this after any change to the game.
func (r *Room) Broadcast() {
	// Snapshot the connection set under lock, then send outside the lock so a
	// slow Send never blocks other room operations.
	r.mu.Lock()
	conns := make([]Conn, 0, len(r.conns))
	for c := range r.conns {
		conns = append(conns, c)
	}
	r.mu.Unlock()

	for _, c := range conns {
		c.Send(r.StateFor(c.Token()))
	}
}

// BroadcastClosed sends every connection a final state marked Closed, so each
// client knows the game has ended (a player logged out) and should return to
// the lobby rather than reconnect.
func (r *Room) BroadcastClosed() {
	r.mu.Lock()
	conns := make([]Conn, 0, len(r.conns))
	for c := range r.conns {
		conns = append(conns, c)
	}
	r.mu.Unlock()

	for _, c := range conns {
		gs := r.StateFor(c.Token())
		gs.Closed = true
		c.Send(gs)
	}
}
