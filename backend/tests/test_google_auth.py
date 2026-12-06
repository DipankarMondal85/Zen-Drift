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
