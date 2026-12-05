# Deploying ZenDrift

Two pieces, and only the first is required:

| Piece | Language | Role |
|---|---|---|
| backend | Python · FastAPI | serves the game, the REST API, the read cache |
| realtime gateway | Go | WebSocket: score in, leaderboard out (optional) |

## Vercel (what this repo is set up for)

The repo deploys as-is. `vercel.json` sends every path to `api/index.py`, which is the same
FastAPI app as a serverless function, with `public/` and `backend/` bundled into it.

1. Import the repository in Vercel (framework preset: **Other**).
2. Set `DATABASE_URL` in **Settings → Environment Variables**.
3. Deploy. Check `/api/health` → `{"ok":true,"db":true}`.

That is the whole setup. Two things to know:

- **No live push on Vercel.** Serverless cannot hold a WebSocket, so `/api/config` reports
  `realtime: false`, the client never opens a socket, and every score saves over
  `POST /api/legends`. Nothing is lost; it just is not instant.
- The `vercel.json` shape is the legacy `builds` + `routes` form on purpose — the modern
  `functions` + `rewrites` config failed to build on this project.

## Adding the realtime gateway

Any small host that keeps a process alive (Railway, Render, Fly, a VPS) can run the Go
service. Then point the backend at it:

```bash
# on the host
go build -trimpath -ldflags="-s -w" -o zendrift-realtime ./realtime
PORT=8080 DATABASE_URL="postgresql://…?sslmode=require" ALLOWED_ORIGINS=https://your-domain ./zendrift-realtime
```

Then in Vercel set `WS_PUBLIC_URL=wss://rt.your-domain/ws` and redeploy. `/api/config` starts
returning `realtime: true` and the client switches over with no code change.

The gateway needs the same `DATABASE_URL` as the backend — it writes the scores the backend
reads.

## Everything on one server

```bash
# gateway
go build -o zendrift-realtime ./realtime
PORT=8001 DATABASE_URL=… ALLOWED_ORIGINS=https://your-domain ./zendrift-realtime &

# backend + game
pip install -r backend/requirements.txt
PORT=8000 DATABASE_URL=… WS_PUBLIC_URL=wss://your-domain/ws python -m backend.main &
```

Put nginx or Caddy in front for TLS, with `/ws` proxied to the gateway and everything else to
the backend. Telegram Mini Apps require HTTPS.

## Environment variables

| Name | Service | Default | Meaning |
|---|---|---|---|
| `DATABASE_URL` | both | — | Postgres. `sslmode` defaults to `require`; a local server needs `?sslmode=disable`. |
| `PORT` | each | 8000 / 8080 | HTTP port. A host injects its own. |
| `WS_PUBLIC_URL` | backend | empty | Socket URL handed to the client. Empty = same origin `/ws`. |
| `CACHE_SECONDS` | backend | `2` | Leaderboard read cache. `0` disables. |
| `READ_PER_MINUTE` | backend | `120` | Leaderboard reads per IP. |
| `WRITE_PER_MINUTE` | backend | `20` | REST score posts per IP. |
| `STATIC_DIR` | backend | `public/` | Where the game files live. |
| `REALTIME_ENABLED` | Vercel | `false` | Set `true` once `WS_PUBLIC_URL` points at a live gateway. |
| `ALLOWED_ORIGINS` | gateway | `*` | Comma-separated origins allowed to open a socket. Name yours in production. |
| `SCORES_PER_MINUTE` | gateway | `6` | Scores per socket per minute. |

## Notes

- The `legends` table is created on first use by both services; there is no migration step.
- If the database is down, the API answers **503** in milliseconds (5 s cooldown between
  reconnect attempts) instead of hanging, and recovers on its own when it comes back.
- The gateway shuts down gracefully on `SIGTERM`; the client reconnects with backoff.
- `lib/pq` is vendored in `third_party/`, so the Go build needs no module proxy.

## Keeping the free gateway awake

A free Render web service stops after **15 minutes without traffic**, and the next
player then waits 30–60 seconds for it to wake. While somebody is connected to the
socket the service counts as busy, so this only bites the first player after a quiet
spell.

The repository carries a scheduled workflow that fixes this for nothing:

1. Deploy the gateway (see above) and note its health URL, for example
   `https://zendrift-gateway.onrender.com/healthz`.
2. GitHub → **Settings → Secrets and variables → Actions → New repository secret**
   → name `WS_HEALTH_URL`, value that URL.
3. Nothing else. `.github/workflows/keepalive.yml` calls it every ten minutes, so
   the service never sees fifteen idle minutes.

Two limits worth knowing: GitHub runs schedules on a best-effort basis (a run can be
a few minutes late, which is fine at a fifteen minute window), and it disables a
schedule in a public repository after 60 days without commits — any push restarts it.

If you would rather not depend on GitHub, the same thing works from a free pinger
such as cron-job.org: create a job for the health URL, every 10 minutes, and it does
the same job.

Only when you want zero cold starts is a paid plan needed (Render Starter). Docker
makes no difference to the sleep policy either way.
