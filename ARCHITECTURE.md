# Local architecture

```text
Godot browser client or Windows / Linux / macOS desktop client
   └── HTTP + WS on loopback or HTTPS + WSS via Cloudflare Tunnel
       └── Caddy  /  8080 loopback and private Docker network
           ├── Accounts  /  private 8081 → SQLite + Mailpit (host inbox 127.0.0.1:8025)
           └── Nakama 3.32.1  /  private 7350
               ├── Go plugin  /  one authoritative room per match
               └── PostgreSQL 16  /  private 5432
```

The local host runs five long-lived containers. Public mode adds cloudflared. Discovery adds the address publisher. A short-lived initializer generates credentials on the first launch. The Godot app runs on each player's device. It has no database connection. [Compose](compose.yaml) defines the service lifetimes, networks and volumes.

| Component | Responsibility | Entry point |
|---|---|---|
| Godot | Screens, input, local preferences, artwork and interpolation | [Main scene](Game/main.tscn) |
| Caddy | Static web game, client routes, WebSocket upgrades and compressed browser assets | [Caddyfile](backend/caddy/Caddyfile) |
| Initializer | Create random host-only credentials once | [generate.sh](backend/initialize/generate.sh) |
| Accounts | Registration, verification, password and saved sessions | [Accounts](backend/accounts/README.md) |
| Mailpit | Host-only test inbox | [Compose](compose.yaml) |
| Nakama | Game sessions, friends, admission, sockets and room scheduling | [module.go](backend/nakama/module.go) |
| Gameplay | Draft, board generation, private submissions, server clocks and combat | [Room](backend/nakama/internal/room/) |
| PostgreSQL | Account records, questions, roles, mastery, history and receipts | [Schema](backend/nakama/internal/records/schema.sql) |

## Browser delivery

[Game/Dockerfile](Game/Dockerfile) imports the project and exports the single-threaded Web preset in a temporary Linux build stage. [The installer](Game/web_export/install_editor.py) verifies pinned release hashes for the editor and the template. Only the game export and license notices go into the Caddy image. A host needs Linux containers on amd64 or arm64 and internet access for a first build. The running game has no CDN dependency.

Caddy serves the client from the same origin as the API and socket. The browser uses that origin for both, including a custom local port. The browser verifies HTTPS itself. Native clients use normal TLS verification and [signed address discovery](backend/discovery/README.md). Local and fixed-domain overrides bypass discovery. The proxy asks Nakama for uncompressed API responses to avoid double decompression in the web client. A health check requests both the home page and the Nakama health route.

## Room model

Each room owns ten seats. The first five are Blue, the rest Red. Role order is Guardian, Strategist, Scholar, Duelist, Tactician. Both sides draw from the same server seed per matchup. Nakama dispatches room events at 10 Hz. An arriving message advances the simulation to its server receive time. An answer at or beyond its deadline is late.

A standard draft lasts 15 + 30 + 25 + 50 seconds. The opening minute has eleven five-second farm tasks and five seconds to plan. Next minutes have 40 seconds for five concurrent duels or one team event, 15 to farm and five to plan. Hits use the pre-settlement map. A fallen tower absorbs excess damage. The next hit on that bridge reaches the Core. Overtime begins at 30 minutes and a tied map at 32 minutes triggers a final quiz.

The server sends a separate view to each seat. The same user can reconnect for 90 seconds. Spectators receive ten-second delayed building totals. Room state, invitations to an active seat and tournament brackets depend on the running server. The single-node directory and bracket maps require a redesign before multi-node hosting.

## Records

Nakama owns accounts and friendships. The plugin maintains the `legenz` schema in the same private PostgreSQL database. The startup migration seeds versioned English questions and loads approved versions into memory. Add a new version instead of changing an existing published answer. Restart Nakama to refresh the bank.

A completed match inserts its unique receipt, per-player history, mastery and ranked updates in a single transaction. Repeated requests for an already committed receipt have no effect. A database outage triggers retries while the room remains alive. A process failure before commit cancels the match. A database backup restores records, not a live board.

Only the loopback HTTP port is published. The optional public profile runs cloudflared on the edge network with Caddy. Cloudflare terminates public HTTPS and WSS and sends the requests over the outbound tunnel. The connector forwards them to `http://caddy:8080` inside Docker. The database and game server remain on internal Docker networks. The public address is published on a separate server-discovery branch. It is excluded from the source branch and game packages. Never forward database or game server ports. Use a named hostname, rate limits, access and moderation policies and a recovery plan before a production launch.
