# ZenDrift

**An open-world action RPG that runs in a browser tab.**

![ZenDrift gameplay](docs/gameplay.gif)

## The pitch

- **Five regions.** Plains, forest, marsh, ruins, ember. One continuous map.
- **Five monsters.** Slime hops · wolf dashes · archer kites · golem slams · wraith blinks.
- **One boss.** Three phases. The gate opens at level 4.
- **Real combat.** Sword arcs, dodge i-frames, knockback, damage numbers.
- **Zero assets.** Every tile and sprite is drawn in code.
- **Three languages.** JavaScript game · Python API · Go socket.

## Controls

| Move | Attack | Dodge | Chest | Potion | Pause |
|---|---|---|---|---|---|
| `WASD` / arrows | `J` / `Space` | `Shift` | `E` | `Q` | `Esc` |

Phone: a thumb stick on the left, Attack / Dodge / Potion on the right — every one of them
a separate button you can drag wherever your thumbs want it (**Move buttons**, saved per
device). Portrait and landscape both work, and the minimap sits top-right on phones.

## Three languages, three jobs

| Layer | Language | Why |
|---|---|---|
| Game + UI | **JavaScript** | has to run in the browser |
| API + files | **Python** · FastAPI | the comfortable place for endpoints |
| In-game socket | **Go** | 0.5 ms round trip for scores |

## Environment

**One variable is required.** Everything else has a working default.

| Variable | Service | Default | What it does |
|---|---|---|---|
| `DATABASE_URL` | both | — | Postgres. **Required** for the Hall of Legends; without it the game still plays. |
| `WS_PUBLIC_URL` | Python | empty | Socket URL handed to the browser. Empty = same origin `/ws`. |
| `PORT` | each | 8000 / 8001 | HTTP port. A host injects its own. |
| `ALLOWED_ORIGINS` | Go | any | Comma-separated origins allowed to open a socket. |
| `SCORES_PER_MINUTE` | Go | 6 | Scores per socket per minute. |
| `CACHE_SECONDS` | Python | 2 | Leaderboard read cache. `0` disables. |
| `READ_PER_MINUTE` | Python | 120 | Leaderboard reads per IP. |
| `WRITE_PER_MINUTE` | Python | 20 | REST score posts per IP. |
| `STATIC_DIR` | Python | `public/` | Where the game files live. |
| `REALTIME_ENABLED` | Vercel | false | Turn on once `WS_PUBLIC_URL` points at a live gateway. |

```bash
# local: this is the whole .env
DATABASE_URL=postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable
WS_PUBLIC_URL=ws://localhost:8001/ws
```

`sslmode` defaults to `require` (Neon, RDS, Supabase) — a local database needs `?sslmode=disable`.
The two services cannot share one `PORT`, so start them on different ports (below).

## Run it

```bash
pip install -r backend/requirements-dev.txt

# terminal 1 — realtime gateway
go build -o zendrift-realtime ./realtime
PORT=8001 ALLOWED_ORIGINS='*' ./zendrift-realtime

# terminal 2 — backend + game
PORT=8000 WS_PUBLIC_URL=ws://localhost:8001/ws python -m backend.main
```

Open <http://localhost:8000>. Without the gateway the game still runs — scores go over REST.

Deploy → [DEPLOY.md](DEPLOY.md) · Telegram → [TELEGRAM.md](TELEGRAM.md)

```bash
go test ./realtime/...        # gateway
python -m pytest backend/tests -q   # API
node --test test/             # game engine
```

![Boss fight](docs/screenshot-boss.png)

| Phone | Landscape |
|---|---|
| ![Portrait](docs/screenshot-mobile.png) | ![Landscape](docs/screenshot-landscape.png) |

MIT · by Kiran Mondal
