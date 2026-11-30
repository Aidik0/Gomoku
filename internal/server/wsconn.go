package server

import (
	"log/slog"
	"sync"

	"github.com/Aidik0/gomoku/internal/room"
	"github.com/gorilla/websocket"
)

// wsConn adapts a gorilla WebSocket to the room.Conn interface. It owns the
// outbound side of one client's connection.
//
// A WebSocket connection in gorilla supports only ONE concurrent writer and one
// concurrent reader. Our room may call Send from different goroutines (e.g. the
// opponent's move handler), so we funnel all outbound messages through a single
// buffered channel drained by one dedicated writer goroutine. This is the
// standard gorilla pattern and avoids concurrent-write panics.
type wsConn struct {
	ws    *websocket.Conn
	token string
	log   *slog.Logger

	send      chan room.GameState
	closeOnce sync.Once
	done      chan struct{}
}

func newWSConn(ws *websocket.Conn, token string, log *slog.Logger) *wsConn {
	return &wsConn{
		ws:    ws,
		token: token,
		log:   log,
		send:  make(chan room.GameState, 8), // small buffer absorbs bursts
		done:  make(chan struct{}),
	}
}

// Token implements room.Conn.
func (c *wsConn) Token() string { return c.token }

// Send implements room.Conn. It never blocks the caller (the room): if the
// client's buffer is full (a stalled browser), the message is dropped rather
// than stalling the whole room. The client will re-sync on its next event.
func (c *wsConn) Send(s room.GameState) {
	select {
	case c.send <- s:
	case <-c.done:
	default:
		c.log.Warn("dropping state for slow client", "token", c.token)
	}
}

// writePump is the single goroutine allowed to write to the WebSocket. It
// drains the send channel until the connection closes.
func (c *wsConn) writePump() {
	for {
		select {
		case <-c.done:
			return
		case state := <-c.send:
			if err := c.ws.WriteJSON(state); err != nil {
				c.log.Info("write failed, closing", "token", c.token, "err", err)
				c.close()
				return
			}
		}
	}
}

// close shuts the connection down exactly once.
func (c *wsConn) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.ws.Close()
	})
}
