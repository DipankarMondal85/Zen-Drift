"""Entrypoint: build the store, then serve the app with uvicorn."""

from __future__ import annotations

import logging
import os

import uvicorn

from app import CachedStore, create_app
from db import PostgresStore

log = logging.getLogger("zendrift")


def build_app():
    store = None
    dsn = os.getenv("DATABASE_URL", "").strip()
    if dsn:
        try:
            store = PostgresStore(dsn)
            cache_seconds = float(os.getenv("CACHE_SECONDS", "2"))
            if cache_seconds > 0:
                store = CachedStore(store, ttl=cache_seconds)
            log.info("connected to Postgres (cache %ss)", cache_seconds)
        except Exception as exc:  # noqa: BLE001 - the game still serves without it
            log.error("database unavailable, leaderboard disabled: %s", exc)
    else:
        log.warning("DATABASE_URL is not set — the Hall of Legends stays empty")

    return create_app(
        store=store,
        static_dir=os.getenv("STATIC_DIR") or None,
        ws_url=os.getenv("WS_PUBLIC_URL", "").strip(),
        read_per_minute=int(os.getenv("READ_PER_MINUTE", "120")),
        write_per_minute=int(os.getenv("WRITE_PER_MINUTE", "20")),
    )


app = build_app()


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s %(message)s")
    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", "8000")), log_level="info")
