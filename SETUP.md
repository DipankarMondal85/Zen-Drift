# Zen Drift — local setup

## 1. Requirements

- **Python 3.11+** — the API and the game files
- **Go 1.23+** — the realtime gateway
- **PostgreSQL 14+** — Neon, Supabase, a local install, or Docker:
  `docker run -d --name zendrift-db -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:16`
- **Node 18+** — only for the JavaScript engine tests

The game plays without a database; only the Hall of Legends goes quiet.

## 2. Install

```bash
python3 -m venv .venv && . .venv/bin/activate
pip install -r backend/requirements-dev.txt      # runtime + pytest
cp .env.example .env                             # edit DATABASE_URL
set -a && . ./.env && set +a
```

## 3. Run

```bash
make run
```

- Python backend → <http://localhost:8000>
- Go gateway → `ws://localhost:8001/ws`

`make run` sets `WS_PUBLIC_URL=ws://localhost:8001/ws` so the browser knows where the
socket is. In production that variable stays empty and the client uses `wss://<host>/ws`.

Or run them by hand:

```bash
# terminal 1
PORT=8001 DATABASE_URL=… ALLOWED_ORIGINS='*' go run ./realtime

# terminal 2
PORT=8000 WS_PUBLIC_URL=ws://localhost:8001/ws DATABASE_URL=… python backend/main.py
```

## 4. Tests

```bash
make test        # all three
make test-go     # go test ./realtime/...
make test-py     # cd backend && pytest -q
make test-js     # node --test test/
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

After changing the engine run `make test-js`; it covers the attack arc, the level gate, the
boss fight, save/load and a 4000-frame fuzz run.
