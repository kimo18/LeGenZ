import tempfile
import unittest
from unittest.mock import patch
import accounts
import activation_mail
import smtplib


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

    def test_player_binding(self):
        second = dict(self.data, username="Scout", email="Scout+game@example.test")
        with patch("accounts.secrets.randbelow", return_value=(int(self.code)+1) % 1000000):
            pending = accounts.request("register", second)
        address, name, code = self.mail.call_args.args
        self.assertEqual((address, name), (second["email"], second["username"]))
        self.assertIn("message", accounts.request("verify", dict(pending, code=self.code)))
        self.assertIn("message", accounts.request("verify", dict(self.pending, code=code)))
        self.clock.return_value += 61
        new = accounts.request("resend", dict(pending, email=self.data["email"]))
        self.assertEqual(self.mail.call_args.args[:2], (address, name))
        self.assertIn("activated", accounts.request("verify", dict(new, code=self.mail.call_args.args[2])))
        self.assertIn("activated", accounts.request("verify", dict(self.pending, code=self.code)))

    def test_delivery_failure_rolls_back(self):
        other = dict(self.data, username="Scout", email="new@example.test")
        self.mail.side_effect = activation_mail.DeliveryError("unavailable")
        with self.assertRaises(activation_mail.DeliveryError):
            accounts.request("register", other)
        self.clock.return_value += 60
        with self.assertRaises(activation_mail.DeliveryError):
            accounts.request("resend", self.pending)
        self.mail.side_effect = None
        self.assertIn("challenge", accounts.request("register", other))
        self.assertIn("activated", accounts.request("verify", dict(self.pending, code=self.code)))


class Gmail(unittest.TestCase):
    @patch("activation_mail.credentials", return_value=("example@gmail.com", "mock"))
    @patch("activation_mail.smtplib.SMTP_SSL")
    def test_recipient_and_message(self, smtp, _credentials):
        server = smtp.return_value
        server.send_message.return_value = {}
        for player, recipient, code in [("Scout", "a+1@example.org", "003456"),
                                       ("Ranger", "b@example.org", "564321")]:
            activation_mail.deliver(recipient, player, code)
            self.assertEqual(smtp.call_args.args, ("smtp.gmail.com", 465))
            self.assertTrue(smtp.call_args.kwargs["context"].check_hostname)
            server.login.assert_called_with("example@gmail.com", "mock")
            args, kwargs = server.send_message.call_args
            self.assertEqual(kwargs["to_addrs"], [recipient])
            self.assertEqual(kwargs["from_addr"], "example@gmail.com")
            message = args[0]
            self.assertEqual(str(message["To"]), recipient)
            self.assertIsNone(message["Cc"])
            self.assertIsNone(message["Bcc"])
            for fmt in ("plain", "html"):
                body = message.get_body((fmt,)).get_content()
                self.assertIn(player, body)
                self.assertIn(code, body)
                self.assertNotIn("{{", body)
        server.send_message.side_effect = smtplib.SMTPRecipientsRefused({})
        with self.assertRaises(activation_mail.DeliveryError):
            activation_mail.deliver(recipient, player, code)
