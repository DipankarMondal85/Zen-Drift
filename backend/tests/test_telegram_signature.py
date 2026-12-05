"""Telegram's Ed25519 signature proves authorship even when the HMAC shape differs."""

import base64
import pytest
import hashlib
import time

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

from backend.telegram import InitDataError, verify_init_data

TOKEN = "123456:abcdefghijklmnopqrstuvwxyz"


def make_payload(sign_it: bool = True, tamper: bool = False):
    fields = {
        "auth_date": str(int(time.time())),
        "query_id": "AAA",
        "user": '{"id":42,"first_name":"Kiran"}',
    }
    without = dict(fields)
    message = "\n".join(f"{k}={without[k]}" for k in sorted(without)).encode()

    if sign_it:
        secret = hashlib.sha256(TOKEN.encode()).digest()
        key = Ed25519PrivateKey.from_private_bytes(secret)
        sig = base64.urlsafe_b64encode(key.sign(message)).decode().rstrip("=")
        fields["signature"] = sig

    if tamper:
        fields["query_id"] = "BBB"

    fields["hash"] = "0" * 64          # a hash that cannot match: only the signature can save it
    return "&".join(f"{k}={v}" for k, v in fields.items())


def test_a_valid_signature_is_accepted():
    payload = verify_init_data(make_payload(), TOKEN)
    assert payload["user"]["id"] == 42


def test_a_tampered_payload_is_refused():
    with pytest.raises(InitDataError):
        verify_init_data(make_payload(tamper=True), TOKEN)


def test_no_signature_and_a_bad_hash_is_refused():
    with pytest.raises(InitDataError):
        verify_init_data(make_payload(sign_it=False), TOKEN)
