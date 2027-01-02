# Playtest accounts

## Gmail setup

Only the host configures mail. Enable [Google 2-Step Verification](https://myaccount.google.com/signinoptions/two-step-verification) and create a [Google app password](https://myaccount.google.com/apppasswords) for LeGenZ. On Windows run **Configure Gmail.cmd** from the repository root. Enter the sender address and the app password at the hidden prompt. Never enter the main account password.

On other platforms create a private `.env.mail/gmail` file under the repository root with the Gmail address on line one and the app password on line two. Keep it readable by the accounts service (UID 65534) and restrict access to that service and the host owner. This ignored directory mounts read-only. Credentials reload on each send. Revoke the app password if compromised.

The service sends one message per player over Gmail SMTP with verified TLS on port 465. Limits are five messages per address and 30 total every ten minutes, and 350 per 24-hour window. Google may impose additional [sending limits](https://support.google.com/mail/answer/22839). Delivery failures roll back registration or preserve the prior code on resend. No code is returned to the client or printed in logs.

## Signing in

- Register with a unique email and username. Usernames ignore case and accept 3–18 ASCII letters, digits or underscores. Passwords accept 12–128 characters.
- Enter the six-digit code within 10 minutes. Five failures lock that code. Resend after 60 seconds to replace it. If the client closed, sign in with the pending credentials to resume verification.
- A registration reserves the email and username for 24 hours from creation. Resending does not extend it. Requests remove expired rows before lookup and the background cleanup runs every five minutes. A new claimant must complete a fresh verification. Activated accounts never expire for inactivity.
- Sign in after activation. The first profile save assigns a unique base-36 tag like 0000#1A. Use Friends → Copy tag. PostgreSQL migrates legacy tags without merging identities.
- Remember me stores a bearer credential for 30 days in the local profile. Sign out clears local state and requests revocation. Existing game JWTs expire separately after 24 hours. Browser storage is specific to the current origin.

## Operations

Caddy forwards only account requests to the Python service. The database stores salted scrypt password hashes, keyed digests for codes and saved credentials, and a random private identity for internal Nakama login. The client cannot create a device account through Caddy. Protect and back up the entire accounts volume alongside PostgreSQL and host keys while services are stopped. Never commit these files. Losing the mapping loses access to profiles.

Run Test Project.ps1 -WithCompose for offline SMTP mocks, recipient isolation, expiry tests and a real game connection on disposable port 18080. This stack does not mount Gmail credentials.
