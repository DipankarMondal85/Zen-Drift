"""Vercel entrypoint.

Vercel runs this as one Python serverless function. It is the same FastAPI app
the Docker backend serves, so the API behaves identically — the only difference
is that serverless cannot hold a WebSocket, so the realtime gateway is skipped
and the client falls back to REST (it does that automatically when
`/api/config` reports `realtime: false`).
"""

from __future__ import annotations

import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
if ROOT not in sys.path:
    sys.path.insert(0, ROOT)

from backend.app import create_app  # noqa: E402
from backend.db import LazyStore  # noqa: E402


def build():
    dsn = os.getenv("DATABASE_URL", "").strip()
    store = None
    if dsn:
        store = LazyStore(dsn, cache_seconds=float(os.getenv("CACHE_SECONDS", "2")))

    return create_app(
        store=store,
        static_dir=os.path.join(ROOT, "public"),
        ws_url=os.getenv("WS_PUBLIC_URL", "").strip(),
        read_per_minute=int(os.getenv("READ_PER_MINUTE", "120")),
        write_per_minute=int(os.getenv("WRITE_PER_MINUTE", "20")),
        realtime=os.getenv("REALTIME_ENABLED", "false").lower() not in ("false", "0", "no"),
        bot_token=os.getenv("TELEGRAM_BOT_TOKEN", ""),
    )


app = build()
