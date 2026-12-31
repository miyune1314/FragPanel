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

## SteamCMD management

- `GET /api/steamcmd` →
  `{"installed": true, "path": "/data/steamcmd/steamcmd.sh", "state": "idle", "message": "", "missing32BitLibs": false}`
  `state`: `idle` | `downloading` | `extracting` | `done` | `error`.
  On Linux/amd64, `missing32BitLibs: true` (with a `hint` install command)
  means the host lacks the 32-bit dynamic loader SteamCMD needs
  (`/lib/ld-linux.so.2`); without it SteamCMD exits 127. Instance updates
  are refused with the same hint until the libraries are installed.
- `POST /api/steamcmd/install` body `{"dir": ""}` (empty = `<data>/steamcmd`)
  → `202` same shape; downloads the official package for the host OS
  (Linux `steamcmd_linux.tar.gz`, Windows `steamcmd.zip` from
  `steamcdn-a.akamaihd.net/client/installer/`), extracts it, marks the
  binary executable. Poll `GET /api/steamcmd` for completion.
  When an instance has `steamcmdPath` empty or `"steamcmd"` and a managed
  SteamCMD is installed, updates use the managed one.

## Server auto-setup

- `POST /api/instances/{id}/setup` body:
  `{"hostname": "...", "map": "de_dust2", "maxPlayers": 10, "gslt": "...",
    "rconPassword": "...", "serverPassword": "", "gameType": 0, "gameMode": 1}`
  Generates `game/csgo/cfg/server.cfg` and `autoexec.cfg` (creating dirs),
  stores gslt/rconPassword on the instance, sets launch args to
  `-dedicated -port <port> +game_type <t> +game_mode <m> +map <map>`
  plus `+sv_setsteamaccount` / `-usercon +rcon_password` when set.
  → updated `Instance`.
- `POST /api/instances/quick-create` body: create fields plus the setup
  fields plus `{"install": true}` → `201 Instance`. Creates the instance,
  runs setup, and when `install` is true kicks off the SteamCMD update
  (status `updating`) in the background.

## Panel settings (admin backend)

- `GET /api/settings` →
  `{"panelName": "FragPanel", "sessionTtlHours": 168, "version": "0.1.0",
    "dataDir": "./data"}`
- `PUT /api/settings` body `{"panelName": "...", "sessionTtlHours": 168}`
  → same shape. Persisted in the data directory. Session TTL applies to
  new logins. `GET /api/system` also returns `panelName`.
- `POST /api/settings/password` body `{"current": "...", "new": "..."}`
  → `{"ok": true}`; `401` when current is wrong, `400` when new < 6 chars.

## Plugins (MetaMod / CounterStrikeSharp)

Per instance, under `<dir>/game/csgo/addons/`.

- `GET /api/instances/{id}/plugins` →
  ```json
  {
    "metamod": {"installed": true},
    "counterStrikeSharp": {"installed": true},
    "job": {"state": "idle", "target": "", "message": ""},
    "plugins": [{"name": "MyPlugin", "enabled": true, "size": 12345}]
  }
  ```
  Plugins are directories under `addons/counterstrikesharp/plugins/`;
  disabled ones live under `plugins/disabled/`.
- `POST /api/instances/{id}/plugins/metamod/install` → `202` plugins shape.
  Downloads the latest MetaMod:Source 2.0 dev build for the host OS,
  extracts into `game/csgo/`, and patches `game/csgo/gameinfo.gi`
  SearchPaths with `Game csgo/addons/metamod` when missing.
- `POST /api/instances/{id}/plugins/counterstrikesharp/install` → `202`.
  Downloads the latest `counterstrikesharp-with-runtime-<os>` asset from
  GitHub releases of `roflmuffin/CounterStrikeSharp`, extracts into
  `game/csgo/`. Requires MetaMod (install it first; `409` otherwise).
- `POST /api/instances/{id}/plugins/{name}/enable` / `/disable`
  → plugins shape (moves the directory).
- `DELETE /api/instances/{id}/plugins/{name}` → plugins shape.
- `POST /api/instances/{id}/plugins/upload` multipart form field `file`
  (a `.zip`): extracts into `addons/counterstrikesharp/plugins/`
  with zip-slip protection → plugins shape.

Install jobs run in the background; `job.state` is
`idle` | `downloading` | `extracting` | `done` | `error`, `job.target` is
`metamod` | `counterstrikesharp`. Only one job per instance at a time
(`409` when busy). Plugin names are validated (no path separators).
