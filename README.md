# go-arena

Real-time multiplayer 2D arena shooter in the browser. Built with Go + WebSockets + vanilla JS canvas.

https://github.com/user-attachments/assets/789c1bc8-39c3-44e6-9c14-0bd4c6ae2b16


## Stack

- Go — HTTP server, WebSocket hub, game loop
- `gorilla/websocket`
- HTML5 Canvas + vanilla JS (single file, no build step)

## Run

```bash
go mod tidy
go run .
# open http://localhost:8090 in multiple tabs
```

## Controls

| Key | Action |
|-----|--------|
| W / S / A / D | Move (relative to mouse direction) |
| Mouse | Aim |
| LMB / Space | Shoot |

S (backward) moves at 1.3× the normal speed.

## Architecture

```
Browser (Canvas + JS)
    ↕ WebSocket (JSON)
Go Server
    ├── Hub goroutine     — manages connections (register/unregister/broadcast channels)
    ├── Game loop goroutine — owns all state, runs at 20 ticks/s
    │     ├── processes moves, aim, shoot messages
    │     ├── moves projectiles, AABB collision
    │     └── broadcasts state snapshot to all clients
    └── Per-client goroutines — readPump / writePump
```

Game loop is the **single writer** to game state — no mutexes needed on state.

## Game constants

Exposed at `GET /config` so the client fetches them on join (no hardcoded values in JS).

| Constant | Value |
|----------|-------|
| Arena | 1200 × 800 px |
| Player speed | 5 px/tick |
| Tick rate | 20 Hz |
| Projectile speed | 12 px/tick |
| Starting HP | 3 |
| Shoot cooldown | 300 ms |
| Respawn time | 3 s |

## Phases

- **Phase 1** — movement, multiplayer, real-time position sync with interpolation
- **Phase 2** — shooting, HP, kill/death/respawn, score leaderboard
