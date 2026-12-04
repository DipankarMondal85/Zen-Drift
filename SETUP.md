# Zen Drift — local setup

## 1. Requirements

- **Go 1.23+** to build the server (`go version`)
- **PostgreSQL 14+** for the Hall of Legends — Neon, Supabase, a local install, or Docker:
  `docker run -d --name zendrift-db -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:16`
- **Node 18+** only if you want to run the JavaScript engine tests

The game itself needs no database: without `DATABASE_URL` it plays and only the leaderboard
is disabled.

## 2. Build and configure

```bash
cp .env.example .env      # then edit DATABASE_URL
set -a && . ./.env && set +a

make build                # -> ./zendrift, ~10 MB, game embedded
make run                  # PORT=3000
```

Or without make:

```bash
go build -o zendrift .
DATABASE_URL="postgresql://…" PORT=3000 ./zendrift
```

SSL defaults to `require`, which is what Neon needs. A local or Docker Postgres usually has
SSL off — add `?sslmode=disable` to the URL in that case.

## 3. Tests

```bash
make test         # both suites
go test ./...     # Go: routes, validation, rate limits, static files
node --test test/ # JS engine: 22 tests, no dependencies to install
```

## 4. Endpoints

| Method | Path | Notes |
|---|---|---|
| `GET` | `/` | Game page |
| `POST` | `/api/legends` | `{ heroName, level, runSeconds, kills }`, 20/min |
| `GET` | `/api/legends` | Top 10 runs, 120/min |
| `GET` | `/api/health` | `{ ok, db }` |
| `GET` | `/api/version` | Server kind, Go version, uptime |

## 5. Deploying

See [DEPLOY.md](DEPLOY.md) — Docker, Railway, Render, Fly, or a bare server. Vercel is no
longer a supported target: this repo has no Node function any more.

## 6. Tuning

- `public/engine/game.js` — `PLAYER` (speed, attack range, cooldowns), `MONSTERS` (HP,
  damage, speed, aggro, XP), `BOSS_LEVEL_GATE`.
- `public/engine/world.js` — `MAP_W`/`MAP_H`, the `REGIONS` table, chest and spawn tables.
- `main.go` — `PORT`, and the rate limits via `WRITE_PER_MINUTE` / `READ_PER_MINUTE`.

After changing the engine, run `node --test test/` — it covers the attack arc, the level
gate, the boss fight, save/load and a 4000-frame fuzz run.
