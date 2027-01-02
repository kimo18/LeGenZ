# Playtest accounts

On the host, open [LeGenZ](http://127.0.0.1:8080/) and [Mailpit](http://127.0.0.1:8025/). Use test addresses such as player@example.test. Mailpit catches every message, so this setup cannot prove ownership of a real mailbox. Use playtest-only passwords. Keep the inbox on loopback and never publish it through the tunnel.

- Register with a unique email and username. Usernames ignore case and accept 3–18 ASCII letters, digits or underscores. Passwords accept 12–128 characters.
- Enter the six-digit code within 10 minutes. Five failures lock that code. Resend after 60 seconds to replace it. If the client closed, sign in with the pending credentials to resume verification.
- A registration reserves the email and username for 24 hours from creation. Resending does not extend it. Requests remove expired rows before lookup and the background cleanup runs every five minutes. A new claimant must complete a fresh verification. Activated accounts never expire for inactivity.
- Sign in after activation. The first profile save assigns a unique base-36 tag like 0000#1A. Use Friends → Copy tag. PostgreSQL migrates legacy tags without merging identities.
- Remember me stores a bearer credential for 30 days in the local profile. Sign out clears local state and requests revocation. Existing game JWTs expire separately after 24 hours. Browser storage is specific to the current origin.

## Operations

Caddy forwards only account requests to the Python service. The database stores salted scrypt password hashes, keyed digests for codes and saved credentials, and a random private identity for internal Nakama login. The client cannot create a device account through Caddy. Protect and back up the entire accounts volume alongside PostgreSQL and host keys while services are stopped. Never commit these files. Losing the mapping loses access to profiles.

For real mail, replace the Mailpit transport in activation_mail.py with authenticated TLS delivery and host-only credentials. Update the playtest notice in the activation screen before releasing. This test setup has no password recovery or automatic migration from anonymous devices.

Run Test Project.ps1 -WithCompose for the disposable inbox test, expiry tests and game connection. The test stack uses ports 18080 and 18025.
