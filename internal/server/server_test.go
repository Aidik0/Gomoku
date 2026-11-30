package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Aidik0/gomoku/internal/room"
	"github.com/gorilla/websocket"
)

// quietLogger discards log output so tests stay readable.
func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// decodeJSON decodes a JSON response body into v, failing the test on error.
func decodeJSON(t *testing.T, r io.Reader, v any) {
	t.Helper()
	if err := json.NewDecoder(r).Decode(v); err != nil {
		t.Fatalf("decode json: %v", err)
	}
}

// newTestServer starts the HTTP server on a real local port via httptest and
// returns its base URL (http://...).
func newTestServer(t *testing.T) string {
	t.Helper()
	srv := New(quietLogger())
	// No static files needed for API/WS tests; serve a stub for "/".
	stub := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	ts := httptest.NewServer(srv.Routes(stub))
	t.Cleanup(ts.Close)
	return ts.URL
}

// wsURL turns an http base URL + path into a ws:// URL.
func wsURL(base, path string) string {
	return "ws" + strings.TrimPrefix(base, "http") + path
}

// dialPlayer gets a player cookie (via GET /api/rooms), then opens a WebSocket
// to the given room, returning the connection. Each player needs its own cookie
// jar so they are distinct identities.
func dialPlayer(t *testing.T, base, code string) *websocket.Conn {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	// This call sets the gomoku_player cookie in the jar.
	resp, err := client.Get(base + "/api/rooms")
	if err != nil {
		t.Fatalf("get rooms: %v", err)
	}
	resp.Body.Close()

	// Dial the WebSocket carrying the same cookies.
	dialer := websocket.Dialer{Jar: jar}
	ws, _, err := dialer.Dial(wsURL(base, "/ws?code="+code), nil)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	t.Cleanup(func() { ws.Close() })
	return ws
}

// readState reads one game-state message with a timeout.
func readState(t *testing.T, ws *websocket.Conn) room.GameState {
	t.Helper()
	ws.SetReadDeadline(time.Now().Add(2 * time.Second))
	var gs room.GameState
	if err := ws.ReadJSON(&gs); err != nil {
		t.Fatalf("read state: %v", err)
	}
	return gs
}

// TestOnlineGameFlow is the end-to-end happy path: create a room over HTTP,
// connect two players, and verify black's move is pushed to white.
func TestOnlineGameFlow(t *testing.T) {
	base := newTestServer(t)

	// Create a room.
	resp, err := http.Post(base+"/api/rooms", "application/json", nil)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", resp.StatusCode)
	}
	var created struct{ Code string }
	decodeJSON(t, resp.Body, &created)
	code := created.Code

	// Black connects first, white second.
	black := dialPlayer(t, base, code)
	gsB := readState(t, black) // initial state for black
	if gsB.YourSeat != "black" {
		t.Fatalf("first player seat = %q; want black", gsB.YourSeat)
	}

	white := dialPlayer(t, base, code)
	// When white joins, both get a broadcast. Drain black's broadcast too.
	gsW := readState(t, white)
	if gsW.YourSeat != "white" {
		t.Fatalf("second player seat = %q; want white", gsW.YourSeat)
	}
	_ = readState(t, black) // black's "players=2" broadcast

	// Black plays (7,7). Both should receive the updated board.
	if err := black.WriteJSON(map[string]any{"action": "move", "x": 7, "y": 7}); err != nil {
		t.Fatalf("black write: %v", err)
	}
	afterB := readState(t, black)
	afterW := readState(t, white)
	if afterB.Board[7][7] != "black" || afterW.Board[7][7] != "black" {
		t.Fatalf("move not seen by both: black=%q white=%q",
			afterB.Board[7][7], afterW.Board[7][7])
	}
	if afterW.Turn != "white" {
		t.Fatalf("turn = %q; want white", afterW.Turn)
	}
}

// TestThirdPlayerRejected checks a full room refuses a third player's WS dial.
func TestThirdPlayerRejected(t *testing.T) {
	base := newTestServer(t)
	resp, _ := http.Post(base+"/api/rooms", "application/json", nil)
	var created struct{ Code string }
	decodeJSON(t, resp.Body, &created)
	resp.Body.Close()

	_ = dialPlayer(t, base, created.Code)
	_ = dialPlayer(t, base, created.Code)

	// Third distinct player: dial should fail with a non-101 status.
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	r2, _ := client.Get(base + "/api/rooms")
	r2.Body.Close()
	dialer := websocket.Dialer{Jar: jar}
	_, httpResp, err := dialer.Dial(wsURL(base, "/ws?code="+created.Code), nil)
	if err == nil {
		t.Fatal("third player dial succeeded; want rejection")
	}
	if httpResp == nil || httpResp.StatusCode != http.StatusConflict {
		t.Fatalf("third player status = %v; want 409", httpResp)
	}
}
