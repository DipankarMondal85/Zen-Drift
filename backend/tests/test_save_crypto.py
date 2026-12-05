"""Saved runs are sealed at rest, and old plain saves still load."""

import os

from backend.crypto import open_sealed, seal


def test_a_save_round_trips(monkeypatch):
    monkeypatch.setenv("SAVE_KEY_SECRET", "a" * 64)
    state = {"player": {"gold": 12, "level": 3}, "kills": 7}

    stored = seal(state)

    assert list(stored) == ["enc"]
    assert "gold" not in str(stored)          # the payload is not readable
    assert open_sealed(stored) == state


def test_two_seals_of_the_same_save_differ(monkeypatch):
    monkeypatch.setenv("SAVE_KEY_SECRET", "b" * 64)
    state = {"player": {"gold": 1}}

    assert seal(state) != seal(state)          # a fresh nonce each time


def test_a_wrong_key_cannot_open_a_save(monkeypatch):
    monkeypatch.setenv("SAVE_KEY_SECRET", "c" * 64)
    stored = seal({"player": {"gold": 5}})

    monkeypatch.setenv("SAVE_KEY_SECRET", "d" * 64)
    assert open_sealed(stored) is None


def test_a_plain_save_from_before_sealing_still_loads():
    plain = {"player": {"gold": 9}, "kills": 2}

    assert open_sealed(plain) == plain
    assert open_sealed(None) is None
