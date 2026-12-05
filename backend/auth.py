"""Accounts and sessions.

Two ways in: Telegram (the signed initData the client already sends) and an
email address with a password. Both end in the same thing — a player id and a
session token the client keeps.

Passwords are never stored, only a scrypt hash with a per-account salt.
Session tokens are stored as a SHA-256 digest, so a copy of the database does
not hand anyone a working login.
"""

from __future__ import annotations

import hashlib
import hmac
import os
import re
import secrets
import time
from dataclasses import dataclass

EMAIL_RE = re.compile(r"^[^@\s]+@[^@\s]+\.[A-Za-z]{2,}$")

# scrypt parameters: ~100ms on a small server, which is the point.
SCRYPT_N = 2 ** 14
SCRYPT_R = 8
SCRYPT_P = 1
KEY_LEN = 32

SESSION_DAYS = 30
MIN_PASSWORD = 8
MAX_PASSWORD = 200


class AuthError(ValueError):
    """A registration or login that must be refused."""


def normalise_email(raw: object) -> str:
    if not isinstance(raw, str):
        raise AuthError("Enter an email address")
    email = raw.strip().lower()
    if len(email) > 254 or not EMAIL_RE.match(email):
        raise AuthError("That does not look like an email address")
    return email


def check_password(raw: object) -> str:
    if not isinstance(raw, str):
        raise AuthError("Enter a password")
    if not MIN_PASSWORD <= len(raw) <= MAX_PASSWORD:
        raise AuthError(f"Password must be at least {MIN_PASSWORD} characters")
    return raw


def hash_password(password: str, *, salt: bytes | None = None) -> str:
    salt = salt or os.urandom(16)
    digest = hashlib.scrypt(
        password.encode(), salt=salt, n=SCRYPT_N, r=SCRYPT_R, p=SCRYPT_P, dklen=KEY_LEN
    )
    return f"scrypt${SCRYPT_N}${SCRYPT_R}${SCRYPT_P}${salt.hex()}${digest.hex()}"


def verify_password(password: str, stored: str) -> bool:
    try:
        scheme, n, r, p, salt_hex, digest_hex = stored.split("$")
        if scheme != "scrypt":
            return False
        digest = hashlib.scrypt(
            password.encode(),
            salt=bytes.fromhex(salt_hex),
            n=int(n),
            r=int(r),
            p=int(p),
            dklen=len(bytes.fromhex(digest_hex)),
        )
    except (ValueError, TypeError):
        return False
    return hmac.compare_digest(digest.hex(), digest_hex)


def new_token() -> str:
    return secrets.token_urlsafe(32)


def token_digest(token: str) -> str:
    return hashlib.sha256(token.encode()).hexdigest()


def new_player_id() -> str:
    """An account that is not a Telegram account gets its own id namespace."""
    return f"acc:{secrets.token_hex(16)}"


@dataclass
class Session:
    token: str
    player_id: str
    expires_at: float

    @property
    def expires_in(self) -> int:
        return max(0, int(self.expires_at - time.time()))


def session_window() -> float:
    return time.time() + SESSION_DAYS * 86400
