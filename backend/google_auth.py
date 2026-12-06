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
import urllib.parse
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


TOKEN_ENDPOINT = "https://oauth2.googleapis.com/token"


def _exchange(code: str, client_id: str, client_secret: str, redirect_uri: str, timeout: float = 8.0) -> dict:
    body = urllib.parse.urlencode({
        "code": code,
        "client_id": client_id,
        "client_secret": client_secret,
        "redirect_uri": redirect_uri,
        "grant_type": "authorization_code",
    }).encode()
    request = urllib.request.Request(
        TOKEN_ENDPOINT, data=body,
        headers={"content-type": "application/x-www-form-urlencoded"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return json.loads(response.read().decode("utf-8"))
    except urllib.error.HTTPError as exc:
        detail = ""
        try:
            detail = json.loads(exc.read().decode("utf-8")).get("error_description", "")
        except Exception:  # noqa: BLE001 - the message is a nicety
            pass
        raise GoogleAuthError(detail[:60] or "Google refused that code") from None
    except Exception:
        raise GoogleAuthError("Google could not be reached") from None


async def google_exchange(code: str, client_id: str, client_secret: str, redirect_uri: str) -> dict:
    """Trade the returned code for the player's identity, then check it like any token."""
    if not code or len(code) > 2048:
        raise GoogleAuthError("That sign-in could not be read")

    tokens = await asyncio.to_thread(_exchange, code, client_id, client_secret, redirect_uri)
    id_token = tokens.get("id_token")
    if not id_token:
        raise GoogleAuthError("Google did not send an identity")

    claims = await asyncio.to_thread(_fetch, id_token)
    if claims.get("aud") != client_id:
        raise GoogleAuthError("That sign-in was issued for another app")
    if not claims.get("sub"):
        raise GoogleAuthError("That sign-in has no account id")
    if str(claims.get("email_verified", "")).lower() not in ("true", "1"):
        raise GoogleAuthError("That Google email is not verified")
    return claims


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
