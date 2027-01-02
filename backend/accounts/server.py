from contextlib import closing
import base64
import json
import os
import sqlite3
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.request import Request, urlopen

import accounts
from activation_mail import DeliveryError


def game_session(result):
    device = result.pop("identity")
    payload = {"id": device, "vars": {"player": result["username"]}}
    req = Request("http://nakama:7350/v2/account/authenticate/device?create=true",
                  json.dumps(payload).encode(),
                  {"Content-Type": "application/json", "Authorization": "Basic " + base64.b64encode(b"legenz-local:").decode()})
    with urlopen(req, timeout=5) as response:
        result["token"] = json.load(response)["token"]


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_POST(self):
        try:
            self.connection.settimeout(8)
            size = int(self.headers.get("Content-Length", "0"))
            if not 0 < size <= 4096 or self.headers.get_content_type() != "application/json":
                raise ValueError()
            data = json.loads(self.rfile.read(size))
            if not isinstance(data, dict) or not all(isinstance(v, str) for v in data.values()):
                raise ValueError()
            result = accounts.request(self.path.removeprefix("/account/"), data)
            if "identity" in result:
                game_session(result)
        except DeliveryError as error:
            print("Activation mail unavailable:", str(error))
            result = {"message": "Could not send the email. Check your address and try again later."}
        except ValueError:
            result = {"message": "Invalid account request."}
        except Exception as error:
            print("Account request failed:", type(error).__name__)
            result = {"message": "Account service unavailable. Please retry."}
        body = json.dumps(result).encode()
        self.send_response(400 if "message" in result else 200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Cache-Control", "no-store")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


def purge():
    while True:
        try:
            with closing(sqlite3.connect(accounts.DATABASE)) as db, db:
                accounts.cleanup(db, int(time.time()))
        except sqlite3.Error:
            print("Account cleanup will retry")
        time.sleep(300)


if __name__ == "__main__":
    os.umask(0o077)
    accounts.initialize()
    threading.Thread(target=purge, daemon=True).start()
    ThreadingHTTPServer(("0.0.0.0", 8081), Handler).serve_forever()
