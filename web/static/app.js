// Thin client for local hotseat Gomoku. All game rules live on the Go server;
// this file only draws the board the server reports and sends clicks to it.
//
// Flow: fetch state -> render -> on click, POST the move -> server returns the
// new state -> render again. The server is the single source of truth.

const boardEl = document.getElementById("board");
const statusEl = document.getElementById("status");
const resetBtn = document.getElementById("reset");

// render draws the board and status from a state object returned by the server.
// state = { board: [[ "empty"|"black"|"white", ... ], ... ], turn, status }
function render(state) {
  const n = state.board.length;
  boardEl.style.setProperty("--n", n);

  // "in progress" is the only status where moves are allowed.
  const playable = state.status === "in progress";
  boardEl.classList.toggle("playable", playable);

  // Rebuild the grid from scratch. For a 15x15 board that is 225 cells — cheap
  // enough to redraw fully on every move, and simpler than diffing.
  boardEl.innerHTML = "";
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      const cell = document.createElement("button");
      cell.className = "cell";
      const stone = state.board[y][x];
      if (stone === "black") cell.classList.add("black");
      if (stone === "white") cell.classList.add("white");
      // Disable a cell if it is occupied or the game is over.
      cell.disabled = stone !== "empty" || !playable;
      cell.addEventListener("click", () => play(x, y));
      boardEl.appendChild(cell);
    }
  }

  // Status line.
  if (state.status === "in progress") {
    statusEl.textContent = `${state.turn}'s turn`;
  } else {
    statusEl.textContent = state.status;
  }
}

// fetchState loads the current board when the page opens.
async function fetchState() {
  const res = await fetch("/api/state");
  render(await res.json());
}

// play sends a move and renders the result. If the server rejects the move
// (e.g. occupied cell), it returns an error JSON and a non-OK status; we just
// re-sync from the server in that case.
async function play(x, y) {
  const res = await fetch("/api/move", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ x, y }),
  });
  if (res.ok) {
    render(await res.json());
  } else {
    // Rejected: re-fetch authoritative state so the UI never drifts.
    fetchState();
  }
}

// reset starts a new game.
resetBtn.addEventListener("click", async () => {
  const res = await fetch("/api/reset", { method: "POST" });
  render(await res.json());
});

// Kick things off.
fetchState();
