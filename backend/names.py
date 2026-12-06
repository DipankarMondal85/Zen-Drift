"""One hero name per player.

Two players cannot share a name, and "Kiran", "kiran", " KIRAN " and "Kir​an"
(with a zero-width space) are all the same name. The key below is what the
database stores and what the unique index watches; the name the player sees is
kept as they typed it.
"""

from __future__ import annotations

import re
import unicodedata

# zero-width and directional marks: invisible, and a favourite for impersonation
INVISIBLE = dict.fromkeys(map(ord, "\u200b\u200c\u200d\u2060\ufeff\u00ad"), None)

MAX_NAME = 24


class NameTaken(Exception):
    """Another player already holds this name."""


def clean_name(raw: str) -> str:
    """The name as it should be shown: normalised, trimmed, no invisible marks."""
    text = unicodedata.normalize("NFKC", raw or "")
    text = text.translate(INVISIBLE)
    text = "".join(ch for ch in text if ch.isprintable())
    text = re.sub(r"\s+", " ", text).strip()
    return text[:MAX_NAME]


def name_key(raw: str) -> str:
    """What the database compares: case-folded, single-spaced, no punctuation runs."""
    text = clean_name(raw).casefold()
    # look-alike characters that would let two names collide visually
    text = text.replace("0", "o").replace("1", "l").replace("5", "s")
    text = re.sub(r"[\s._-]+", "", text)
    return text[:MAX_NAME]
