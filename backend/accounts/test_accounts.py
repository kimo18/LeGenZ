import tempfile
import unittest
from unittest.mock import patch
import accounts


class Registration(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.enterContext(patch.object(accounts, "DATABASE", directory.name + "/players"))
        accounts.initialize()
        self.clock = self.enterContext(patch("accounts.time.time", return_value=1000))
        self.mail = self.enterContext(patch("accounts.deliver"))
        self.data = dict(username="Ranger", email="user@example.test", password="test password!!")
        self.pending = accounts.request("register", self.data)
        self.code = self.mail.call_args.args[2]

    def test_reuse(self):
        replacement = dict(self.data, username="rAnGeR", email="other@example.test", password="replacement!")
        self.assertIn("message", accounts.request("register", replacement))
        self.clock.return_value += accounts.DAY
        new = accounts.request("register", replacement)
        self.assertIn("challenge", new)
        self.assertIn("message", accounts.request("verify", dict(self.pending, code=self.code)))
        self.assertIn("message", accounts.request("login", self.data))
        self.assertIn("activated", accounts.request("verify", dict(new, code=self.mail.call_args.args[2])))
        self.clock.return_value += accounts.DAY * 90
        self.assertIn("message", accounts.request("register", self.data))
        self.assertIn("identity", accounts.request("login", replacement))

    def test_limits(self):
        self.assertIn("message", accounts.request("resend", self.pending))
        for _ in range(5):
            accounts.request("verify", dict(self.pending, code="wrong"))
        self.assertIn("message", accounts.request("verify", dict(self.pending, code=self.code)))
        self.clock.return_value += 60
        new = accounts.request("resend", self.pending)
        self.assertNotEqual(new["challenge"], self.pending["challenge"])
        self.assertIn("message", accounts.request("verify", dict(self.pending, code=self.code)))
        self.clock.return_value += 600
        self.assertIn("message", accounts.request("verify", dict(new, code=self.mail.call_args.args[2])))
        self.clock.return_value = 1000 + accounts.DAY
        self.assertIn("message", accounts.request("resend", new))

    def test_remember_expiry(self):
        accounts.request("verify", dict(self.pending, code=self.code))
        self.assertNotIn("remember", accounts.request("login", self.data))
        login = accounts.request("login", dict(self.data, remember="yes"))
        self.clock.return_value += 30 * accounts.DAY
        self.assertIn("message", accounts.request("resume", login))
