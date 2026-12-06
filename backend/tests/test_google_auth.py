"""A Google sign-in is only accepted if it is ours and the email is verified."""

import asyncio

import pytest

import backend.google_auth as ga

CLIENT = "123-abc.apps.googleusercontent.com"


def claims(**extra):
    base = {
        "aud": CLIENT,
        "sub": "1077",
        "email": "kiran@example.com",
        "email_verified": "true",
    }
    base.update(extra)
    return base


def run(monkeypatch, payload):
    monkeypatch.setattr(ga, "_fetch", lambda token, timeout=6.0: payload)
    return asyncio.run(ga.google_claims("a-token", CLIENT))


def test_a_valid_token_gives_claims(monkeypatch):
    got = run(monkeypatch, claims())
    assert got["sub"] == "1077"


def test_a_token_for_another_app_is_refused(monkeypatch):
    with pytest.raises(ga.GoogleAuthError):
        run(monkeypatch, claims(aud="someone-else"))


def test_an_unverified_email_is_refused(monkeypatch):
    with pytest.raises(ga.GoogleAuthError):
        run(monkeypatch, claims(email_verified="false"))


def test_a_token_without_a_subject_is_refused(monkeypatch):
    with pytest.raises(ga.GoogleAuthError):
        run(monkeypatch, claims(sub=""))


def test_an_empty_token_is_refused():
    with pytest.raises(ga.GoogleAuthError):
        asyncio.run(ga.google_claims("", CLIENT))


def test_the_exchange_rejects_an_empty_code():
    with pytest.raises(ga.GoogleAuthError):
        asyncio.run(ga.google_exchange("", CLIENT, "secret", "https://x/cb"))


def test_the_exchange_checks_the_audience(monkeypatch):
    monkeypatch.setattr(ga, "_exchange", lambda *a, **k: {"id_token": "t"})
    monkeypatch.setattr(ga, "_fetch", lambda *a, **k: claims(aud="another-app"))
    with pytest.raises(ga.GoogleAuthError):
        asyncio.run(ga.google_exchange("code", CLIENT, "secret", "https://x/cb"))


def test_the_exchange_returns_claims_for_a_good_code(monkeypatch):
    monkeypatch.setattr(ga, "_exchange", lambda *a, **k: {"id_token": "t"})
    monkeypatch.setattr(ga, "_fetch", lambda *a, **k: claims())
    got = asyncio.run(ga.google_exchange("code", CLIENT, "secret", "https://x/cb"))
    assert got["sub"] == "1077"


def test_the_exchange_refuses_a_missing_identity(monkeypatch):
    monkeypatch.setattr(ga, "_exchange", lambda *a, **k: {"access_token": "a"})
    with pytest.raises(ga.GoogleAuthError):
        asyncio.run(ga.google_exchange("code", CLIENT, "secret", "https://x/cb"))
