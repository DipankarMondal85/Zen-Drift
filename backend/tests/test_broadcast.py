"""The launch announcement: secret in, one line per chat, nothing else."""

import backend.telegram_bot as bot


def test_bot_send_uses_send_message(monkeypatch):
    seen = {}

    def fake_call(token, method, payload, timeout=3.5):
        seen["method"] = method
        seen["payload"] = payload
        return True

    monkeypatch.setattr(bot, "_call", fake_call)

    assert bot.bot_send("t", 42, "Blossom Drift is live") is True
    assert seen["method"] == "sendMessage"
    assert seen["payload"] == {"chat_id": 42, "text": "Blossom Drift is live"}


def test_bot_send_reports_failure(monkeypatch):
    monkeypatch.setattr(bot, "_call", lambda *a, **k: False)
    assert bot.bot_send("t", 1, "x") is False
