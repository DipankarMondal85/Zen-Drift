# ZenDrift 🇮🇳

**An open-world action RPG that runs in a browser tab — and as a Telegram Mini App.**

[![Play ZenDrift](docs/gameplay.gif)](https://zendrift.quarry.dpdns.org/)

**Play:** <https://zendrift.quarry.dpdns.org/>

## The pitch

- **Five regions.** Plains, forest, marsh, ruins, ember. One continuous map.
- **Five monsters.** Slime hops · wolf dashes · archer kites · golem slams · wraith blinks.
- **One boss.** Three phases. The gate opens at level 4.
- **Real combat.** Sword arcs, dodge i-frames, knockback, damage numbers.
- **Zero assets.** Every tile and sprite is drawn in code.
- **Progress follows you.** Saved on the device; inside Telegram, saved to your account.

## Controls

| Move | Attack | Dodge | Chest | Potion | Pause |
|---|---|---|---|---|---|
| `WASD` / arrows | `J` / `Space` | `Shift` | `E` | `Q` | `Esc` |

On a phone: thumb stick on the left, Attack / Dodge / Potion on the right. Tap **Move
buttons** to drag each control wherever your thumbs want it — the arrangement is kept per
device. Portrait and landscape both work.

## Screens

| | |
|---|---|
| ![Title](docs/screenshot-title.png) | ![Boss fight](docs/screenshot-boss.png) |
| ![Phone](docs/screenshot-mobile.png) | ![Landscape](docs/screenshot-landscape.png) |

## Project structure

```
public/                 the game — everything the browser runs
  index.html            page, HUD, screens, metadata
  style.css             layout, controls, landscape rules
  main.js               boot, input, save, screen flow
  render.js             canvas renderer, camera, minimap
  live.js               realtime channel (WebSocket, REST fallback)
  telegram.js           Mini App bridge (haptics, back button, profile)
  engine/world.js       seeded map, regions, collision
  engine/game.js        combat, monster AI, loot, levelling, boss
  og-image.png          link preview

backend/                the API — Python + FastAPI
  app.py                routes, validation, rate limits, static files
  db.py                 Postgres pool, queries, lazy reconnect
  main.py               server entrypoint
  tests/                API tests

realtime/               the in-game fast path — Go
  main.go hub.go ws.go protocol.go store.go limiter.go

api/index.py            serverless entrypoint used by Vercel
test/                   game-engine tests (Node)
docs/                   screenshots used by this file
```

## Built with

| Layer | Language | Job |
|---|---|---|
| Game + UI | JavaScript (Canvas) | runs in the browser |
| API + files | Python · FastAPI | endpoints, saves, Hall of Legends |
| In-game socket | Go | sub-millisecond score and save path |

## Licence and credits

MIT © [Kiran Mondal](https://github.com/Kiran-mondal) — see [LICENSE](LICENSE).

Made in India 🇮🇳

- **Security and data handling:** [SECURITY.md](SECURITY.md)
- **How it is built:** [DESIGN.md](DESIGN.md)
- **Deployment:** [DEPLOY.md](DEPLOY.md) · **Telegram setup:** [TELEGRAM.md](TELEGRAM.md)
