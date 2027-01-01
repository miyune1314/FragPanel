# FragPanel API contract

Base path: `/api`. All request/response bodies are JSON unless noted.
Errors: `{"error": "message"}` with a suitable HTTP status code. Common
failures also carry `code`, `hint` (actionable fix, Chinese) and `detail`
(original error); older clients can ignore the extra fields.

## Auth

Users have one of three roles: `admin` > `operator` > `viewer`. The session
cookie is `fragpanel_session` (HttpOnly, SameSite=Lax).

- `POST /api/login` body `{"username": "admin", "password": "..."}` →
  `200 {"ok": true, "username": "admin", "role": "admin"}` + Set-Cookie.
  Username is optional and defaults to `admin` for existing clients. Unknown
  usernames and wrong passwords both return
  `401 {"error": "invalid username or password", "code": "invalid_credentials"}`.
  Repeated failures from the same IP+username are rate limited: after 5
  failures in 15 minutes, login returns `429` with
  `code: "login_rate_limited"`, `retryAfterSeconds` and a `Retry-After`
  header; the lockout escalates 1m → 5m → 15m → 1h and a successful login
  resets the counter.
- `POST /api/logout` → `200 {"ok": true}`, clears cookie.
- `GET /api/me` → `200 {"authenticated": true, "username": "admin",
  "role": "admin"}` or `401`.

Requests without a valid session return `401` with a machine-readable `code`:
`unauthorized`, `session_expired` (absolute TTL, `sessionTtlHours`) or
`session_idle_timeout` (idle TTL, default 24h, `sessionIdleTimeoutHours` in
`settings.json`). A valid session without the required role returns
`403 {"error": "forbidden", "code": "forbidden"}`. Roles are looked up for
each request, so role changes and user deletion apply to existing sessions.

On first run, `FRAGPANEL_PASSWORD` seeds the initial `admin` password. If unset,
a random password is generated and printed to stdout once. Later changes to
that environment variable do not replace stored users. Existing `admin.json`
data migrates to an `admin` user in `users.json` at startup.

## Users

Admin only. Passwords are stored as bcrypt hashes and are never returned by the
API. Usernames are case-sensitive and must be 1–32 characters from
`A-Z`, `a-z`, `0-9`, `_`, `.`, or `-`. Passwords must be 6–72 bytes.

- `GET /api/users` → `{"users": [{"username": "admin", "role": "admin"}]}`
  sorted by username.
- `POST /api/users` body `{"username": "operator1", "password": "...",
  "role": "operator"}` → `201 {"username": "operator1", "role": "operator"}`.
  Invalid input returns `400`; an existing username returns `409`.
- `PUT /api/users/{username}` accepts optional `role` and `password` fields
  (at least one required) → `{"username": "...", "role": "..."}`. Invalid
  input returns `400`, an unknown user returns `404`, and demoting the last
  admin returns `409`. Resetting a password invalidates that user's other
  sessions; when resetting your own password, the current session stays valid.
- `DELETE /api/users/{username}` → `{"ok": true}`. Unknown users return `404`;
  deleting yourself or the last admin returns `409`. Deleted users' sessions
  are invalidated.

### Role matrix

| Role | Endpoints |
| --- | --- |
| Viewer | `GET /api/system`, `GET /api/checklist`, `GET /api/steamcmd`, `GET /api/instances`, `GET /api/instances/{id}`, `GET .../status`, `GET .../logs`, `GET .../files`, `GET .../files/content`, `GET .../plugins`, `GET /api/me`, `POST /api/settings/password` (own password) |
| Operator | Viewer endpoints plus `POST .../start`, `POST .../stop`, `POST .../restart`, `POST .../update`, `POST .../rcon`, `POST .../command`, `PUT .../files/content`, `PUT /api/instances/{id}`, `POST .../setup`, `POST .../plugins/{name}/enable`, `POST .../plugins/{name}/disable` |
| Admin | Operator endpoints plus `GET /api/settings`, `PUT /api/settings`, `POST /api/steamcmd/install`, `POST /api/instances`, `DELETE /api/instances/{id}`, `POST /api/instances/quick-create`, `POST .../plugins/metamod/install`, `POST .../plugins/counterstrikesharp/install`, `POST .../plugins/upload`, `DELETE .../plugins/{name}`, and all `/api/users*` endpoints, `GET /api/audit` |

Each role includes the endpoints listed for roles below it.

## System

- `GET /api/system` →
  `{"version": "0.1.0", "uptimeSeconds": 123, "instances": 2, "running": 1}`

## Setup checklist

- `GET /api/checklist` (viewer+, cached 10s; `?force=1` bypasses) →
  `{"items": [{"id": "os_arch", "label": "Operating system and architecture", "status": "ok", "detail": "linux/amd64", "hint": ""}]}`.
  Each item has a stable `id`, localized `label`, `detail`, and `hint`, and a
  `status` of `ok`, `warn`, or `fail`. Items cover `os_arch`, `libs32`,
  `steamcmd`, `disk`, `instances`, `gslt`, `rcon`, `ports`, and `firewall`.
  The checklist reports host prerequisites and instance configuration; the
  firewall item is always `warn` because local firewall and cloud security
  group rules cannot be detected reliably.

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
- `POST /api/instances` (admin) body: name, dir, port, rconPassword, gslt,
  executable, args, steamcmdPath (only name/dir required) → `201 Instance`
- `GET /api/instances/{id}` → `Instance`
- `PUT /api/instances/{id}` (operator+) same body as create → `Instance`
- `DELETE /api/instances/{id}` (admin) → `{"ok": true}` (must be stopped)
- `POST /api/instances/{id}/start` (operator+) → `Instance`
- `POST /api/instances/{id}/stop` (operator+) → `Instance` (graceful: RCON `quit` if
  possible, then SIGTERM, then SIGKILL after a grace period)
- `POST /api/instances/{id}/restart` (operator+) → `Instance`
- `POST /api/instances/{id}/update` (operator+) → `Instance` (runs SteamCMD
  `+force_install_dir <dir> +login anonymous +app_update 730 validate +quit`,
  output streamed to the instance log; status `updating` meanwhile)
- `GET /api/instances/{id}/status` → `Instance` with players/map refreshed
  via RCON when running.

## Logs (SSE)

- `GET /api/instances/{id}/logs` → `text/event-stream`. On connect, the last
  ~200 buffered lines are replayed, then new lines are pushed live.
  Each event: `data: {"ts": 1735689600000, "line": "..."}`.
  A `: keepalive` comment is sent every 15s.

## RCON console

- `POST /api/instances/{id}/rcon` (operator+) body `{"command": "status"}` →
  `{"output": "..."}`. `409` when the instance is not running,
  `502` when RCON cannot be reached.

## RCON commands

- `POST /api/instances/{id}/command` (operator+) accepts an action and its
  parameters and returns the validated command with the RCON output:
  `{"action": "change_map", "params": {"map": "de_dust2"}}` →
  `200 {"command": "changelevel de_dust2", "output": "..."}`.
- Supported actions:

  | Action | Parameters | RCON command |
  | --- | --- | --- |
  | `status` | none | `status` |
  | `say` | `message` | `say "<message>"` |
  | `change_map` | `map` | `changelevel <map>` |
  | `kick` | `player` | `kick "<player>"` |
  | `ban` | `player`, optional `minutes` (0–43200; default 0) | `banid <minutes> "<player>"` |
  | `restart_round` | none | `mp_restartgame 1` |
  | `pause` | none | `mp_pause_match` |
  | `unpause` | none | `mp_unpause_match` |
  | `warmup_start` | none | `mp_warmup_start` |
  | `warmup_end` | none | `mp_warmup_end` |
  | `exec_config` | `config` | `exec <name>.cfg` |
  | `hostname` | `name` | `hostname "<name>"` |
  | `password` | `password` (empty clears it) | `sv_password "<password>"` |
  | `max_rounds` | `rounds` (1–100) | `mp_maxrounds <rounds>` |

  String arguments reject command separators, quotes, backticks, and control
  characters. Map names and config filenames are restricted to safe formats.
  Invalid actions or parameters return `400`; unknown instances return `404`,
  stopped instances return `409`, and unreachable RCON returns `502`. Errors
  use `{"error": "message"}`.

## Referee (match admin)

- `POST /api/instances/{id}/referee` (operator+) body
  `{"action": "pause", "params": {...}}` → `200 {"action", "commands": [...],
  "outputs": [...]}`. Actions: `pause`, `unpause`, `technical_pause`,
  `pause_duration` (`seconds`, `maxTimeouts`), `tactical_timeout` (`team`:
  `ct`/`t`), `halftime_pause` (`seconds`), `swap_teams`, `scramble_teams`,
  `overtime` (`enabled`, `maxRounds`, `startMoney`), `knife_round`,
  `knife_round_end`, `ready_wait`, `ready_force_start`, `match_reset`,
  `round_backup_enable`, `round_redo` (`round`), `coach` (`enabled`),
  `gotv_delay` (`seconds`), `announce` (`message`). Parameters are validated
  like command-assistant arguments; native CS2 has no ready-up or knife-round
  system without a match plugin, so those use warmup-timer and no-buy
  equivalents.
- `GET /api/instances/{id}/referee/status` (viewer+) →
  `{"running": bool, "cvars": {"mp_maxrounds": "24", ...}, "status": "..."}`
  with match cvars queried over RCON (empty when stopped).

## Config files

Restricted to the instance directory; paths are relative and must not escape
it (no `..`, no absolute paths). Only text files up to 1 MiB.

- `GET /api/instances/{id}/files` →
  `{"files": [{"path": "game/csgo/cfg/server.cfg", "size": 1234}, ...]}`
  Lists `.cfg` / `.txt` / `.json` files under `game/csgo/cfg` when present,
  otherwise under the instance root (depth-limited).
- `GET /api/instances/{id}/files/content?path=...` →
  `{"path": "...", "content": "..."}`
- `PUT /api/instances/{id}/files/content` (operator+) body `{"path": "...", "content": "..."}`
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
- `POST /api/steamcmd/install` (admin) body `{"dir": ""}` (empty = `<data>/steamcmd`)
  → `202` same shape; downloads the official package for the host OS
  (Linux `steamcmd_linux.tar.gz`, Windows `steamcmd.zip` from
  `steamcdn-a.akamaihd.net/client/installer/`), extracts it, marks the
  binary executable. Poll `GET /api/steamcmd` for completion.
  When an instance has `steamcmdPath` empty or `"steamcmd"` and a managed
  SteamCMD is installed, updates use the managed one.

## Server auto-setup

- `POST /api/instances/{id}/setup` (operator+) body:
  `{"hostname": "...", "map": "de_dust2", "maxPlayers": 10, "gslt": "...",
    "rconPassword": "...", "serverPassword": "", "gameType": 0, "gameMode": 1}`
  Generates `game/csgo/cfg/server.cfg` and `autoexec.cfg` (creating dirs),
  stores gslt/rconPassword on the instance, sets launch args to
  `-dedicated -port <port> +game_type <t> +game_mode <m> +map <map>`
  plus `+sv_setsteamaccount` / `-usercon +rcon_password` when set.
  → updated `Instance`.
- `POST /api/instances/quick-create` (admin) body: create fields plus the setup
  fields plus `{"install": true}` → `201 Instance`. Creates the instance,
  runs setup, and when `install` is true kicks off the SteamCMD update
  (status `updating`) in the background.

## Panel settings (admin backend)

- `GET /api/settings` (admin) →
  `{"panelName": "FragPanel", "sessionTtlHours": 168, "version": "0.1.0",
    "dataDir": "./data"}`
- `PUT /api/settings` (admin) body `{"panelName": "...", "sessionTtlHours": 168}`
  → same shape. Persisted in the data directory. Session TTL applies to
  new logins. `GET /api/system` also returns `panelName`.
- `POST /api/settings/password` (viewer+) body `{"current": "...", "new": "..."}`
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
- `POST /api/instances/{id}/plugins/metamod/install` (admin) → `202` plugins shape.
  Downloads the latest MetaMod:Source 2.0 dev build for the host OS,
  extracts into `game/csgo/`, and patches `game/csgo/gameinfo.gi`
  SearchPaths with `Game csgo/addons/metamod` when missing.
- `POST /api/instances/{id}/plugins/counterstrikesharp/install` (admin) → `202`.
  Downloads the latest `counterstrikesharp-with-runtime-<os>` asset from
  GitHub releases of `roflmuffin/CounterStrikeSharp`, extracts into
  `game/csgo/`. Requires MetaMod (install it first; `409` otherwise).
- `POST /api/instances/{id}/plugins/{name}/enable` / `/disable` (operator+)
  → plugins shape (moves the directory).
- `DELETE /api/instances/{id}/plugins/{name}` (admin) → plugins shape.
- `POST /api/instances/{id}/plugins/upload` (admin) multipart form field `file`
  (a `.zip`): extracts into `addons/counterstrikesharp/plugins/`
  with zip-slip protection → plugins shape.

Install jobs run in the background; `job.state` is
`idle` | `downloading` | `extracting` | `done` | `error`, `job.target` is
`metamod` | `counterstrikesharp`. Only one job per instance at a time
(`409` when busy). Plugin names are validated (no path separators).

## Extended instance features

- `POST /api/instances/{id}/clone` (admin) body
  `{"name?","dir?","port?","copyConfigFiles?":true,"copyPlugins?":false}`
  → `201` instance. GSLT is cleared in the clone; port defaults to the next
  free one. `409` when the target directory exists and is non-empty.
- `GET /api/schedules` (viewer+) → `{"schedules":[...]}`;
  `POST /api/schedules` / `PUT /api/schedules/{id}` /
  `DELETE /api/schedules/{id}` (operator+). Schedule:
  `{id,instanceId,name,cron,action,command,enabled,lastRunAt,nextRunAt,lastResult}`
  with `action` one of `restart|start|stop|update|rcon` and a five-field
  cron expression (minute hour day month weekday, server local time).
- `GET /api/instances/{id}/logs/search?q=&limit=` (viewer+) →
  `{"lines":[{"ts","line"}],"total"}`; case-insensitive substring match
  over the in-memory log buffer.
- `GET /api/instances/{id}/workshop` (viewer+) → `{"items":[...]}`;
  `POST /api/instances/{id}/workshop` (operator+) body
  `{"workshopId","kind":"map"|"collection","name?","apply?":true}` →
  `{"items","applied","message"}` (running: RCON `host_workshop_map` /
  `host_workshop_collection`; stopped: written into launch args);
  `DELETE /api/instances/{id}/workshop/{workshopId}` (operator+).
- `GET /api/instances/{id}/plugins/marketplace` (viewer+) →
  `{"items":[{"key","name","description","installed","installedVersion","latestVersion","updateAvailable","homepage","error?"}]}`.
  `POST /api/instances/{id}/plugins/marketplace/{key}/install` (admin)
  reuses the MetaMod / CounterStrikeSharp install jobs (`202`).
  `PUT /api/instances/{id}/plugins/{name}/update-source` (admin) body
  `{"githubRepo":"owner/repo","version"}` registers update reminders for a
  manually installed plugin.
- `GET /api/instances/{id}/share` (viewer+) → `{"enabled","createdAt?"}`;
  `POST /api/instances/{id}/share` (operator+) →
  `{"token","path":"/status/<token>","createdAt"}` (regenerating revokes
  the old token; only the SHA-256 hash is stored);
  `DELETE /api/instances/{id}/share` (operator+) revokes.
  `GET /api/public/status/{token}` needs no login →
  `{"name","status","map","players","maxPlayers","port","updatedAt"}`.
- `GET /api/instances/{id}/backup` (admin) downloads a JSON backup
  (instance config incl. RCON password / GSLT, cfg files, schedules,
  workshop subscriptions). `POST /api/instances/import-backup` (admin)
  body `{"backup":{...},"name?","dir?","port?"}` → `201` instance.
  `POST /api/instances/{id}/restore` (admin) body `{"backup":{...}}`
  applies a backup to a stopped instance, keeping its directory.

## Audit log

- `GET /api/audit?limit=100` (admin) → `{"entries": [...]}` newest first
  (default limit 100, max 1000). Entries carry `time`, `actor`, `role`,
  `ip`, `action`, `target`, `detail`, `status` and `result`. Login,
  instance lifecycle, RCON/command/referee actions, user and settings
  changes are recorded to `<dataDir>/audit.log` (JSON lines, rotated);
  passwords and tokens are never written.
