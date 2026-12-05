"""The Login Widget is what makes Telegram sign-in work in a plain browser."""

import time

import pytest

from backend.telegram import InitDataError, sign_widget, verify_login_widget

TOKEN = "123456:abcdefghijklmnopqrstuvwxyz"


def fields(**extra):
    base = {"id": "42", "first_name": "Kiran", "auth_date": str(int(time.time()))}
    base.update(extra)
    return base


def test_a_signed_payload_gives_the_verified_id():
    data = fields()
    data["hash"] = sign_widget(data, TOKEN)

    assert verify_login_widget(data, TOKEN) == "tg:42"


def test_a_tampered_payload_is_refused():
    data = fields()
    data["hash"] = sign_widget(data, TOKEN)
    data["id"] = "99"

    with pytest.raises(InitDataError):
        verify_login_widget(data, TOKEN)


def test_an_old_login_is_refused():
    data = fields(auth_date=str(int(time.time()) - 60 * 60 * 48))
    data["hash"] = sign_widget(data, TOKEN)

    with pytest.raises(InitDataError):
        verify_login_widget(data, TOKEN)


def test_a_missing_hash_is_refused():
    with pytest.raises(InitDataError):
        verify_login_widget(fields(), TOKEN)
