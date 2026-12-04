# Zen-Drift — local setup

## 1. Requirements

- **Python 3.11+** — the API and the game files
- **Go 1.23+** — the realtime gateway
- **PostgreSQL 14+** — Neon, Supabase, or a local install
- **Node 18+** — only for the JavaScript engine tests

The game plays without a database; only the Hall of Legends goes quiet.

## 2. Install

```bash
python3 -m venv .venv && . .venv/bin/activate
pip install -r backend/requirements-dev.txt      # runtime + pytest
# then export DATABASE_URL (the only required setting)
set -a && . ./.env && set +a
```

## 3. Run

```bash
# terminal 1 — realtime gateway
go build -o zendrift-realtime ./realtime
PORT=8001 DATABASE_URL=… ALLOWED_ORIGINS='*' ./zendrift-realtime

# terminal 2 — backend + game
PORT=8000 WS_PUBLIC_URL=ws://localhost:8001/ws DATABASE_URL=… python -m backend.main
```

- Python backend → <http://localhost:8000>
- Go gateway → `ws://localhost:8001/ws`

`WS_PUBLIC_URL` tells the browser where the socket is. In production it stays empty and the
client uses `wss://<host>/ws`.

## 4. Tests

```bash
go test ./realtime/...              # gateway
python -m pytest backend/tests -q   # API
node --test test/                   # game engine
```

## 5. Endpoints

| Method | Path | Service |
|---|---|---|
| `GET` | `/` | Python (game) |
| `GET` | `/api/legends` · `POST /api/legends` | Python |
| `GET` | `/api/config` · `/api/health` · `/api/version` | Python |
| `GET` | `/ws` · `/healthz` | Go |

## 6. Tuning

- `public/engine/game.js` — `PLAYER`, `MONSTERS`, `BOSS_LEVEL_GATE`.
- `public/engine/world.js` — map size, `REGIONS`, chest and spawn tables.
- `backend/app.py` — validation, cache TTL, rate limits.
- `realtime/hub.go` — ping period, queue depth, message size cap.

After changing the engine run `node --test test/`; it covers the attack arc, the level gate, the
boss fight, save/load and a 4000-frame fuzz run.
