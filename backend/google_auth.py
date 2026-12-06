"""Verifying a Google ID token.

The token arrives from Google Identity Services in the browser. It is checked
against Google's own token endpoint - that is the authority on whether the
signature is theirs - and then against two things of ours: the audience must be
this client, and the token must be for an email Google has verified.
"""

from __future__ import annotations

import asyncio
import json
import urllib.error
import urllib.request

TOKENINFO = "https://oauth2.googleapis.com/tokeninfo?id_token={token}"


class GoogleAuthError(ValueError):
    """The token is missing, forged, for another app, or unverified."""


def _fetch(token: str, timeout: float = 6.0) -> dict:
    url = TOKENINFO.format(token=urllib.request.quote(token, safe=""))
    try:
        with urllib.request.urlopen(url, timeout=timeout) as response:
            return json.loads(response.read().decode("utf-8"))
    except urllib.error.HTTPError:
        raise GoogleAuthError("That sign-in has expired") from None
    except Exception:
        raise GoogleAuthError("Google could not be reached") from None


async def google_claims(credential: str, client_id: str) -> dict:
    """Return the verified claims, or raise GoogleAuthError."""
    if not credential or len(credential) > 4096:
        raise GoogleAuthError("That sign-in could not be read")

    claims = await asyncio.to_thread(_fetch, credential)

    if claims.get("aud") != client_id:
        raise GoogleAuthError("That sign-in was issued for another app")
    if not claims.get("sub"):
        raise GoogleAuthError("That sign-in has no account id")
    if str(claims.get("email_verified", "")).lower() not in ("true", "1"):
        raise GoogleAuthError("That Google email is not verified")
    return claims
