# LeGenZ server discovery

The [desktop client](../../Game/network/discovery/) reads the public [server.json](https://github.com/kimo18/LeGenZ/blob/server-discovery/server.json) at sign-in and on a seat reconnect. It verifies the signature, schema, HTTPS hostname and expiry before sending login data. The host and clients need accurate clocks. The client reports failure instead of connecting to an unverified fallback. A changing tunnel address no longer changes the native device identity. The first switch from an older address-bound client can create a new player profile.

## Host setup

Only the publishing PC needs this service. A clone for development can run the normal local profile without any GitHub access.

1. Use the original host's Docker volume `legenz_discovery_signer`. The publisher checks it against [public_key.txt](public_key.txt). Keep a secure backup of this private volume outside Git. Do not run two publishers against the same branch.
2. Create a [fine-grained token](https://github.com/settings/personal-access-tokens/new) limited to the **kimo18/LeGenZ** repository with **Contents → Read and write**. Only the publisher needs it. The token permission covers the repository, so protect it even though this code writes only `server-discovery/server.json`. Maintain an expiry reminder and rotate the token before it expires.
3. Save only the token as a single UTF-8 line in `.env.discovery` at the repository root. No key name, quotes, or extra filename extension. The file is ignored. Never paste it in issues, logs or chat. Compose mounts it read-only as a file under `/run/secrets` in the publisher.
4. Run **Start Public Playtest.cmd**, or use the commands below. The script selects discovery when the token file exists. If updating the token while Docker is running, recreate just the publisher so the mount sees a replaced file.

```sh
docker compose --profile discovery up -d --build --wait
docker compose --profile discovery logs --tail 10 discovery
# After replacing a token file
docker compose --profile discovery up -d --no-deps --force-recreate discovery
# Optional write check that renews the signed record without changing the game URL
docker compose --profile discovery exec -T discovery python -B publish.py --refresh
```

Look for **Published signed address** or **Already current**. The empty file leaves the service waiting. For a 401 or 403, check token expiry, repository access and branch rules. A 404 can mean a missing file, branch or repository permission. Keep this repo readable by unauthenticated clients.

The tunnel and publisher use `restart: unless-stopped`. Once started, they resume with the Docker engine. A manually stopped service stays stopped. Docker Desktop itself must start after login. Stop external access using **Stop Public Playtest.cmd** or `docker compose --profile discovery stop discovery tunnel`. The last record stays in Git history. An offline host cannot serve games.

## How publication works

The publisher polls the pinned cloudflared image's internal readiness and Quick Tunnel endpoints every ten seconds. It checks both the local and public game health routes before updating GitHub. It uses the previous file revision for conflict protection, retries temporary failures with backoff, and checks hourly for drift. The signed address is valid for seven days and renews during the final day. A normal restart with an unchanged valid address does not create a commit. The service has no Docker control socket and no database access.

The RSA signature covers the UTF-8 bytes of `legenz-v1`, the exact origin and the decimal expiry in Unix seconds separated by newlines, with no final newline. The client verifies SHA-256 and the embedded public key using Godot Crypto. The address and Git history are public. Signatures protect address integrity, not availability. An older signed record may still be replayed before expiry. GitHub caching may briefly delay the new URL.

## Moving to a permanent domain

1. Set up a named Cloudflare tunnel serving the same Caddy origin and database.
2. Set `PERMANENT_ORIGIN` to the permanent HTTPS URL in [server_address.gd](../../Game/network/server_address.gd) and export new clients. This skips discovery. Browser players open the permanent URL directly.
3. Keep the old Quick Tunnel and publisher online until old clients have upgraded. Those clients only accept signed Quick Tunnel hostnames.
4. Retire the publisher and temporary tunnel, revoke its GitHub token and remove the secret file. Remove the discovery service, signer mount and client discovery directory once the discovery path and its tests are removed. Never delete the PostgreSQL volume during this change.

## Tests

Run from the repository root. These Python tests use a disposable signing key, simulated GitHub writes and no network. The Godot check takes a saved copy of the public JSON as its argument.

```sh
docker compose --profile discovery build discovery
docker run --rm --network none -v "$PWD/backend/discovery:/tests:ro" -w /tests legenz-discovery python -B -m unittest -v test_publisher
godot --headless --path Game --script res://tests/discovery_signature.gd -- /absolute/path/to/server.json
```

Between playtests, restart just the tunnel, watch the discovery logs and compare the new URL with the branch record. Reopen an unchanged desktop build and sign in. Restarting the tunnel interrupts active players and invalidates the previous browser link.
