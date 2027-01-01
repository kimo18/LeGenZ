# Local architecture

```text
Windows / Linux / macOS Godot clients
   └── HTTP + WS on loopback or HTTPS + WSS on the LAN
       └── Caddy  /  8080 loopback  /  8443 TLS
           └── Nakama 3.32.1  /  private 7350
               ├── Go plugin  /  one authoritative room per match
               └── PostgreSQL 16  /  private 5432
```

The host runs three long-lived containers. A fourth, short-lived initializer generates credentials on the first launch. The Godot app runs on each player's device. It has no database connection. [Compose](compose.yaml) defines the service lifetimes, networks and volumes.

| Component | Responsibility | Entry point |
|---|---|---|
| Godot | Screens, input, local preferences, artwork and interpolation | [Main scene](Game/main.tscn) |
| Caddy | Client routes, upgrades and local TLS | [Caddyfile](backend/caddy/Caddyfile) |
| Initializer | Create random host-only credentials once | [generate.sh](backend/initialize/generate.sh) |
| Nakama | Device login, friends, admission, sockets and room scheduling | [module.go](backend/nakama/module.go) |
| Gameplay | Draft, board generation, private submissions, server clocks and combat | [Room](backend/nakama/internal/room/) |
| PostgreSQL | Account records, questions, roles, mastery, history and receipts | [Schema](backend/nakama/internal/records/schema.sql) |

## Room model

Each room owns ten seats. The first five are Blue, the rest Red. Role order is Guardian, Strategist, Scholar, Duelist, Tactician. Both sides draw from the same server seed per matchup. Nakama dispatches room events at 10 Hz. An arriving message advances the simulation to its server receive time. An answer at or beyond its deadline is late.

A standard draft lasts 15 + 30 + 25 + 50 seconds. The opening minute has eleven five-second farm tasks and five seconds to plan. Next minutes have 40 seconds for five concurrent duels or one team event, 15 to farm and five to plan. Hits use the pre-settlement map. A fallen tower absorbs excess damage. The next hit on that bridge reaches the Core. Overtime begins at 30 minutes and a tied map at 32 minutes triggers a final quiz.

The server sends a separate view to each seat. The same user can reconnect for 90 seconds. Spectators receive ten-second delayed building totals. Room state, invitations to an active seat and tournament brackets depend on the running server. The single-node directory and bracket maps require a redesign before multi-node hosting.

## Records

Nakama owns accounts and friendships. The plugin maintains the `legenz` schema in the same private PostgreSQL database. The startup migration seeds versioned English questions and loads approved versions into memory. Add a new version instead of changing an existing published answer. Restart Nakama to refresh the bank.

A completed match inserts its unique receipt, per-player history, mastery and ranked updates in a single transaction. Repeated requests for an already committed receipt have no effect. A database outage triggers retries while the room remains alive. A process failure before commit cancels the match. A database backup restores records, not a live board.

Only the loopback HTTP port is open by default alongside loopback TLS. The optional LAN script binds the TLS port to the selected private IPv4 address. Do not forward it through a router. The database link stays on an internal Docker network. Internet deployment would require separate operational security, verified database TLS, suitable public certificates and a reviewed moderation model.
