# FragPanel

A lightweight web panel for managing Counter-Strike 2 dedicated servers.
One Go binary with the frontend embedded — no database, no Docker required.

## Features

- Administrator login (single admin, bcrypt-hashed password)
- Multiple server instances: start, stop, restart
- One-click SteamCMD download and CS2 install / update (app 730)
  with live output
- Quick-create wizard: generates `server.cfg`, launch arguments and
  walks through GSLT setup
- RCON console
- Live log streaming (SSE)
- Config file editing (`server.cfg` and friends)
- Player count and current map via RCON `status`
- Plugin management: one-click MetaMod and CounterStrikeSharp install,
  plugin upload, enable / disable / delete
- Admin settings page: panel name, session lifetime, password change

## Quick start

```sh
FRAGPANEL_PASSWORD='change-me' ./fragpanel
# open http://localhost:8080
```

Environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `FRAGPANEL_ADDR` | `:8080` | Listen address |
| `FRAGPANEL_PASSWORD` | *(generated, printed once)* | Initial admin password |
| `FRAGPANEL_DATA` | `./data` | Data directory (instances, password hash) |

SteamCMD can be installed from the panel. On Linux it is a 32-bit binary,
so the host needs 32-bit libraries — Debian/Ubuntu:
`sudo apt install -y lib32gcc-s1 lib32stdc++6`. The panel detects this and
shows the exact command when they are missing. You also need a Game Server
Login Token (GSLT) for your server to show up in the server browser.

## Development

```sh
# backend
go run ./cmd/fragpanel

# frontend (separate terminal, proxies /api to :8080)
cd web && npm install && npm run dev

# production build (frontend embedded into the binary)
cd web && npm run build && cd ..
go build -o fragpanel ./cmd/fragpanel
```

The API contract lives in [docs/api.md](docs/api.md).

## License

Apache-2.0
