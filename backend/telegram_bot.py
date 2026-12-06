"""The bot side of ZenDrift.

Telegram sends every update to one webhook URL. This module answers the two
things a player actually does in a chat: say hello, and ask how to play.

The reply is words, not a button. A Play button under a greeting looks like a
dead end to someone who has just met the bot; a short letter that explains what
the game is and where to open it does not.
"""

from __future__ import annotations

import json
import logging
import urllib.error
import urllib.request

log = logging.getLogger("zendrift.bot")

# What the last Bot API call did. A webhook that swallows its errors leaves
# everyone guessing; this is read by /api/diag.
LAST_ERROR: str | None = None
LAST_OK: bool | None = None

API = "https://api.telegram.org/bot{token}/{method}"

WELCOME = (
    "Welcome to ZenDrift.\n\n"
    "It is an open-world action RPG: seven regions, wildlife, a bag of gear, a "
    "companion that fights beside you, and the Ember Warden waiting in the "
    "north-east.\n\n"
    "There is nothing to download and no sign-up - your Telegram account is "
    "your account, and your hero is saved as you play.\n\n"
    "Open the game here: {url}\n\n"
    "Inside a run: Whistle calls your companion, Camp takes you home, and night "
    "is when the wilds bite hardest - sleep it off if you need to.\n\n"
    "Send /help any time."
)

HELP = (
    "What you can do here:\n"
    "/start - how the game works and where to open it\n"
    "/help - this message\n\n"
    "In the game: Whistle calls your companion, Camp takes you home, and night "
    "is when the wilds bite hardest."
)


def _call(token: str, method: str, payload: dict, timeout: float = 3.5) -> bool:
    """One Bot API call. A failure is logged, never raised: a webhook must answer."""
    body = json.dumps(payload).encode("utf-8")
    request = urllib.request.Request(
        API.format(token=token, method=method),
        data=body,
        headers={"content-type": "application/json"},
        method="POST",
    )
    global LAST_ERROR, LAST_OK
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            LAST_OK = 200 <= response.status < 300
            LAST_ERROR = None
            return LAST_OK
    except urllib.error.HTTPError as exc:  # a bad token, a blocked chat
        detail = ""
        try:
            detail = json.loads(exc.read().decode("utf-8")).get("description", "")
        except Exception:  # noqa: BLE001 - the code alone is enough
            pass
        LAST_OK = False
        LAST_ERROR = f"{exc.code} {detail}"[:120]
        log.warning("telegram %s failed: %s", method, LAST_ERROR)
        return False
    except Exception as exc:  # noqa: BLE001 - the webhook must still answer 200
        LAST_OK = False
        LAST_ERROR = str(exc)[:120]
        log.warning("telegram %s failed: %s", method, LAST_ERROR)
        return False


def _send(token: str, payload: dict) -> bool:
    """sendMessage, with one retry. Returns True if Telegram took it."""
    if _call(token, "sendMessage", payload):
        return True
    return _call(token, "sendMessage", payload)


def handle_update(update: dict, token: str, game_url: str) -> dict:
    """Answer one update. Returns a small dict for the webhook's own reply."""
    message = update.get("message") or update.get("edited_message") or {}
    text = (message.get("text") or "").strip()
    chat = (message.get("chat") or {}).get("id")

    if not chat:
        return {"ok": True, "handled": False}

    lowered = text.lower()
    if lowered.startswith("/start"):
        _send(token, {
            "chat_id": chat,
            "text": WELCOME.format(url=game_url),
        })
        return {"ok": True, "handled": True, "reply": "welcome"}

    if lowered.startswith("/help") or lowered in ("help", "how", "?"):
        _send(token, {"chat_id": chat, "text": HELP})
        return {"ok": True, "handled": True, "reply": "help"}

    # anything else gets the door in words, not silence
    _send(token, {
        "chat_id": chat,
        "text": f"ZenDrift is a free browser game: {game_url}\nSend /start for how it works.",
    })
    return {"ok": True, "handled": True, "reply": "nudge"}
