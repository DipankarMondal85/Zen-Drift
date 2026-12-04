# Zen Drift

A browser action RPG with an open world, real-time swordplay and a boss waiting at the
end of it. Walk five regions of a hand-built 96×72 tile world, fight five kinds of
monster where you meet them, level up, loot chests, and take on the Ember Warden.

Vanilla JavaScript and the Canvas API on the front end; Node + Express + PostgreSQL
behind it for the Hall of Legends. No frameworks, no build step, no image assets —
every tile and sprite is drawn procedurally.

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
- Killing a monster gives XP and drops gold; sometimes a potion. Gold and XP buy you
  levels: **+20 max HP, +2 attack, a little healing** per level.
- One chest per region. They pay gold, potions, and two of them carry a permanent
  upgrade (+3 attack, +25 max HP).
- The arena gate is sealed until **level 4**. Inside, the Ember Warden fights in three
  phases: charges, ember bursts, and summons wraiths as it burns down.
- Death costs a quarter of your gold and puts you back at camp with 60% health.
- Progress saves automatically every 15 seconds and on pause — Continue on the title
  screen picks up where you left off. Beating the Warden posts your run to the
  Hall of Legends.

## Telegram Mini App

The same URL runs inside Telegram as a Mini App: it loads the official SDK, expands to
fill the client, matches Telegram's header colour, respects safe-area insets, disables
vertical swipes, prefills the hero name from the player's Telegram profile, fires
haptics on swings, level-ups and deaths, and maps the back arrow to the pause menu.
Outside Telegram every one of those is a silent no-op.

Setup — BotFather, the menu button, and the exact `curl` to attach the game — is in
[TELEGRAM.md](TELEGRAM.md).

## Run it locally

```bash
git clone https://github.com/Kiran-mondal/Zen-Drift.git
cd Zen-Drift
npm install
cp .env.example .env     # then put your PostgreSQL URL in .env
npm run dev              # http://localhost:3000
```

The `legends` table is created on first use, so there is no migration step. SSL is on by
default because Neon requires it; a local or Docker PostgreSQL needs `?sslmode=disable`
on the end of `DATABASE_URL`. More detail in [SETUP.md](SETUP.md).

Without a database the game still plays — only the Hall of Legends stays empty.

## Tests

```bash
npm test
```

22 tests drive the real engine under Node: world determinism and layout, tile collision,
the attack arc (hits in front, misses behind), one-hit-per-swing, kill → XP → level up,
invulnerability frames, dodge, potions, death and revival, slime aggro, archer arrows, the
level-4 gate, the boss fight and victory, chest payouts, save/load round-trips, plus a
4000-frame fuzz run with random input.

## API

| Method | Path | Notes |
|---|---|---|
| `GET` | `/` | The game |
| `POST` | `/api/legends` | `{ heroName, level, runSeconds, kills }`, 20/min |
| `GET` | `/api/legends` | Top 10 by run time |
| `GET` | `/api/health` | Database reachability |

## Project layout

```
api/index.js          Express app: static files + Hall of Legends
server.js             Local entry point (calls app.listen)
public/engine/world.js  Seeded map: regions, props, chests, collision
public/engine/game.js   Rules: hero, combat, monster AI, loot, XP, boss, save/load
public/render.js        Canvas rendering: tiles, sprites, effects, minimap
public/main.js          Input, camera, HUD, screens, autosave
public/telegram.js      Optional Telegram Mini App bridge (no-ops outside Telegram)
public/index.html       HUD, title, pause, death and victory screens
public/style.css        Dark ember-and-moss theme, mobile first
test/engine.test.mjs    The 22 engine tests
vercel.json             Serverless deploy config
```

## Deploying

Any Node host works. On Vercel the repo deploys as-is: `vercel.json` sends every route to
`api/index.js`, which serves the static game and the API. Set `DATABASE_URL` in the project
environment variables (Neon's free tier is enough).

## License

MIT — see [LICENSE](LICENSE). Made by Kiran Mondal.
