"""Entrypoint: build the store, then serve the app with uvicorn."""

from __future__ import annotations

import logging
import os

import uvicorn

from .app import create_app
from .db import LazyStore

log = logging.getLogger("zendrift")


def build_app():
    store = None
    dsn = os.getenv("DATABASE_URL", "").strip()
    if dsn:
        cache_seconds = float(os.getenv("CACHE_SECONDS", "2"))
        store = LazyStore(dsn, cache_seconds=cache_seconds)
        log.info("Postgres configured (cache %ss, connect on first use)", cache_seconds)
    else:
        log.warning("DATABASE_URL is not set — the Hall of Legends stays empty")

    # A socket needs somewhere to live. Without WS_PUBLIC_URL this server has
    # no /ws of its own, so the client is told the truth and never opens one;
    # REALTIME_ENABLED=true says a proxy in front is holding /ws for us.
    ws_url = os.getenv("WS_PUBLIC_URL", "").strip()
    flag = (os.getenv("REALTIME_ENABLED") or "").strip().lower()
    realtime = (flag not in ("false", "0", "no")) if flag else bool(ws_url)

    return create_app(
        store=store,
        static_dir=os.getenv("STATIC_DIR") or None,
        ws_url=ws_url,
        realtime=realtime,
        read_per_minute=int(os.getenv("READ_PER_MINUTE", "120")),
        write_per_minute=int(os.getenv("WRITE_PER_MINUTE", "20")),
        bot_token=os.getenv("TELEGRAM_BOT_TOKEN", ""),
    )


app = build_app()


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s %(message)s")
    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", "8000")), log_level="info")
