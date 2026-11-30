# Gomoku — agent context

Learning-first Gomoku game server in Go. README.md covers how to run/deploy;
this file covers what's non-obvious when changing the code.

## Commands

| Command | Purpose |
|---------|---------|
| `go test ./...` | Run all tests (engine + room + server + store) |
| `go test -race ./...` | Race check — needs a C compiler; NOT run in Docker build or on the deploy VM |
| `go run ./cmd/server` | Run locally on :8080 (DB at ./data/gomoku.db) |
| `go vet ./...` | Vet before committing |

## Architecture

Server is authoritative; the browser is a thin client.

- `internal/game/` — PURE engine (rules, win detection). No HTTP/JSON/DB imports. Keep it that way: it's reused unchanged by every layer and is the main test target.
- `internal/room/` — rooms, seats, registry, broadcast. Defines a `Conn` interface so it stays transport-free; also defines the `Persister` interface (store depends on room, never the reverse).
- `internal/store/` — SQLite persistence (`modernc.org/sqlite`, pure-Go, no cgo). JSON lives here, never in the engine.
- `internal/server/` — HTTP lobby API + gorilla WebSocket; one write-pump goroutine per connection.
- `internal/player/`, `internal/config/`, `cmd/server/`, `web/static/` (embedded).

## Non-obvious patterns

- Dependency direction: `store` imports `room`; `room` never imports `store` (interfaces in `room` invert it). Don't add a `room`→`store` import.
- Engine stays pure: serialize via `game.Snapshot`/`Restore` (plain data), not JSON in the engine.
- Identity is a durable cookie token, not accounts. Two browser tabs in the SAME profile share the cookie = treated as ONE player — test with two profiles / incognito.
- Rooms are removed only on explicit "leave" (logout) or the idle janitor, NOT on last disconnect (disconnect keeps the seat for reconnect).
- Board coords are intersections (Go-style), not cells.

## Build / deploy gotchas

- Dockerfile test gate is plain `go test` — NOT `-race`. The race detector needs 2+GB RAM and hard-locked the 1.7GB deploy VM. Run `-race` on a dev machine only.
- On a China-region VM, GitHub/DockerHub/proxy.golang.org are blocked. Build with `--build-arg GOPROXY=https://goproxy.cn,direct`; Docker Hub needs registry mirrors in daemon.json.
- Live deploy: `root@47.103.59.150`, code at `/opt/workspace/Gomoku`, `docker compose up -d`. Reaching it publicly needs port 8080 open in the Alibaba security group.
