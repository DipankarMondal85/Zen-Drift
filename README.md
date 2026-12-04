# Zen Drift

**An open-world action RPG that runs in a browser tab.**

![Zen Drift gameplay](docs/gameplay.gif)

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

Phone: thumb stick + three buttons. Portrait and landscape both work.

## Three languages, three jobs

| Layer | Language | Why |
|---|---|---|
| Game + UI | **JavaScript** | has to run in the browser |
| API + files | **Python** · FastAPI | the comfortable place for endpoints |
| In-game socket | **Go** | 0.5 ms round trip for scores |

## Run it

```bash
pip install -r backend/requirements-dev.txt
cp .env.example .env && set -a && . ./.env && set +a
make run          # → http://localhost:8000
```

Deploy → [DEPLOY.md](DEPLOY.md) · Telegram → [TELEGRAM.md](TELEGRAM.md) · Tests → `make test`

![Boss fight](docs/screenshot-boss.png)

| Phone | Landscape |
|---|---|
| ![Portrait](docs/screenshot-mobile.png) | ![Landscape](docs/screenshot-landscape.png) |

MIT · by Kiran Mondal
