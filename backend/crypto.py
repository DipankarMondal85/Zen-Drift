"""Save encryption.

A saved run is a player's whole history: hero, gold, gear, kills. It should not
sit in the database as readable JSON, so it is sealed with AES-GCM before it is
written and opened again on the way out.

The key comes from `SAVE_KEY_SECRET` (64 hex characters, or any long passphrase
- it is stretched with SHA-256). Without it, a key is derived from the database
URL so saves are still sealed, and a warning says a dedicated key is better.

Old rows that were written as plain JSON still load: anything without the
"enc" marker is treated as legacy and read as-is.

If the `cryptography` library is missing on a host, saves are written unsealed
and a warning is logged. A broken site is worse than an unsealed row.
"""

from __future__ import annotations

import base64
import hashlib
import json
import logging
import os

try:  # pragma: no cover - the happy path is exercised by the tests
    from cryptography.hazmat.primitives.ciphers.aead import AESGCM
except Exception:  # the library is not installed on this host
    AESGCM = None

log = logging.getLogger("zendrift.crypto")

MARKER = "enc"
_NONCE_BYTES = 12


def _key() -> bytes:
    secret = os.environ.get("SAVE_KEY_SECRET")
    if secret:
        return hashlib.sha256(secret.encode("utf-8")).digest()

    fallback = os.environ.get("DATABASE_URL", "zendrift-local")
    log.warning(
        "SAVE_KEY_SECRET is not set: saves are sealed with a key derived from "
        "DATABASE_URL. Set SAVE_KEY_SECRET to a long random string for a real key."
    )
    return hashlib.sha256(("zendrift-save:" + fallback).encode("utf-8")).digest()


def seal(state: dict) -> dict:
    """Wrap a save in a single sealed field, ready for the jsonb column."""
    if not isinstance(state, dict):
        return {MARKER: ""}

    if AESGCM is None:
        log.warning("cryptography is not installed: saving without encryption")
        return state

    raw = json.dumps(state, separators=(",", ":")).encode("utf-8")
    nonce = os.urandom(_NONCE_BYTES)
    sealed = AESGCM(_key()).encrypt(nonce, raw, None)
    return {MARKER: base64.b64encode(nonce + sealed).decode("ascii")}


def open_sealed(stored) -> dict | None:
    """Read a save back, whether it was sealed or written before sealing."""
    if stored is None:
        return None
    if isinstance(stored, str):
        # a row written as text (older shape)
        try:
            stored = json.loads(stored)
        except ValueError:
            return None
    if not isinstance(stored, dict):
        return None

    if MARKER not in stored:
        # legacy plain save
        return stored

    if AESGCM is None:
        log.warning("cryptography is not installed: cannot open a sealed save")
        return None

    try:
        blob = base64.b64decode(stored[MARKER])
        nonce, sealed = blob[:_NONCE_BYTES], blob[_NONCE_BYTES:]
        raw = AESGCM(_key()).decrypt(nonce, sealed, None)
        return json.loads(raw.decode("utf-8"))
    except Exception:  # a wrong key, or a damaged row
        log.warning("a saved run could not be opened")
        return None
