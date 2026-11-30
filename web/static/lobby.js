// Lobby page. Plain HTTP/JSON (no WebSocket here): it polls GET /api/rooms
// every few seconds to show open rooms, and lets the player create a room or
// join one. Joining navigates to game.html?code=XXXX, where the WebSocket lives.

const roomsEl = document.getElementById("rooms");
const emptyEl = document.getElementById("empty");
const createBtn = document.getElementById("create");
const joinBtn = document.getElementById("join");
const codeInput = document.getElementById("code");

// go navigates to the game page for a room code.
function go(code) {
  window.location.href = "game.html?code=" + encodeURIComponent(code);
}

// refresh fetches the room list and redraws the table. Calling GET /api/rooms
// also ensures the server has set our player cookie.
async function refresh() {
  let data;
  try {
    const res = await fetch("/api/rooms");
    data = await res.json();
  } catch {
    return; // transient network error; try again next tick
  }
  const rooms = data.rooms || [];
  roomsEl.innerHTML = "";
  emptyEl.style.display = rooms.length ? "none" : "";

  for (const r of rooms) {
    const tr = document.createElement("tr");

    const joinable = r.status === "waiting";
    tr.innerHTML =
      `<td class="mono">${r.code}</td>` +
      `<td>${r.players}/2</td>` +
      `<td>${r.status}</td>`;

    const td = document.createElement("td");
    if (joinable) {
      const btn = document.createElement("button");
      btn.textContent = "Join";
      btn.addEventListener("click", () => go(r.code));
      td.appendChild(btn);
    } else {
      td.innerHTML = '<span class="muted">full</span>';
    }
    tr.appendChild(td);
    roomsEl.appendChild(tr);
  }
}

createBtn.addEventListener("click", async () => {
  const res = await fetch("/api/rooms", { method: "POST" });
  if (!res.ok) return;
  const { code } = await res.json();
  go(code);
});

joinBtn.addEventListener("click", () => {
  const code = codeInput.value.trim().toUpperCase();
  if (code) go(code);
});
codeInput.addEventListener("keydown", (e) => {
  if (e.key === "Enter") joinBtn.click();
});

// Poll every 2.5s, and once immediately on load.
refresh();
setInterval(refresh, 2500);
