import base64
import json
import re
import subprocess
import time
import urllib.request
from pathlib import Path

KEY = Path("/signing/private.pem")
METRICS = "http://tunnel:20241"
HOST = re.compile(r"[a-z0-9][a-z0-9-]{0,61}[a-z0-9]\.trycloudflare\.com")
TTL = 7 * 86400


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


http = urllib.request.build_opener(NoRedirect())


def current_url():
    with http.open(METRICS + "/ready", timeout=5) as response:
        if response.status != 200:
            raise ValueError("tunnel offline")
    with http.open(METRICS + "/quicktunnel", timeout=5) as response:
        name = json.loads(response.read(1024))["hostname"]
    if not isinstance(name, str) or not HOST.fullmatch(name):
        raise ValueError("unexpected hostname")
    return "https://" + name


def public_key():
    return subprocess.check_output(["openssl", "pkey", "-in", str(KEY), "-pubout"])


def manifest(url, now):
    if not url.startswith("https://") or not HOST.fullmatch(url[8:]):
        raise ValueError("unexpected origin")
    expires = now + TTL
    payload = f"legenz-v1\n{url}\n{expires}".encode()
    sig = subprocess.check_output(["openssl", "dgst", "-sha256", "-sign", str(KEY)], input=payload)
    return {"version": 1, "url": url, "expires": expires,
            "signature": base64.b64encode(sig).decode("ascii")}


def needs_update(old, url, now):
    if not isinstance(old, dict) or old.get("url") != url:
        return True
    expires = old.get("expires")
    if type(expires) is not int or not now + 86400 < expires <= now + TTL:
        return True
    return old != manifest(url, expires - TTL)


def check_game(url):
    for target in ("http://caddy:8080", url):
        with http.open(target + "/healthcheck", timeout=12) as response:
            if response.status != 200 or json.loads(response.read(128)) != {}:
                raise ValueError("game unavailable")


if __name__ == "__main__":
    url = current_url()
    check_game(url)
    print(json.dumps(manifest(url, int(time.time())), indent=2))
