# Working on LeGenZ

Start with [README](README.md), then [the client skill](Game/SKILL.md) or [the server skill](backend/SKILL.md). The desktop game lives in `Game/`, the game services in `backend/` and the React download site in `frontend/`. See [website instructions](frontend/README.md). Keep the case exact on Linux.

## Changes

- Ask which role, phase and player should see an action. Keep one responsibility per script. A new friend invitation belongs in `Game/social/party_invitation.gd`. Friend requests, accepting a seat and opening the socket stay in separate files.
- Render only a player's authorized snapshot. A Godot scene can collect moves and display a countdown. The Go room checks legality, time, prices, guesses, rewards and the winner.
- Name GDScript, Go and scene files with descriptive lower snake case. Include Godot-generated UID and import sidecars. Keep engine caches, test outputs, secrets and builds out of Git.
- Add or update a focused test for each rule. When a protocol field changes, change its producer, consumer, fixtures and protocol notes together.
- Do not put ten players on ten independent timers. Preserve the shared tick, receipt transaction and role rank boundaries.

## Before handing off

Run the relevant commands in [TESTING](TESTING.md). Report which checks ran, the OS and whether they reached a real Docker stack. For a browser client change, rebuild Caddy from the same revision and test sign-in and the room socket on a disposable host. Review staged paths, especially case changes and generated files. Never overwrite a teammate's remote commits or reset a player's database as part of a normal update.
