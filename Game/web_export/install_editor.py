"""Install verified Godot release tools in the temporary Linux exporter only."""
import hashlib
import io
import platform
import shutil
import time
import urllib.request
import zipfile
import zlib
from pathlib import Path

VERSION = "4.8"
ROOT = f"https://github.com/godotengine/godot-builds/releases/download/{VERSION}-stable/Godot_v{VERSION}-stable"
EDITOR = {
    "x86_64": "df6cc1aa1dab73ae61bfe9607a4cbcd8e9d8312f1c2792bc7234c2c3bb3b8893",
    "arm64": "0d9b5588338eec74d190e0b48f2c5667a67dbfc6571be2ef1372a1363fdda8eb",
}
# One raw DEFLATE member in the official 4.8 templates archive. Using the
# byte range avoids downloading the unrelated console and mobile templates.
FIRST, LAST = 1123487587, 1133176437
COMPRESSED = "e6cd2139e0957639c4c173b858ec4a02b11da182778628b41f45df3814969e04"
WEB = "db4f4b1b66353f7e33e0f190dc2e608e50970a1995e8ad9628e8d2852e57105a"


def verify(data, checksum):
    if hashlib.sha256(data).hexdigest() != checksum:
        raise RuntimeError("Unexpected file digest for the pinned Godot release")
    return data


def download(suffix, checksum, partial=False):
    headers = {"User-Agent": "LeGenZ-local-export/1"}
    if partial:
        headers["Range"] = f"bytes={FIRST}-{LAST}"
    for attempt in range(3):
        try:
            req = urllib.request.Request(ROOT + suffix, headers=headers)
            with urllib.request.urlopen(req, timeout=180) as stream:
                if partial and stream.status != 206:
                    raise RuntimeError("The release host must support byte range downloads")
                limit = LAST - FIRST + 1 if partial else 200_000_000
                return verify(stream.read(limit + 1), checksum)
        except OSError:
            if attempt == 2:
                raise
            time.sleep(3 * (attempt + 1))


def install():
    arch = {"aarch64": "arm64"}.get(platform.machine(), platform.machine())
    if arch not in EDITOR:
        raise RuntimeError("The web exporter requires Linux amd64 or arm64")
    editor = download(f"_linux.{arch}.zip", EDITOR[arch])
    exe = Path("/usr/local/bin/godot")
    with zipfile.ZipFile(io.BytesIO(editor)) as z:
        member = f"Godot_v{VERSION}-stable_linux.{arch}"
        with z.open(member) as src, exe.open("wb") as dst:
            shutil.copyfileobj(src, dst)
    exe.chmod(0o755)
    data = download("_export_templates.tpz", COMPRESSED, partial=True)
    template = verify(zlib.decompress(data, -15), WEB)
    folder = Path.home() / f".local/share/godot/export_templates/{VERSION}.stable"
    folder.mkdir(parents=True, exist_ok=True)
    (folder / "web_nothreads_release.zip").write_bytes(template)


if __name__ == "__main__":
    install()
