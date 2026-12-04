"""Tests for Telegram initData verification.

The expected hash is computed here with explicit hmac calls, independently of
the module's own helper, so the test checks the parsing and assembly rather
than agreeing with itself.
"""

from __future__ import annotations

import hashlib
import hmac
import json
import os
import sys
import time

import pytest

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))

from backend.telegram import (  # noqa: E402
    InitDataError,
    player_id_from,
    verify_init_data,
)

TOKEN = "123456:TEST-TOKEN"


def make_init_data(fields: dict, token: str = TOKEN, hash_override: str | None = None) -> str:
    """Build a payload the way Telegram does."""
    secret = hmac.new(b"WebAppData", token.encode(), hashlib.sha256).digest()
    data_check = "\n".join(f"{k}={fields[k]}" for k in sorted(fields))
    digest = hmac.new(secret, data_check.encode(), hashlib.sha256).hexdigest()
    body = "&".join(f"{k}={v}" for k, v in fields.items())
    return f"{body}&hash={hash_override or digest}"


def base_fields(user_id: int = 42) -> dict:
    return {
        "auth_date": str(int(time.time())),
        "query_id": "AAF",
        "user": json.dumps({"id": user_id, "first_name": "Kiran"}, separators=(",", ":")),
    }


def test_a_signed_payload_is_accepted():
    payload = verify_init_data(make_init_data(base_fields()), TOKEN)
    assert payload["user"]["id"] == 42
    assert payload["query_id"] == "AAF"


def test_a_tampered_field_is_refused():
    good = make_init_data(base_fields())
    forged = good.replace("query_id=AAF", "query_id=BBB")
    with pytest.raises(InitDataError, match="signature"):
        verify_init_data(forged, TOKEN)


def test_a_different_bot_token_is_refused():
    signed_with_other = make_init_data(base_fields(), token="999:OTHER")
    with pytest.raises(InitDataError, match="signature"):
        verify_init_data(signed_with_other, TOKEN)


def test_an_old_payload_is_refused():
    fields = base_fields()
    fields["auth_date"] = str(int(time.time()) - 60 * 60 * 48)
    with pytest.raises(InitDataError, match="expired"):
        verify_init_data(make_init_data(fields), TOKEN)


def test_a_payload_from_the_future_is_refused():
    fields = base_fields()
    fields["auth_date"] = str(int(time.time()) + 60 * 60)
    with pytest.raises(InitDataError, match="future"):
        verify_init_data(make_init_data(fields), TOKEN)


def test_missing_hash_duplicate_keys_and_junk_are_refused():
    fields = base_fields()
    no_hash = "&".join(f"{k}={v}" for k, v in fields.items())
    with pytest.raises(InitDataError, match="no hash"):
        verify_init_data(no_hash, TOKEN)

    doubled = make_init_data(fields) + "&query_id=ZZZ"
    with pytest.raises(InitDataError, match="duplicate"):
        verify_init_data(doubled, TOKEN)

    with pytest.raises(InitDataError):
        verify_init_data("", TOKEN)
    with pytest.raises(InitDataError):
        verify_init_data("x" * 9000, TOKEN)


def test_without_a_bot_token_verification_is_off():
    with pytest.raises(InitDataError, match="not configured"):
        verify_init_data(make_init_data(base_fields()), "")


def test_the_player_id_comes_from_the_signed_user():
    assert player_id_from(make_init_data(base_fields(777)), TOKEN) == "tg:777"
