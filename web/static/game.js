// Game page. Talks to the server over a WebSocket: it sends the player's moves
// and receives full game-state snapshots pushed by the server (including the
// opponent's moves, live). All rules live on the server; this only draws the
// state it is sent and sends clicks.

const boardEl = document.getElementById("board");
const statusEl = document.getElementById("status");
const seatEl = document.getElementById("seat");
const codeEl = document.getElementById("code");
const resetBtn = document.getElementById("reset");

const CELL = parseInt(getComputedStyle(document.documentElement)
  .getPropertyValue("--cell"), 10) || 36;

// The room code comes from the URL (?code=ABCD).
const params = new URLSearchParams(window.location.search);
const code = params.get("code") || "";
codeEl.textContent = code;

let ws = null;
let mySeat = "none";   // "black" | "white" | "none", set from server state
let myTurn = false;    // whether it is currently this player's move
let closed = false;    // true once the game ends via logout — stop reconnecting
let retryDelay = 500;  // reconnect backoff in ms, grows up to a cap

// connect opens the WebSocket. The ws:// vs wss:// scheme mirrors the page's
// http/https so this keeps working once TLS is added in deployment. On an
// unexpected close it retries with backoff so a tab-sleep, network blip, or
// server restart recovers automatically (reconnection is by the player's
// cookie token, so the server restores the same seat).
function connect() {
  const scheme = window.location.protocol === "https:" ? "wss" : "ws";
  ws = new WebSocket(`${scheme}://${window.location.host}/ws?code=${encodeURIComponent(code)}`);

  ws.onopen = () => { retryDelay = 500; }; // reset backoff on a good connection
  ws.onmessage = (ev) => render(JSON.parse(ev.data));
  ws.onclose = () => {
    if (closed) return; // game ended intentionally; do not reconnect
    statusEl.textContent = `Reconnecting…`;
    boardEl.classList.remove("playable");
    setTimeout(connect, retryDelay);
    retryDelay = Math.min(retryDelay * 2, 5000); // cap at 5s
  };
  ws.onerror = () => { /* onclose will fire next and handle retry */ };
}

// send transmits an action to the server if the socket is open.
function send(obj) {
  if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(obj));
}

// render draws the board and status from a server state message.
// state = { board, turn, status, yourSeat, players }
function render(state) {
  // A closed message means a player logged out and the game ended. Stop, show a
  // notice, and send the player back to the lobby — do not reconnect.
  if (state.closed) {
    closed = true;
    boardEl.classList.remove("playable");
    statusEl.textContent = "Game closed. Returning to lobby…";
    if (ws) ws.close();
    setTimeout(() => { window.location.href = "/"; }, 1500);
    return;
  }

  const n = state.board.length;
  mySeat = state.yourSeat;
  seatEl.textContent = mySeat;

  const live = state.status === "in progress";
  myTurn = live && state.turn === mySeat;
  // The board is clickable only on this player's turn.
  boardEl.classList.toggle("playable", myTurn);

  // Draw the intersections (same approach as the local version).
  boardEl.innerHTML = "";
  const grid = document.createElement("div");
  grid.className = "grid";
  grid.style.width = (n - 1) * CELL + "px";
  grid.style.height = (n - 1) * CELL + "px";

  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      const point = document.createElement("button");
      point.className = "point";
      point.style.left = x * CELL + "px";
      point.style.top = y * CELL + "px";
      if (x === n - 1) point.classList.add("edge-right");
      if (y === n - 1) point.classList.add("edge-bottom");

      const stone = state.board[y][x];
      if (stone !== "empty") {
        point.classList.add("occupied");
        const disc = document.createElement("span");
        disc.className = "stone " + stone;
        point.appendChild(disc);
      }
      // Clickable only when it's my turn and the point is empty.
      point.disabled = stone !== "empty" || !myTurn;
      point.addEventListener("click", () => send({ action: "move", x, y }));
      grid.appendChild(point);
    }
  }
  boardEl.appendChild(grid);

  // Status line.
  if (state.players < 2) {
    statusEl.textContent = "Waiting for an opponent to join…";
  } else if (state.status === "in progress") {
    statusEl.textContent = myTurn ? "Your move" : "Opponent's move";
  } else {
    // "black wins" / "white wins" / "draw"
    statusEl.textContent =
      state.status === "draw" ? "Draw." :
      (state.status.startsWith(mySeat) ? "You win!" : "You lose.");
  }
}

resetBtn.addEventListener("click", () => send({ action: "reset" }));

// Leave = logout from this game. Ends the game for both players (no forfeit is
// recorded). The server replies with a closed message that navigates us home.
const leaveBtn = document.getElementById("leave");
leaveBtn.addEventListener("click", () => {
  if (confirm("Leave this game? It will end for both players.")) {
    send({ action: "leave" });
  }
});

if (!code) {
  statusEl.textContent = "No room code. Go back to the lobby.";
} else {
  connect();
}
