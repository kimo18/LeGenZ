---
name: legenz-authority
description: Modify a LeGenZ room rule, server check, challenge, database migration or Compose service.
---

# Server work

1. Identify the owner. Proxy routes live under `caddy/`, credential creation under `initialize/`, the database image in Compose and all room code in `nakama/`.
2. Add a mini-game in `nakama/internal/games/<name>.go`. Return private tasks and a public card. Reject invalid indices, shapes, quantities, repeated moves and unbounded text. Use the room RNG for equal decks and reproducible tests.
3. Wire server time and payout rules through `internal/room/`. Stage all damage against the same pre-hit buildings. Keep special rules in a focused file. Never serialize a task, player or room directly to the client.
4. Place durable data in `internal/records/`. Use parameterized statements and backwards-compatible migrations. A unique receipt and all ten player updates share one SQL transaction. Run the duplicate and rollback tests against an isolated database.
5. Keep the Nakama server and plugin builder on the same tag. Verify the exact `nakama-common` and protobuf dependencies in the server release. Run Go tests and Compose validation as described in [TESTING](../TESTING.md).
6. A host only exposes Caddy. Do not publish the database, Nakama API, management port, admin console, module credentials or private CA key.


For tunnel updates, follow [discovery](discovery/README.md). Keep the GitHub token, signing key and Docker control socket out of player builds. Check the signed record and the no-change path before rotating the tunnel.
