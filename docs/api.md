# FragPanel API contract

Base path: `/api`. All request/response bodies are JSON unless noted.
Errors: `{"error": "message"}` with a suitable HTTP status code.

## Auth

Single administrator. Session cookie `fragpanel_session` (HttpOnly, SameSite=Lax).

- `POST /api/login` body `{"password": "..."}` → `200 {"ok": true}` + Set-Cookie.
  Wrong password → `401 {"error": "invalid password"}`.
- `POST /api/logout` → `200 {"ok": true}`, clears cookie.
- `GET /api/me` → `200 {"authenticated": true}` or `401`.

Every other `/api/*` endpoint requires a valid session, otherwise `401`.

The admin password comes from the `FRAGPANEL_PASSWORD` environment variable on
first run and is stored hashed (bcrypt) in the data directory. If unset on
first run, a random password is generated and printed to stdout once.

## System

- `GET /api/system` →
  `{"version": "0.1.0", "uptimeSeconds": 123, "instances": 2, "running": 1}`

## Instances

Instance object:

```json
{
  "id": "a1b2c3",
  "name": "match-1",
  "dir": "/srv/cs2/match-1",
  "executable": "",
  "args": ["-dedicated", "-port", "27015", "+map", "de_dust2"],
  "port": 27015,
  "rconPassword": "secret",
  "gslt": "",
  "steamcmdPath": "steamcmd",
  "status": "stopped",
  "pid": 0,
  "startedAt": null,
  "players": null,
  "maxPlayers": null,
  "map": null
}
```

- `status`: `stopped` | `starting` | `running` | `stopping` | `updating`.
- `players` / `maxPlayers` / `map`: best-effort from RCON `status`, `null`
  when unknown. List responses may leave them `null`; the detail/status
  endpoint refreshes them.
- `executable`: empty means auto-detect inside `dir`
  (`game/bin/linuxsteamrt64/cs2`, then `game/cs2.sh`, then `cs2`).
- `args`: launch arguments; empty means defaults built from port/map/gslt.
- `rconPassword` is write-only in responses: returned as `""` with
  `"hasRconPassword": true|false`. Sending `""` on update keeps the old one.

Endpoints:

- `GET /api/instances` → `{"instances": [Instance, ...]}`
- `POST /api/instances` body: name, dir, port, rconPassword, gslt,
  executable, args, steamcmdPath (only name/dir required) → `201 Instance`
- `GET /api/instances/{id}` → `Instance`
- `PUT /api/instances/{id}` same body as create → `Instance`
- `DELETE /api/instances/{id}` → `{"ok": true}` (must be stopped)
- `POST /api/instances/{id}/start` → `Instance`
- `POST /api/instances/{id}/stop` → `Instance` (graceful: RCON `quit` if
  possible, then SIGTERM, then SIGKILL after a grace period)
- `POST /api/instances/{id}/restart` → `Instance`
- `POST /api/instances/{id}/update` → `Instance` (runs SteamCMD
  `+login anonymous +force_install_dir <dir> +app_update 730 validate +quit`,
  output streamed to the instance log; status `updating` meanwhile)
- `GET /api/instances/{id}/status` → `Instance` with players/map refreshed
  via RCON when running.

## Logs (SSE)

- `GET /api/instances/{id}/logs` → `text/event-stream`. On connect, the last
  ~200 buffered lines are replayed, then new lines are pushed live.
  Each event: `data: {"ts": 1735689600000, "line": "..."}`.
  A `: keepalive` comment is sent every 15s.

## RCON console

- `POST /api/instances/{id}/rcon` body `{"command": "status"}` →
  `{"output": "..."}`. `409` when the instance is not running,
  `502` when RCON cannot be reached.

## Config files

Restricted to the instance directory; paths are relative and must not escape
it (no `..`, no absolute paths). Only text files up to 1 MiB.

- `GET /api/instances/{id}/files` →
  `{"files": [{"path": "game/csgo/cfg/server.cfg", "size": 1234}, ...]}`
  Lists `.cfg` / `.txt` / `.json` files under `game/csgo/cfg` when present,
  otherwise under the instance root (depth-limited).
- `GET /api/instances/{id}/files/content?path=...` →
  `{"path": "...", "content": "..."}`
- `PUT /api/instances/{id}/files/content` body `{"path": "...", "content": "..."}`
  → `{"ok": true}`

## Static frontend

Everything outside `/api/` serves the embedded SPA; unknown paths fall back
to `index.html`.
