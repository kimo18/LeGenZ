import smtplib
from email.message import EmailMessage


def deliver(address, username, code):
    message = EmailMessage()
    message["From"] = "LeGenZ <accounts@legenz.test>"
    message["To"] = address
    message["Subject"] = "Activate your LeGenZ account"
    message.set_content(
        f"Welcome, {username}!\n\nYour activation code is {code}.\n"
        "Enter it in LeGenZ within 10 minutes. Never share this code.\n"
        "If you did not register, ignore this message. The reservation expires in 24 hours."
    )
    with smtplib.SMTP("inbox", 1025, timeout=5) as smtp:
        smtp.send_message(message)
