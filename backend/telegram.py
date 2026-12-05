"""Verification of Telegram WebApp `initData`.

Telegram signs the payload it hands to a Mini App. Verifying that signature is
what stops a client from claiming to be somebody else: the player id used for
saves is taken from the *verified* payload, never from what the page asks for.

Algorithm (Telegram's documented scheme):

    secret_key = HMAC_SHA256(key="WebAppData", msg=<bot token>)
    hash       = HMAC_SHA256(key=secret_key,  msg=<data_check_string>)

where data_check_string is every `key=value` pair except `hash`, sorted by key
and joined with newlines.
"""

from __future__ import annotations

import hashlib
import hmac
import json
import time
from urllib.parse import parse_qsl

DEFAULT_MAX_AGE = 24 * 60 * 60  # a day; older payloads are refused


class InitDataError(ValueError):
    """The payload is missing, malformed, forged or stale."""


def _secret_key(bot_token: str) -> bytes:
    return hmac.new(b"WebAppData", bot_token.encode(), hashlib.sha256).digest()


def sign(data_check_string: str, bot_token: str) -> str:
    """The hash Telegram would put on this payload. Used by the tests."""
    return hmac.new(
        _secret_key(bot_token), data_check_string.encode(), hashlib.sha256
    ).hexdigest()


def check_strings(init_data: str, fields: dict[str, str]) -> list[str]:
    """Every data-check-string Telegram is known to have signed, strongest first.

    `hash` is never part of it. The variants differ only in whether the values
    are still percent-encoded and whether the Ed25519 `signature` is counted —
    older clients sent neither. Each candidate is the same HMAC with the same
    secret, so trying them all cannot admit a payload the bot did not sign.
    """
    without_signature = {k: v for k, v in fields.items() if k != "signature"}

    def join(pairs: dict[str, str]) -> str:
        return "\n".join(f"{k}={pairs[k]}" for k in sorted(pairs))

    candidates = [join(fields), join(without_signature)]

    raw: dict[str, str] = {}
    for chunk in init_data.split("&"):
        key, _, value = chunk.partition("=")
        if key == "hash" or key in raw:
            continue
        raw[key] = value
    raw_without_signature = {k: v for k, v in raw.items() if k != "signature"}
    for candidate in (join(raw), join(raw_without_signature)):
        if candidate not in candidates:
            candidates.append(candidate)
    return candidates


def verify_signature(init_data: str, fields: dict[str, str], signature: str, bot_token: str) -> bool:
    """Check Telegram's Ed25519 `signature` against the key derived from the token.

    Telegram derives the key pair from the bot token (private = sha256(token)),
    so a valid signature proves the payload was minted for this bot - without
    depending on how the older HMAC was shaped.
    """
    try:
        from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
        import base64

        secret = hashlib.sha256(bot_token.encode()).digest()
        public = Ed25519PrivateKey.from_private_bytes(secret).public_key()

        without = {k: v for k, v in fields.items() if k not in ("hash", "signature")}
        message = "\n".join(f"{k}={without[k]}" for k in sorted(without)).encode()

        raw = base64.urlsafe_b64decode(signature + "=" * (-len(signature) % 4))
        public.verify(raw, message)
        return True
    except Exception:  # noqa: BLE001 - any failure simply means "not proven"
        return False


def verify_init_data(
    init_data: str,
    bot_token: str,
    *,
    max_age: int = DEFAULT_MAX_AGE,
    now: float | None = None,
) -> dict:
    """Return the parsed payload, or raise InitDataError.

    The returned dict has `user` decoded from JSON when present, plus the raw
    fields (auth_date, query_id, …).
    """
    if not bot_token:
        raise InitDataError("verification is not configured")
    if not init_data or len(init_data) > 8192:
        raise InitDataError("missing or oversized initData")

    pairs = parse_qsl(init_data, keep_blank_values=True, strict_parsing=False)
    fields: dict[str, str] = {}
    for key, value in pairs:
        if key in fields:
            raise InitDataError("duplicate key")
        fields[key] = value

    received = fields.pop("hash", None)
    if not received:
        raise InitDataError("no hash")

    # Telegram signs every other field — `signature` included. (The Ed25519
    # `signature` it now sends is checked over the same string minus itself; we
    # verify the HMAC, so it stays in. Older clients send no signature at all,
    # and the same rule still holds: everything except `hash`.)
    #
    # Two shapes of the same string have been seen in the wild: the decoded
    # values, and the values still percent-encoded. Both are one HMAC with the
    # bot token, so a match on either proves Telegram wrote this payload for
    # this bot — and nothing else does.
    proven = any(
        hmac.compare_digest(sign(candidate, bot_token), received)
        for candidate in check_strings(init_data, fields)
    )

    # Newer clients also carry an Ed25519 signature. It is checked against the
    # key Telegram derives from this bot's token, so it proves the same thing.
    if not proven and fields.get("signature"):
        proven = verify_signature(init_data, fields, fields["signature"], bot_token)

    if not proven:
        raise InitDataError("signature mismatch")

    try:
        auth_date = int(fields.get("auth_date", "0"))
    except ValueError as exc:
        raise InitDataError("bad auth_date") from exc
    if auth_date <= 0:
        raise InitDataError("missing auth_date")

    current = time.time() if now is None else now
    if current - auth_date > max_age:
        raise InitDataError("initData has expired")
    if auth_date - current > 300:
        raise InitDataError("auth_date is in the future")

    user = fields.get("user")
    if user:
        try:
            fields["user"] = json.loads(user)
        except json.JSONDecodeError as exc:
            raise InitDataError("bad user payload") from exc
    return fields


def player_id_from(init_data: str, bot_token: str, *, max_age: int = DEFAULT_MAX_AGE) -> str:
    """The canonical `tg:<id>` for a verified payload."""
    payload = verify_init_data(init_data, bot_token, max_age=max_age)
    user = payload.get("user")
    if not isinstance(user, dict) or not user.get("id"):
        raise InitDataError("no user in payload")
    return f"tg:{user['id']}"


def widget_secret(bot_token: str) -> bytes:
    """The Login Widget uses a different secret: sha256 of the bot token."""
    return hashlib.sha256(bot_token.encode()).digest()


def sign_widget(fields: dict, bot_token: str) -> str:
    """The hash Telegram's Login Widget would carry for these fields."""
    check = "\n".join(f"{k}={v}" for k, v in sorted(fields.items()) if k != "hash")
    return hmac.new(widget_secret(bot_token), check.encode(), hashlib.sha256).hexdigest()


def verify_login_widget(fields: dict, bot_token: str, max_age: int = DEFAULT_MAX_AGE) -> str:
    """Check a Login Widget payload and return the verified player id.

    The widget is what makes "Continue with Telegram" work in an ordinary
    browser, where there is no initData to sign. Telegram sends id, first_name,
    auth_date and a hash; the hash proves Telegram wrote it.
    """
    if not bot_token:
        raise InitDataError("Telegram sign-in is not configured")

    sent = str(fields.get("hash") or "")
    if not sent:
        raise InitDataError("The login payload has no hash")

    try:
        stamp = int(fields.get("auth_date") or 0)
    except (TypeError, ValueError):
        raise InitDataError("The login payload has no date") from None

    if stamp <= 0:
        raise InitDataError("The login payload has no date")
    if max_age and time.time() - stamp > max_age:
        raise InitDataError("That login has expired - try again")

    expected = sign_widget(fields, bot_token)
    if not hmac.compare_digest(expected, sent):
        raise InitDataError("Telegram verification failed")

    user_id = fields.get("id")
    if not user_id:
        raise InitDataError("The login payload has no user")
    return f"tg:{user_id}"
