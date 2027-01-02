"""One recipient and one message per activation. Credentials stay on the host."""
import re
import smtplib
import ssl
from email.message import EmailMessage
from email.utils import formatdate, make_msgid
from html import escape
from pathlib import Path

CONFIG = Path("/run/legenz-mail/gmail")
TEMPLATE = Path(__file__).with_name("activation.html").read_text(encoding="utf-8")


class DeliveryError(Exception):
    pass


def credentials():
    try:
        sender, password = CONFIG.read_text(encoding="utf-8-sig").splitlines()
        password = "".join(password.split())
        if not re.fullmatch(r"[A-Za-z0-9.]+@gmail\.com", sender, re.I) or len(password) != 16:
            raise ValueError()
        return sender, password
    except (OSError, ValueError):
        raise DeliveryError("Gmail sender configuration missing or invalid.") from None


def message_for(sender, address, username, code):
    message = EmailMessage()
    message["From"] = f"LeGenZ <{sender}>"
    message["To"] = address
    message["Subject"] = "Your LeGenZ activation code"
    message["Date"] = formatdate(localtime=False)
    message["Message-ID"] = make_msgid(domain="gmail.com")
    message.set_content(
        f"Welcome, {username}!\n\nYour LeGenZ activation code is {code}.\n"
        "Enter this code in the game within 10 minutes, then sign in. "
        "Only the latest code works. Never share it, even with the host.\n\n"
        "If you did not register, ignore this email. The reservation expires after 24 hours."
    )
    html = TEMPLATE.replace("{{player}}", escape(username)).replace("{{code}}", escape(code))
    message.add_alternative(html, subtype="html")
    return message


def connect(sender, password):
    smtp = smtplib.SMTP_SSL("smtp.gmail.com", 465, timeout=8, context=ssl.create_default_context())
    try:
        smtp.login(sender, password)
        return smtp
    except Exception:
        smtp.close()
        raise


def deliver(address, username, code):
    sender, password = credentials()
    message = message_for(sender, address, username, code)
    try:
        smtp = connect(sender, password)
        try:
            refused = smtp.send_message(message, from_addr=sender, to_addrs=[address])
            if refused:
                raise DeliveryError("Recipient rejected.")
        finally:
            # A disconnect after Gmail accepts DATA must not invalidate a sent code.
            smtp.close()
    except OSError as error:
        raise DeliveryError(type(error).__name__) from None
