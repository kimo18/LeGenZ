"""The only GitHub write path is server-discovery/server.json."""
import base64
import json
import sys
import time
import urllib.request
from pathlib import Path
from urllib.error import HTTPError

from signed_address import check_game, current_url, http, manifest, needs_update, public_key

BRANCH = "server-discovery"
CONTENTS = "https://api.github.com/repos/kimo18/LeGenZ/contents/server.json"
TOKEN = Path("/run/secrets/discovery_token")


def github(update=None):
    token = TOKEN.read_text(encoding="utf-8-sig").strip()
    if not token or any(c.isspace() for c in token):
        raise ValueError("missing token")
    headers = {"Authorization": "Bearer " + token, "Accept": "application/vnd.github+json",
               "Content-Type": "application/json", "User-Agent": "LeGenZ-discovery"}
    if update is None:
        request = urllib.request.Request(CONTENTS + "?ref=" + BRANCH, headers=headers)
    else:
        request = urllib.request.Request(CONTENTS, headers=headers,
                                         method="PUT", data=json.dumps(update).encode())
    with http.open(request, timeout=20) as response:
        return json.loads(response.read(65536))


def sync(url, force=False):
    check_game(url)
    item = github()
    now = int(time.time())
    try:
        old = json.loads(base64.b64decode(item["content"]))
    except (ValueError, KeyError):
        old = None
    if not force and not needs_update(old, url, now):
        return "Already current"
    if current_url() != url:
        raise ValueError("tunnel changed during check")
    raw = json.dumps(manifest(url, now), indent=2) + "\n"
    github({"branch": BRANCH, "message": "Refresh signed LeGenZ address [skip ci]",
            "sha": item["sha"], "content": base64.b64encode(raw.encode()).decode()})
    return "Published signed address"


def run():
    if public_key().strip() != Path("public_key.txt").read_bytes().strip():
        raise RuntimeError("Wrong signing volume. Restore the original signer.")
    if sys.argv[1:] == ["--refresh"]:
        try:
            print(sync(current_url(), force=True), flush=True)
        except HTTPError as exc:
            raise SystemExit(f"Refresh failed (HTTP {exc.code}). Check the repository and Contents write access.")
        except Exception as exc:
            raise SystemExit(f"Refresh failed ({type(exc).__name__}). Check tunnel health and token file.")
        return
    last = None
    next_check = 0
    delay = 5
    waiting = False
    while True:
        try:
            if not TOKEN.is_file() or TOKEN.stat().st_size == 0:
                if not waiting:
                    print("Waiting for the repository token in .env.discovery", flush=True)
                waiting = True
                time.sleep(15)
                continue
            waiting = False
            url = current_url()
            if url != last or time.monotonic() >= next_check:
                print(sync(url), flush=True)
                last = url
                next_check = time.monotonic() + 3600
            delay = 5
            time.sleep(10)
        except Exception as err:
            # No request data, auth headers, response bodies or tokens in logs.
            reason = "HTTP " + str(err.code) if isinstance(err, HTTPError) else type(err).__name__
            print(f"Sync failed ({reason}). Retrying in {delay}s.", flush=True)
            time.sleep(delay)
            delay = min(delay * 2, 120)


if __name__ == "__main__":
    run()
