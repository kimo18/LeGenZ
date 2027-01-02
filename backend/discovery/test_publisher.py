"""Offline regression tests. Never read a real token or contact GitHub."""
import base64
import json
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import publish
import signed_address as signing


class DiscoveryTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        key = Path(temp.name) / "test.pem"
        subprocess.run(["openssl", "genpkey", "-quiet", "-algorithm", "RSA", "-out", key], check=True)
        old = signing.KEY
        signing.KEY = key
        self.addCleanup(setattr, signing, "KEY", old)
        self.url = "https://first-tunnel.trycloudflare.com"
        self.now = 1770000000

    def test_validation(self):
        for bad in ("http://first.trycloudflare.com", "https://first.trycloudflare.com/path",
                    "https://first.trycloudflare.com.example", "https://first.trycloudflare.com@me.test"):
            with self.assertRaises(ValueError):
                signing.manifest(bad, self.now)
        data = signing.manifest(self.url, self.now)
        self.assertFalse(signing.needs_update(data, self.url, self.now))
        self.assertTrue(signing.needs_update(data, self.url, data["expires"] - 300))
        data["signature"] = ""
        self.assertTrue(signing.needs_update(data, self.url, self.now))

    @patch("publish.check_game")
    @patch("publish.github")
    @patch("publish.current_url")
    def test_rotating_tunnel(self, current, github, check_game):
        first = signing.manifest(self.url, int(publish.time.time()))
        github.return_value = {"sha": "revision", "content": base64.b64encode(json.dumps(first).encode())}
        publish.sync(self.url)
        github.assert_called_once_with()
        current.return_value = self.url
        publish.sync(self.url, force=True)
        self.assertEqual(github.call_args.args[0]["branch"], "server-discovery")
        second = "https://second-tunnel.trycloudflare.com"
        current.return_value = self.url
        with self.assertRaises(ValueError):
            publish.sync(second)
        current.return_value = second
        publish.sync(second)
        change = github.call_args.args[0]
        self.assertEqual(change["branch"], "server-discovery")
        self.assertEqual(change["sha"], "revision")
        self.assertEqual(json.loads(base64.b64decode(change["content"]))["url"], second)
        check_game.assert_called_with(second)


if __name__ == "__main__":
    unittest.main()
