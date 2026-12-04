# Zen Drift

A browser action RPG with an open world, real-time swordplay and a boss waiting at the end
of it. Walk five regions of a 96×72 tile world, fight five kinds of monster where you meet
them, level up, loot chests, and take on the Ember Warden.

**Hybrid on purpose — three languages, each doing what it is best at:**

| Layer | Language | Why |
|---|---|---|
| Game engine + UI | **JavaScript** (Canvas, no framework) | it has to run in the browser, and it is DOM-free so the same code is unit-tested under Node |
| HTTP API + game files | **Python** (FastAPI) | the productive place for endpoints, validation, static files and the read cache |
| In-game fast path | **Go** (WebSocket gateway, one static binary) | a run is submitted over an already-open socket and the new leaderboard is pushed to every player in under a millisecond |

| World | Fighting | Boss |
|---|---|---|
| ![World](docs/screenshot-world.png) | ![Combat](docs/screenshot-combat.png) | ![Boss](docs/screenshot-boss.png) |

## How to play

| Input | Action |
|---|---|
| `W A S D` / arrow keys | Move |
| `J` or `Space` | Sword swing (short arc in front of you) |
| `Shift` | Dodge roll — briefly invulnerable |
| `E` | Open a chest / read the arena gate |
| `Q` | Drink a potion (+45 HP) |
| `Esc` | Pause (also saves) |

On a phone: a thumb stick on the left, Attack / Dodge / Potion buttons on the right. Both
orientations work — landscape widens the world and shrinks the chrome.

### The rules

- Five regions: **Greenreach** (plains), **Whisperwood** (forest), **Sunken Marsh**,
  **Ashen Ruins**, **Ember Reach** — plus Mirror Lake and the arena.
- Five monsters: Mire Slime (hops at you), Grey Wolf (chases, then dashes), Bone Archer
  (kites and shoots), Stone Golem (telegraphed slam), Marsh Wraith (blinks, untouchable
  while fading).
- Kills give XP and gold; levels give **+20 max HP, +2 attack**. One chest per region, two
  of them with permanent upgrades.
- The arena gate opens at **level 4**. The Ember Warden fights in three phases.
- Death costs a quarter of your gold. Progress autosaves every 15 seconds.
- Beating the Warden posts your run to the Hall of Legends — over the socket.

## Architecture

```
                    ┌──────────────────────────────┐
   browser ──HTTP──▶│ Python / FastAPI   :8000     │──┐
      │             │ static files · REST · cache  │  │
      │             └──────────────────────────────┘  │
      │                                               ├──▶ PostgreSQL
      └──WebSocket─▶┌──────────────────────────────┐  │
                    │ Go gateway         :8080     │──┘
                    │ score in · broadcast out     │
                    └──────────────────────────────┘
```

**Why the socket.** Finishing a run over HTTPS means a new TCP connection, a TLS
handshake and a cold serverless invocation before the score lands. Over the socket the
player is already connected, the score is one frame away, and the gateway can push the
updated list to everyone else — no polling, no refresh.

Measured on one 2-core box against the same Postgres:

| | Node + Express (old) | Python + FastAPI | Go gateway |
|---|---|---|---|
| `GET /api/legends` | 121 req/s | **136 req/s** (2 s read cache) | — |
| `GET /` (static) | 125 req/s | 55 req/s | — |
| Score submit | new HTTPS request each time | same | **14 ms over an open socket** |
| Round-trip ping | — | — | **p50 0.52 ms** |
| Memory (RSS) | 115 MB | 107 MB | 16.5 MB |

Read those as ratios from a small sandbox, not as your hosting. The Python API is the
comfortable place to add endpoints; the Go gateway is the one that has to be fast.

### Realtime protocol

JSON over one WebSocket per player (`/ws`). Client → server: `hello`, `ping`, `score`.
Server → client: `leaderboard`, `saved`, `pong`, `error`.

```jsonc
// client, when a run ends
{ "type": "score", "heroName": "Kiran", "level": 7, "runSeconds": 301, "kills": 22 }
// server
{ "type": "saved", "id": 42 }
{ "type": "leaderboard", "rows": [ { "hero_name": "Kiran", "level": 7, "run_seconds": 301, "kills": 22 } ] }
```

Both paths validate identically (name 1–16 characters, level 1–99, run ≤ 24 h, kills ≤
100 000) and rate-limit per IP. If the socket is down the client silently falls back to
`POST /api/legends`, so a run is never lost.

## Deploy targets

| Target | What runs | Live push |
|---|---|---|
| `docker compose` (Caddy + Python + Go) | the whole stack on one origin | **yes** |
| Vercel | `api/index.py` as a function + `public/` on the CDN | no — the client falls back to REST |
| Railway / Render / Fly | both services, `/ws` → Go | yes |

`/api/config` tells the client which world it is in, so the same build works everywhere.

## Run it locally

Needs Python 3.11+, Go 1.23+, and Postgres (Node 18+ only for the engine tests).

```bash
git clone https://github.com/Kiran-mondal/Zen-Drift.git
cd Zen-Drift
python3 -m venv .venv && . .venv/bin/activate
pip install -r backend/requirements-dev.txt
cp .env.example .env          # put your PostgreSQL URL in DATABASE_URL
set -a && . ./.env && set +a

make run    # Python on :8000, Go gateway on :8001
```

Open <http://localhost:8000>. The whole stack in one command with a single origin is
`docker compose up --build` — see [DEPLOY.md](DEPLOY.md).

## Tests

```bash
make test        # all three suites
make test-go     # Go: frame codec, handshake, hub, protocol, validation (13 tests)
make test-py     # Python: routes, validation, limits, static, cache (29 tests)
make test-js     # JavaScript engine: world, combat, AI, boss, save/load (22 tests)
```

## API

| Method | Path | Served by | Notes |
|---|---|---|---|
| `GET` | `/` | Python | The game (embedded in the image) |
| `GET` | `/api/legends` | Python | Top 10, 2 s cache, 120/min per IP |
| `POST` | `/api/legends` | Python | REST fallback, 20/min per IP |
| `GET` | `/api/config` | Python | `{ wsUrl }` — where the socket lives |
| `GET` | `/api/health` | Python | `{ ok, db }` |
| `GET` | `/api/version` | Python | Server, version, uptime |
| `GET` | `/ws` | Go | WebSocket: `hello`, `ping`, `score` |
| `GET` | `/healthz` | Go | `{ ok, db, clients }` |

## Telegram Mini App

The same URL runs inside Telegram: SDK loaded, app expanded, safe areas respected,
vertical swipes off, hero name from the Telegram profile, haptics on swings and level-ups,
back arrow → pause. Setup is in [TELEGRAM.md](TELEGRAM.md).

## Project layout

```
backend/            Python API
  app.py              routes, validation, limiter, static files, read cache
  db.py               psycopg pool, schema, queries
  main.py             entrypoint
  tests/              pytest suite
realtime/           Go gateway
  main.go             config, routes, graceful shutdown
  ws.go               RFC 6455 handshake + frame codec (no dependency)
  hub.go              clients, queues, broadcast
  protocol.go         wire messages
  store.go            Postgres store + validation
public/             the game
  engine/world.js     seeded map, regions, props, chests, collision
  engine/game.js      combat, monster AI, loot, XP, boss, save/load
  render.js           canvas rendering, effects, minimap
  main.js             input, camera, HUD, screens, autosave
  live.js             WebSocket client with REST fallback
  telegram.js         Telegram bridge (no-ops outside Telegram)
test/               JavaScript engine tests
third_party/libpq/  vendored Postgres driver (zero dependencies)
docker-compose.yml, Caddyfile, Makefile, DEPLOY.md
```

## License

MIT — see [LICENSE](LICENSE). Made by Kiran Mondal.
