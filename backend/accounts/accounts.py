from contextlib import closing
import hashlib
import hmac
import re
import secrets
import sqlite3
import time
from pathlib import Path

from activation_mail import deliver

DATABASE = "/data/accounts.sqlite3"
DAY = 86400


class Reject(Exception):
    pass


def initialize():
    key = Path(DATABASE + ".key")
    if not key.exists():
        key.write_bytes(secrets.token_bytes(32))
    global pepper
    pepper = key.read_bytes()
    with closing(sqlite3.connect(DATABASE)) as db, db:
        db.executescript("""
            CREATE TABLE IF NOT EXISTS players(
                name TEXT PRIMARY KEY COLLATE NOCASE, email TEXT UNIQUE COLLATE NOCASE,
                salt BLOB, password BLOB, identity TEXT UNIQUE,
                deadline INTEGER, challenge TEXT UNIQUE, code BLOB, sent INTEGER, attempts INTEGER
            );
            CREATE TABLE IF NOT EXISTS sessions(
                digest BLOB PRIMARY KEY, name TEXT, expires INTEGER
            );
            CREATE TABLE IF NOT EXISTS limits(
                bucket TEXT PRIMARY KEY, hits INTEGER, until_time INTEGER
            );
        """)


def digest(text):
    return hmac.digest(pepper, text.encode(), "sha256")


def derive(password, salt):
    return hashlib.scrypt(password.encode(), salt=salt, n=2**17, r=8, p=1, maxmem=192 << 20)


def cleanup(db, now):
    db.execute("DELETE FROM players WHERE deadline <= ?", (now,))
    db.execute("DELETE FROM sessions WHERE expires <= ?", (now,))
    db.execute("DELETE FROM limits WHERE until_time <= ?", (now,))


def limit(db, bucket, maximum, now, window=600):
    hits = db.execute("""INSERT INTO limits VALUES (?,1,?)
        ON CONFLICT(bucket) DO UPDATE SET hits=hits+1 RETURNING hits""",
        (bucket, now + window)).fetchone()[0]
    if hits > maximum:
        raise Reject("Too many attempts. Try again later.")


def mail_budget(db, email, now):
    limit(db, "send:" + email.lower(), 5, now)
    limit(db, "mail:burst", 30, now)
    limit(db, "mail:daily", 350, now, DAY)


def issue(db, name, email, now):
    challenge = secrets.token_urlsafe(32)
    code = f"{secrets.randbelow(1000000):06d}"
    db.execute("""UPDATE players SET challenge=?,code=?,sent=?,attempts=0 WHERE name=?""",
               (challenge, digest(challenge + code), now, name))
    deliver(email, name, code)
    return {"challenge": challenge}


def process(db, action, data, now):
    name = data.get("username", "").strip()
    password = data.get("password", "")
    if action in ("register", "login"):
        limit(db, "name:" + name.lower(), 12, now)
        row = db.execute("SELECT * FROM players WHERE name=?", (name,)).fetchone()
    if action == "register":
        email = data.get("email", "").strip()
        if not re.fullmatch(r"[a-zA-Z0-9_]{3,18}", name):
            raise Reject("Use 3–18 letters, numbers or underscores.")
        if (len(email) > 254 or ".." in email or email.startswith(".") or ".@" in email
                or not re.fullmatch(r"[\w.+-]{1,64}@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+", email, re.ASCII)):
            raise Reject("Enter a valid email address.")
        if not 12 <= len(password) <= 128 or password.isspace():
            raise Reject("Use a password with 12–128 characters.")
        if row or db.execute("SELECT 1 FROM players WHERE email=?", (email,)).fetchone():
            raise Reject("Name or email in use. Sign in to finish a pending registration.")
        mail_budget(db, email, now)
        salt = secrets.token_bytes(16)
        db.execute("""INSERT INTO players(name,email,salt,password,identity,deadline)
                      VALUES(?,?,?,?,?,?)""",
                   (name, email, salt, derive(password, salt), secrets.token_hex(32), now + DAY))
        return issue(db, name, email, now)
    if action in ("verify", "resend"):
        challenge = data.get("challenge", "")
        row = db.execute("SELECT * FROM players WHERE challenge=? AND deadline>?",
                         (challenge, now)).fetchone()
        if not row:
            raise Reject("Registration expired or replaced. Sign in or register again.")
        if action == "resend":
            if now < row["sent"] + 60:
                raise Reject("Please wait a minute between codes.")
            mail_budget(db, row["email"], now)
            return issue(db, row["name"], row["email"], now)
        if now >= row["sent"] + 600 or row["attempts"] >= 5:
            raise Reject("Code expired or locked. Request a new code.")
        code = data.get("code", "")
        if not hmac.compare_digest(row["code"], digest(challenge + code)):
            db.execute("UPDATE players SET attempts=attempts+1 WHERE challenge=?", (challenge,))
            raise Reject("Incorrect activation code. Check your latest email.")
        db.execute("""UPDATE players SET deadline=NULL,challenge=NULL,code=NULL,sent=NULL,
                      attempts=NULL WHERE challenge=?""", (challenge,))
        return {"activated": True}
    if action == "login":
        result = derive(password, row["salt"] if row else bytes(16))
        if not row or not hmac.compare_digest(result, row["password"]):
            raise Reject("Incorrect username or password.")
        if row["deadline"]:
            return {"challenge": row["challenge"]}
        if data.get("remember") == "yes":
            token = secrets.token_urlsafe(32)
            db.execute("INSERT INTO sessions VALUES(?,?,?)", (digest(token), row["name"], now+30*DAY))
            return {"identity": row["identity"], "username": row["name"], "remember": token}
    elif action in ("resume", "logout"):
        key = digest(data.get("remember", ""))
        if action == "logout":
            db.execute("DELETE FROM sessions WHERE digest=?", (key,))
            return {"signed_out": True}
        row = db.execute("""SELECT p.* FROM sessions s JOIN players p ON p.name=s.name
                            WHERE s.digest=? AND s.expires>? AND p.deadline IS NULL""",
                         (key, now)).fetchone()
        if not row:
            raise Reject("Saved sign-in expired. Sign in again.")
    else:
        raise Reject("Unknown account action.")
    return {"identity": row["identity"], "username": row["name"]}


def request(action, data):
    with closing(sqlite3.connect(DATABASE, timeout=10)) as db, db:
        db.row_factory = sqlite3.Row
        db.execute("BEGIN IMMEDIATE")
        now = int(time.time())
        cleanup(db, now)
        try:
            limit(db, "total", 600, now)
            return process(db, action, data, now)
        except Reject as error:
            # Persist failed attempts. Delivery and database errors roll back instead.
            return {"message": str(error)}
