"""Postgres access for the Zen Drift backend.

One connection pool, three statements. The schema is created on first use and
retried if the database was asleep (Neon suspends idle projects).
"""

from __future__ import annotations

import logging
import threading
import time
from urllib.parse import parse_qsl, urlencode, urlsplit, urlunsplit

import psycopg
from psycopg_pool import ConnectionPool

from app import Entry

log = logging.getLogger("zendrift.db")

SCHEMA = """
CREATE TABLE IF NOT EXISTS legends (
    id SERIAL PRIMARY KEY,
    hero_name VARCHAR(40) NOT NULL,
    level INTEGER NOT NULL,
    run_seconds INTEGER NOT NULL,
    kills INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)
"""


def normalize_dsn(raw: str) -> str:
    """Keep libpq's parsing, but make the SSL default explicit.

    Hosted Postgres (Neon, Supabase, RDS) needs TLS; a local or Docker database
    usually does not, and says so with ?sslmode=disable.
    """
    raw = (raw or "").strip()
    if not raw:
        raise ValueError("empty DATABASE_URL")
    if not raw.startswith(("postgres://", "postgresql://")):
        return raw  # keyword/value DSN: leave it alone

    parts = urlsplit(raw)
    query = dict(parse_qsl(parts.query, keep_blank_values=True))
    query.pop("uselibpqcompat", None)  # a node-postgres flag, not a libpq one
    query.setdefault("sslmode", "require")
    return urlunsplit(
        (parts.scheme, parts.netloc, parts.path, urlencode(query), parts.fragment)
    )


class PostgresStore:
    def __init__(self, dsn: str, *, max_size: int = 5) -> None:
        self._dsn = normalize_dsn(dsn)
        self._pool = ConnectionPool(
            self._dsn, min_size=1, max_size=max_size, open=False, timeout=10
        )
        self._schema_lock = threading.Lock()
        self._schema_ready = False
        self._open_with_retry()

    # -- lifecycle -------------------------------------------------------- #

    def _open_with_retry(self) -> None:
        last: Exception | None = None
        for attempt in range(1, 4):
            try:
                self._pool.open()
                with self._pool.connection(timeout=10) as conn:
                    conn.execute("SELECT 1")
                self._ensure_schema()
                return
            except Exception as exc:  # noqa: BLE001 - retried below
                last = exc
                log.warning("database attempt %d failed: %s", attempt, exc)
                self._pool.close()
                time.sleep(0.4 * attempt)
        raise RuntimeError(f"could not reach the database: {last}")

    def close(self) -> None:
        self._pool.close()

    def _ensure_schema(self) -> None:
        with self._schema_lock:
            if self._schema_ready:
                return
            with self._pool.connection(timeout=10) as conn:
                conn.execute(SCHEMA)
                conn.commit()
            self._schema_ready = True

    # -- queries ---------------------------------------------------------- #

    def ping(self) -> None:
        with self._pool.connection(timeout=5) as conn:
            conn.execute("SELECT 1")
        self._ensure_schema()

    def top(self, limit: int = 10) -> list[Entry]:
        self._ensure_schema()
        with self._pool.connection(timeout=5) as conn:
            rows = conn.execute(
                """
                SELECT hero_name, level, run_seconds, kills
                  FROM legends
                 ORDER BY run_seconds ASC, level DESC
                 LIMIT %s
                """,
                (limit,),
            ).fetchall()
        return [Entry(*row) for row in rows]

    def save(self, entry: Entry) -> int:
        self._ensure_schema()
        with self._pool.connection(timeout=5) as conn:
            row = conn.execute(
                """
                INSERT INTO legends (hero_name, level, run_seconds, kills)
                VALUES (%s, %s, %s, %s)
                RETURNING id
                """,
                (entry.hero_name, entry.level, entry.run_seconds, entry.kills),
            ).fetchone()
            conn.commit()
        return int(row[0])
