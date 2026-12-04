# Emberfall — local setup

## 1. Requirements

- Node.js 18 or newer
- PostgreSQL 14 or newer — a free [Neon](https://neon.tech) database, a local install, or
  Docker:
  `docker run -d --name emberfall-db -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:16`

The game itself needs no database. Only the Hall of Legends does.

## 2. Install and configure

```bash
npm install
cp .env.example .env
```

Edit `.env`:

```
DATABASE_URL=postgresql://user:password@host:5432/dbname
PORT=3000
```

SSL is enabled by default, which is what Neon needs. A local or Docker PostgreSQL usually
has SSL switched off and the connection then fails with
`The server does not support SSL connections`; add `?sslmode=disable` to the URL in that
case. `api/index.js` reads that flag and turns SSL off for the connection.

## 3. Run

```bash
npm run dev
```

Open <http://localhost:3000>. The `legends` table is created on the first request that
touches the database.

## 4. Tests

```bash
npm test
```

The suite imports `public/engine/*.js` directly — no database, no browser.

## 5. Endpoints

| Method | Path | Notes |
|---|---|---|
| `GET` | `/` | Game page |
| `POST` | `/api/legends` | `{ heroName, level, runSeconds, kills }`, 20 requests/min |
| `GET` | `/api/legends` | Top 10 runs |
| `GET` | `/api/health` | `{ ok, db }` |

With no `DATABASE_URL` the game serves normally, `GET /api/legends` returns `[]` and the
victory screen says the Hall could not be reached.

## 6. Deploying

- **Vercel:** import the repo, set `DATABASE_URL`, deploy. `vercel.json` routes everything
  to `api/index.js`, which serves both the static game and the API.
- **Any Node host:** `npm install && npm start`, with `DATABASE_URL` and `PORT` set.

## 7. Tuning the game

The knobs live in two places:

- `public/engine/game.js` — `PLAYER` (speed, attack range, cooldowns, heal amount),
  `MONSTERS` (per-type HP, damage, speed, aggro radius, XP), `BOSS_LEVEL_GATE`.
- `public/engine/world.js` — `MAP_W`/`MAP_H`, the `REGIONS` table (position and base tile of
  each area), and the chest and spawn tables inside `generateWorld()`.

After changing either file, run `npm test` — the suite covers the attack arc, the level
gate and the boss fight, so it catches most balance mistakes that break the rules.
