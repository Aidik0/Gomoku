# Gomoku

A Gomoku (five-in-a-row) game server written in Go, as a learning project.
Free-style rules on a 15×15 board: first to five or more stones in a line wins.

Two ways to play:

- **Online multiplayer** — create or join a room from the lobby; two players
  connect from different browsers and play in real time over WebSockets.
  Games are saved to SQLite and survive a server restart; a dropped connection
  reconnects automatically.

## Architecture

| Package             | Responsibility                                               |
| ------------------- | ------------------------------------------------------------ |
| `internal/game`     | Pure game engine: rules, win detection. No I/O.              |
| `internal/room`     | Rooms, seats, the room registry, broadcasting moves.         |
| `internal/store`    | SQLite persistence (pure-Go driver, no cgo).                 |
| `internal/player`   | Lightweight durable player identity (cookie token).          |
| `internal/server`   | HTTP lobby API + WebSocket game transport.                   |
| `internal/config`   | Environment-variable configuration.                          |
| `cmd/server`        | Entry point: wiring, graceful shutdown, idle-room janitor.   |
| `web/static`        | Vanilla HTML/CSS/JS client (no build step), embedded.        |

The browser is a thin client; the Go server is authoritative over all game
state.

## Run locally

```bash
go run ./cmd/server
# open http://localhost:8080
```

Open two different browser profiles (each needs its own cookie) to play both
sides.

Configuration (environment variables):

| Variable  | Default          | Meaning                         |
| --------- | ---------------- | ------------------------------- |
| `PORT`    | `8080`           | HTTP listen port                |
| `DB_PATH` | `data/gomoku.db` | SQLite database file path       |

## Test

```bash
go test ./...
go test -race ./...   # requires a C compiler (available in the Docker build)
```

## Run with Docker

```bash
docker compose up -d --build   # build image + start, data in a named volume
docker compose logs -f         # watch logs
docker compose down            # stop (data volume is kept)
```

The SQLite file lives in the `gomoku-data` named volume, so games persist
across container restarts and rebuilds.
