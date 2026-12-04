# Deploying Zen-Drift

Two services, one origin:

| Service | Language | Port | Role |
|---|---|---|---|
| `backend` | Python / FastAPI | 8080 | game files, REST API, read cache |
| `realtime` | Go | 8080 | WebSocket gateway: score in, leaderboard out |

A reverse proxy puts them behind one HTTPS origin and routes `/ws` to Go. Caddy does that
in the bundled `Caddyfile`; nginx and Traefik work the same way.

## Option 0 — Vercel (API only, no live push)

`api/index.py` is the same FastAPI app as a single serverless function that serves the game
files too. Set `DATABASE_URL` in the project's environment variables and push — Vercel
picks up `vercel.json`.

```jsonc
{
  "version": 2,
  "builds": [
    {
      "src": "api/index.py",
      "use": "@vercel/python",
      "config": { "includeFiles": ["backend/**", "public/**"], "maxLambdaSize": "40mb" }
    }
  ],
  "routes": [{ "src": "/(.*)", "dest": "api/index.py" }]
}
```

That shape is deliberate: the modern `functions` + `rewrites` config failed to build twice
on this project, while the legacy `builds` + `routes` form — the one the earlier Node
deployment used — works. `includeFiles` is what puts `backend/` and `public/` inside the
function bundle; without it the API cannot import the app and the game files 404. **Serverless cannot hold a
WebSocket**, so `/api/config` reports `realtime: false`, the client never opens a socket,
and every score goes through `POST /api/legends`. The game plays identically; you only
lose the live leaderboard push and the sub-millisecond submit.

To get the fast path too, add the Go gateway on any small host and set
`WS_PUBLIC_URL=wss://rt.example.com/ws` on the Vercel project — the client picks it up
from `/api/config` and starts using it automatically.

## Option A — docker compose (full stack, one command)

```bash
DATABASE_URL="postgresql://user:pass@host/db?sslmode=require" \
SITE_ADDRESS="zendrift.example.com" \
docker compose up --build -d
```

- Caddy gets a certificate for `SITE_ADDRESS` automatically (needs ports 80 and 443).
- For local use leave `SITE_ADDRESS` unset — Caddy serves plain HTTP on `localhost:80`.
- The client finds the socket through `/api/config`; with `WS_PUBLIC_URL` empty it uses
  `wss://<host>/ws`, which Caddy forwards to the gateway.

## Option B — two services on a platform (Railway, Render, Fly)

Create both as separate services from this repo:

1. **backend** — Dockerfile `backend/Dockerfile`, env `DATABASE_URL`, health check
   `/api/health`.
2. **realtime** — Dockerfile `realtime/Dockerfile`, env `DATABASE_URL` and
   `ALLOWED_ORIGINS=https://your-domain`, health check `/healthz`.
3. Put both behind one domain with `/ws` → realtime and everything else → backend.
   - Railway: add a custom domain to the backend and a path-based rule, or front both with
     a small Caddy service.
   - Render: use a single Caddy service (Option A) or Render's rewrite rules.
4. If the socket has to live on its own host, set `WS_PUBLIC_URL=wss://rt.example.com/ws`
   on the backend — the client reads it from `/api/config`.

## Option C — one server, both binaries

```bash
# Go gateway
go build -trimpath -ldflags="-s -w" -o zendrift-realtime ./realtime
PORT=8081 DATABASE_URL=… ./zendrift-realtime &

# Python backend
pip install -r backend/requirements.txt
PORT=8080 DATABASE_URL=… WS_PUBLIC_URL=ws://127.0.0.1:8081/ws python backend/main.py &
```

Then put nginx or Caddy in front for TLS. Telegram Mini Apps require HTTPS.

## Environment variables

| Name | Service | Default | Meaning |
|---|---|---|---|
| `DATABASE_URL` | both | — | Postgres. `sslmode` defaults to `require`. |
| `PORT` | both | 8000 / 8080 | HTTP port. |
| `WS_PUBLIC_URL` | backend | empty | Socket URL handed to the client. Empty = same origin `/ws`. |
| `CACHE_SECONDS` | backend | `2` | How long the leaderboard read is cached. `0` disables. |
| `READ_PER_MINUTE` | backend | `120` | Leaderboard reads per IP. |
| `WRITE_PER_MINUTE` | backend | `20` | REST score posts per IP. |
| `ALLOWED_ORIGINS` | realtime | `*` | Comma-separated origins allowed to open a socket. Name yours in production. |
| `REALTIME_ENABLED` | Vercel | `false` | Set `true` once `WS_PUBLIC_URL` points at a live gateway. |
| `STATIC_DIR` | backend | `public/` | Where the game files live. |
| `SCORES_PER_MINUTE` | realtime | `6` | Scores per socket per minute. |

## Notes

- The `legends` table is created on first use by both services — no migration step, and it
  is safe for both to create it.
- The gateway shuts down gracefully on `SIGTERM`; Caddy keeps serving during a restart and
  the client reconnects with exponential backoff.
- `lib/pq` is vendored in `third_party/`, so the Go build needs no module proxy.
- **Vercel is not a target any more** — this repo has no Node function. Deploy the two
  services above and point the domain at them.
