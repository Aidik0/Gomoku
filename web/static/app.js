// Thin client for local hotseat Gomoku. All game rules live on the Go server;
// this file only draws the board the server reports and sends clicks to it.
//
// Flow: fetch state -> render -> on click, POST the move -> server returns the
// new state -> render again. The server is the single source of truth.

const boardEl = document.getElementById("board");
const statusEl = document.getElementById("status");
const resetBtn = document.getElementById("reset");

// CELL is the pixel spacing between adjacent intersections. It must match
// --cell in style.css; read it from CSS so there is a single source of truth.
const CELL = parseInt(getComputedStyle(document.documentElement)
  .getPropertyValue("--cell"), 10) || 36;

// render draws the board and status from a state object returned by the server.
// state = { board: [[ "empty"|"black"|"white", ... ], ... ], turn, status }
//
// Stones sit ON line intersections (Gomoku convention), so we draw an N x N
// set of "points" absolutely positioned at (x*CELL, y*CELL). Each point draws
// its own line segments toward the next point (see style.css).
function render(state) {
  const n = state.board.length;

  // "in progress" is the only status where moves are allowed.
  const playable = state.status === "in progress";
  boardEl.classList.toggle("playable", playable);

  // Rebuild from scratch. For 15x15 that is 225 points — cheap enough to
  // redraw fully on every move, and simpler than diffing.
  boardEl.innerHTML = "";
  const grid = document.createElement("div");
  grid.className = "grid";
  // The grid spans (n-1) gaps in each direction — the distance between the
  // first and last intersection.
  grid.style.width = (n - 1) * CELL + "px";
  grid.style.height = (n - 1) * CELL + "px";

  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      const point = document.createElement("button");
      point.className = "point";
      // Position the point's center on the (x, y) intersection.
      point.style.left = x * CELL + "px";
      point.style.top = y * CELL + "px";
      // Suppress the line segments that would hang off the board edges.
      if (x === n - 1) point.classList.add("edge-right");
      if (y === n - 1) point.classList.add("edge-bottom");

      const stone = state.board[y][x];
      if (stone !== "empty") {
        point.classList.add("occupied");
        const disc = document.createElement("span");
        disc.className = "stone " + stone;
        point.appendChild(disc);
      }
      // Disable a point if it is occupied or the game is over.
      point.disabled = stone !== "empty" || !playable;
      point.addEventListener("click", () => play(x, y));
      grid.appendChild(point);
    }
  }
  boardEl.appendChild(grid);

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
