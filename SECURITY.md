# Security and data handling

What ZenDrift stores, what protects it, and what it deliberately does not do. Nothing in
this file is shown inside the game — the player never sees a banner, a cookie notice or a
login wall.

## What is stored

| Data | Where | Why |
|---|---|---|
| Run progress (level, HP, position, gold, kills, chests opened) | `saves` table, keyed by `tg:<telegram id>` or `dev:<random id>` | so a run survives a reload, and a Telegram user keeps it across devices |
| Hall of Legends entries (player name, level, run time, kills) | `legends` table | the public leaderboard |
| Player name, device id | the browser's `localStorage` | prefills the name field, keeps the layout |

No email, no password, no phone number, no payment data. There is no login and no account
system: the identity is a Telegram user id when the game runs inside Telegram, otherwise a
random id generated in the browser.

## What protects it

- **HTTPS everywhere.** Vercel terminates TLS; the client never talks plain HTTP.
- **Parameterised SQL.** Every query is parameterised (`psycopg` on the Python side,
  `lib/pq` on the Go side). No string-built SQL anywhere.
- **Input validation.** Player ids must match `^(tg|dev):[A-Za-z0-9_-]{1,64}$`; names are
  length-checked, control characters stripped and HTML-escaped; numbers are range-checked;
  request bodies are capped (8 KB for a leaderboard entry, 16 KB for a save).
- **Rate limits.** Per IP: 120 reads and 20 writes a minute on the API, 6 scores a minute
  per socket on the gateway.
- **Telegram identity is verified.** Inside Telegram every save request carries the
  signed `initData`; the server checks the HMAC-SHA256 signature with the bot token, reads
  the user id from *that* payload, and refuses a save that belongs to anyone else (401/403).
  Set `TELEGRAM_BOT_TOKEN` on the server to switch it on.
- **Security headers on every response.** A strict `Content-Security-Policy` (self, plus
  telegram.org for the SDK), `nosniff`, a referrer policy and a permissions policy that
  turns off camera, microphone and location.
- **No secrets in the client.** The only thing the browser is told is where the socket
  lives (`/api/config`). `DATABASE_URL` stays in the server environment.
- **Small surface.** No file uploads, no user-generated HTML, no third-party scripts except
  Telegram's own SDK, no cookies.
- **Recovery over failure.** If the database is unreachable the API answers 503 in
  milliseconds rather than hanging, and reconnects on its own.

## Known limits — stated plainly

1. **Verification is only as good as the token.** With `TELEGRAM_BOT_TOKEN` unset the
   server cannot verify anything and falls back to the id the page sends. Check
   `/api/version` → `telegramVerified: true` to confirm it is on.
2. **Browser saves are per-device and unauthenticated.** A `dev:` save is protected only by
   its random id, which is 32 hex characters. A `tg:` save always needs a valid signature.
3. **The leaderboard is client-trusted.** A determined player can post an impossible run
   time. There is no server-side replay check.
4. **Rate limits are per instance.** On serverless they reset with a cold start; they stop
   accidents, not attacks.
5. **Deployment protection is off.** Old deployment URLs stay reachable until they are
   deleted in Vercel.

## Reporting a problem

Open an issue at <https://github.com/Kiran-mondal/Zen-Drift/issues> with the steps to
reproduce. Please do not test against the live site with automated tools; a local copy
behaves the same.
