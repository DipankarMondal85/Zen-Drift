# Running ZenDrift as a Telegram Mini App

ZenDrift is a web game first, and a Telegram Mini App second — the same URL works in
both. Inside Telegram it additionally:

- loads the official `telegram-web-app.js` SDK,
- calls `ready()` + `expand()` so the game fills the client,
- paints Telegram's header and background in the game's dark colour,
- respects the client's safe-area insets (notch, status bar),
- turns off vertical swipes so a downward drag mid-fight cannot close the app,
- uses the player's Telegram first name as the default hero name,
- fires haptics: light tap on each swing, success on a level-up or victory, error on death,
- maps Telegram's back arrow to the pause menu, and hides it on the title, death and
  victory screens,
- resizes the canvas when the client viewport changes.

Outside Telegram every one of those is a silent no-op, so the plain web build is
unaffected.

## The bot

`@ZenDrift_bot` — the Mini App opens from this bot. Its menu button (and the
`t.me/ZenDrift_bot/<app>` short link) must point at
`https://zendrift.quarry.dpdns.org/`.

The bot token belongs in Vercel as `TELEGRAM_BOT_TOKEN`; `/api/diag` reports
`telegramVerified: true` when the token is present and shaped like a token, and
`/api/auth/telegram` refuses every request while it is missing.

## 1. You need an HTTPS URL

Telegram only opens Mini Apps over HTTPS with a valid certificate. Your Vercel domain
already qualifies:

```
https://zendrift.quarry.dpdns.org/
```

## 2. Create the bot (once)

1. Open [@BotFather](https://t.me/BotFather) → `/newbot` → pick a name and a username.
2. Keep the token BotFather gives you — it is the only secret involved, and the game does
   not need it (nothing is validated server-side yet).

## 3. Attach the game to the bot

**Option A — menu button (recommended, no code):**

```bash
curl -X POST "https://api.telegram.org/bot<YOUR_TOKEN>/setChatMenuButton" \
  -H "Content-Type: application/json" \
  -d '{"menu_button":{"type":"web_app","text":"Play ZenDrift","web_app":{"url":"https://zendrift.quarry.dpdns.org/"}}}'
```

Open your bot in Telegram and the blue **Play ZenDrift** button sits next to the message
box.

**Option B — a proper Mini App entry in BotFather:**

1. `/newapp` → choose your bot → title `ZenDrift` → description → upload a 640×360
   screenshot → paste the HTTPS URL.
2. `/myapps` → your app → **Set menu button**, or use the `t.me/<bot>/<app>` short link.

## 4. Test it

Open the bot on a phone, tap the menu button, and play. Things worth checking:

- The game fills the screen with no white bars (that is `expand()` + the safe-area vars).
- A downward drag on the game does not close the Mini App.
- The back arrow opens the pause menu; on the title screen it is gone.
- Your Telegram first name is prefilled in **Hero name**.
- Swinging and taking a hit buzz the phone.

## 5. The socket inside Telegram

The mini app opens `wss://<host>/ws` on the same origin, so nothing extra is needed when
Caddy fronts both services. If the gateway lives on its own host, set
`WS_PUBLIC_URL=wss://rt.example.com/ws` on the Python backend — the client reads it from
`/api/config`. Telegram's webview allows WebSockets on HTTPS pages; the connection is
re-established automatically if the client suspends the app.

## 6. Notes and limits

- **No initData validation.** The hero name is taken from the client and the Hall of
  Legends accepts any name. Adding real validation needs the bot token on the server
  (HMAC-SHA256 over `initData`); the token is deliberately not in the repo.
- **Desktop Telegram** has no haptics and no safe-area insets — the game falls back
  cleanly.
- **Old clients** (Bot API < 7.7) ignore `disableVerticalSwipes`; the swipe-to-close
  behaviour stays.
- The game keeps its own dark theme rather than following the Telegram theme, so the
  canvas and the client chrome match.
