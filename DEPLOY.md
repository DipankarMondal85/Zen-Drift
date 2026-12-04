# Deploying Zen Drift

The app is a **single Go binary** with the whole game embedded in it. No Node runtime, no
`node_modules`, no static file upload — one process serves the game and the API.

```
go build -trimpath -ldflags="-s -w" -o zendrift .   # ~10 MB, no dependencies
DATABASE_URL=postgres://… PORT=8080 ./zendrift
```

Without `DATABASE_URL` the game still plays; only the Hall of Legends is disabled.

## Option A — Docker (works on Railway, Render, Fly, a VPS, anything)

```bash
docker build -t zen-drift .
docker run -p 8080:8080 \
  -e DATABASE_URL="postgresql://user:pass@host/db?sslmode=require" \
  zen-drift
```

Open <http://localhost:8080>.

## Option B — Railway

1. **New Project → Deploy from GitHub repo** → pick `Zen-Drift`.
2. Railway detects the `Dockerfile` and builds it.
3. Add the variable `DATABASE_URL` (Neon connection string, keep `?sslmode=require`).
4. **Settings → Networking → Generate Domain**. Railway injects `PORT` itself.
5. Health check path: `/api/health` — it answers `{"ok":true,"db":true}` when the
   database is reachable.

## Option C — Render

- **New → Web Service** → repo → *Runtime: Docker*.
- Env var `DATABASE_URL`, health check `/api/health`, port `8080`.

## Option D — Fly.io

```bash
fly launch --no-deploy --dockerfile Dockerfile
fly secrets set DATABASE_URL="postgres://…?sslmode=require"
fly deploy
```

## Option E — a plain server

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o zendrift .
scp zendrift user@host:/srv/zen-drift/
ssh user@host 'cd /srv/zen-drift && DATABASE_URL=… PORT=8080 ./zendrift'
```

Put nginx or Caddy in front for TLS — Telegram Mini Apps require HTTPS.

## What about Vercel?

This repo no longer has a Node function, so **Vercel is not a supported target any more**.
The previous Vercel deployment stays online as-is (frozen at its last build) until you
point the domain at the new host:

1. Deploy the binary somewhere above and give it a domain.
2. In Vercel, remove the custom domain from the project (Settings → Domains).
3. Add that domain to the new host and point DNS at it.

If you would rather stay on Vercel, the alternative is Vercel's Go function runtime
(`api/*.go` + `public/` served statically), which is a different shape from this binary —
say so and it can be added as a second entrypoint.

## Environment variables

| Name | Default | Meaning |
|---|---|---|
| `DATABASE_URL` | — | Postgres connection string. `sslmode` defaults to `require`. |
| `PORT` | `3000` | HTTP port. |
| `WRITE_PER_MINUTE` | `20` | Score submissions allowed per IP per minute. |
| `READ_PER_MINUTE` | `120` | Leaderboard reads allowed per IP per minute. |

## Notes

- The schema (`legends`) is created on startup, and again automatically if the first
  attempt failed — no migration step.
- `lib/pq` is vendored under `third_party/` so the build needs no module proxy. To use the
  public proxy instead, delete the `replace` line in `go.mod` and `third_party/`, then run
  `go mod tidy`.
- Graceful shutdown on `SIGTERM` (Railway, Render and Fly all send it).
