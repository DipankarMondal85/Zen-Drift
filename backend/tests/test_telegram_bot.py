"""The bot answers /start with a Play button, and never raises on a bad update."""

import backend.telegram_bot as bot


def test_start_replies_with_words_and_the_link(monkeypatch):
    calls = []

    def fake_call(token, method, payload, timeout=3.5):
        calls.append((method, payload))
        return True

    monkeypatch.setattr(bot, "_call", fake_call)

    result = bot.handle_update(
        {"message": {"chat": {"id": 42}, "text": "/start"}},
        "123:abc",
        "https://example.test/",
    )

    assert result == {"ok": True, "handled": True, "reply": "welcome"}

    message = next(p for m, p in calls if m == "sendMessage")
    assert message["chat_id"] == 42
    text = message["text"]
    assert "https://example.test/" in text          # the way in is written out
    assert "Sign in" in text                        # and it asks them to sign in
    assert "reply_markup" not in message            # no button: words instead
    assert len(text.splitlines()) <= 10             # short lines, not a letter


def test_start_greets_by_name_and_sends_the_clip(monkeypatch):
    calls = []

    def fake_call(token, method, payload, timeout=3.5):
        calls.append((method, payload))
        return True

    monkeypatch.setattr(bot, "_call", fake_call)

    bot.handle_update(
        {"message": {"chat": {"id": 7}, "text": "/start", "from": {"first_name": "Kiran"}}},
        "t",
        "https://example.test",
    )

    methods = [m for m, _ in calls]
    assert "sendMessage" in methods
    assert "sendAnimation" in methods
    message = next(p for m, p in calls if m == "sendMessage")
    assert "Hi Kiran" in message["text"]
    clip = next(p for m, p in calls if m == "sendAnimation")
    assert clip["animation"].endswith("/gameplay.gif")


def test_help_is_answered(monkeypatch):
    monkeypatch.setattr(bot, "_call", lambda *a, **k: True)

    result = bot.handle_update({"message": {"chat": {"id": 1}, "text": "/help"}}, "t", "u")

    assert result["reply"] == "help"


def test_an_update_without_a_chat_is_ignored(monkeypatch):
    called = []
    monkeypatch.setattr(bot, "_call", lambda *a, **k: called.append(a))

    result = bot.handle_update({"update_id": 9}, "t", "u")

    assert result == {"ok": True, "handled": False}
    assert called == []


def test_a_failed_api_call_returns_false_instead_of_raising():
    # a token that cannot be real: the call fails, and the helper says so
    # quietly, because a webhook must always answer Telegram with a 200.
    assert bot._call("not-a-token", "sendMessage", {"chat_id": 1, "text": "x"}, timeout=1.0) is False
