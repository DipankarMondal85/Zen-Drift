# Zen Drift

A browser action RPG with an open world, real-time swordplay and a boss waiting at the end
of it. Walk five regions of a 96×72 tile world, fight five kinds of monster where you meet
them, level up, loot chests, and take on the Ember Warden.

**Hybrid on purpose:** the game engine is JavaScript (Canvas, no framework, no build step),
the server is Go (one static binary with the whole game embedded), and Postgres holds the
Hall of Legends.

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

On a phone: a thumb stick on the left, Attack / Dodge / Potion buttons on the right.

**Both orientations work.** Portrait gives a tall view; landscape widens the world and
shrinks the chrome — compact HUD, smaller thumb controls, a two-column title card that
fits above the fold, and the minimap steps aside so nothing sits under your thumb.

| Portrait | Landscape |
|---|---|
| ![Portrait](docs/screenshot-mobile.png) | ![Landscape](docs/screenshot-landscape.png) |

### The rules

- One continuous world, five regions: **Greenreach** (plains), **Whisperwood** (forest),
  **Sunken Marsh**, **Ashen Ruins** and **Ember Reach** — plus Mirror Lake and the arena.
- Five monsters: Mire Slime (hops at you), Grey Wolf (chases, then dashes), Bone Archer
  (keeps its distance and shoots), Stone Golem (slow, telegraphed slam), Marsh Wraith
  (blinks and is untouchable while it fades).
- Killing a monster gives XP and drops gold; sometimes a potion. Levels give **+20 max HP,
  +2 attack**, and a little healing.
- One chest per region: gold, potions, and two permanent upgrades.
- The arena gate is sealed until **level 4**. Inside, the Ember Warden fights in three
  phases: charges, ember bursts, and summons wraiths as it burns down.
- Death costs a quarter of your gold and puts you back at camp with 60% health.
- Progress saves automatically every 15 seconds and on pause. Beating the Warden posts your
  run to the Hall of Legends.

## Run it locally

Needs Go 1.23+ (and Node 18+ only if you want to run the engine tests).

```bash
git clone https://github.com/Kiran-mondal/Zen-Drift.git
cd Zen-Drift
cp .env.example .env          # put your PostgreSQL URL in DATABASE_URL
set -a && . ./.env && set +a
make run                      # builds ./zendrift and serves http://localhost:3000
```

`make build` alone produces a single ~10 MB binary with the game inside it. Full deployment
options (Docker, Railway, Render, Fly, a bare VPS) are in [DEPLOY.md](DEPLOY.md).

## Architecture

```
browser ──HTTP──> Go binary ──sql──> PostgreSQL
   │                 │
   │                 └─ embeds public/ at compile time (//go:embed)
   └─ game engine: pure JS modules, unit tested under Node
```

Why this split:

- **Game → JavaScript.** It has to run in the browser, and the engine is DOM-free so the
  same code runs under `node --test`.
- **Server → Go.** It is three endpoints and a static file server: a single binary starts in
  milliseconds, has no runtime to patch, and holds a small, flat memory footprint.
- **Data → Postgres.** The leaderboard is the only shared state.

Measured on the same 2-core box, same database, 3000 requests at 50 concurrent:

| | Node + Express | Go |
|---|---|---|
| `GET /api/legends` | 121 req/s | 207 req/s |
| `GET /` (static) | 125 req/s | 343 req/s |
| Memory (RSS) | 115 MB | 16.5 MB |
| Artefact | `node_modules` + Node runtime | one 9.6 MB binary |

The absolute numbers are a small sandbox, not a benchmark of your hosting; the ratios and
the memory figure are what carry over.

## Tests

```bash
make test        # Go handler tests + JavaScript engine tests
go test ./...    # API: routes, validation, rate limits, static files, DSN handling
node --test test/  # engine: world, collision, combat, AI, boss, save/load (22 tests)
```

## API

| Method | Path | Notes |
|---|---|---|
| `GET` | `/` | The game (embedded) |
| `POST` | `/api/legends` | `{ heroName, level, runSeconds, kills }`, 20/min per IP |
| `GET` | `/api/legends` | Top 10 by run time, 120/min per IP |
| `GET` | `/api/health` | `{ ok, db }` |
| `GET` | `/api/version` | Server kind, Go version, uptime |

## Telegram Mini App

The same URL runs inside Telegram: the SDK is loaded, the app expands to fill the client,
colours and safe-area insets are matched, vertical swipes are disabled, the hero name is
prefilled from the Telegram profile, haptics fire on swings and level-ups, and the back
arrow opens the pause menu. Outside Telegram every one of those is a silent no-op.

Setup — BotFather, the menu button, and the exact `curl` — is in [TELEGRAM.md](TELEGRAM.md).

## Project layout

```
main.go                 entrypoint: embed public/, serve, graceful shutdown
internal/api/api.go     routes, static handler, JSON, logging, security headers
internal/api/legends.go Postgres store + input validation
internal/api/limiter.go per-IP rate limiter
internal/api/*_test.go  handler and unit tests
public/engine/world.js  seeded map, regions, props, chests, collision
public/engine/game.js   combat, monster AI, loot, XP, boss, save/load
public/render.js        canvas rendering, effects, minimap
public/main.js          input, camera, HUD, screens, autosave
public/telegram.js      optional Telegram bridge (no-ops outside Telegram)
test/engine.test.mjs    the JavaScript engine tests
third_party/libpq/      vendored Postgres driver (zero dependencies)
Dockerfile, Makefile, DEPLOY.md
```

## License

MIT — see [LICENSE](LICENSE). Made by Kiran Mondal.
