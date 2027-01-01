---
name: legenz-playtest
description: Build and verify a local LeGenZ playtest spanning the Godot client, authoritative Nakama plugin and isolated PostgreSQL storage.
---

# End-to-end playtest

1. Read [ARCHITECTURE](ARCHITECTURE.md) and choose the smallest playable change.
2. Follow [backend/SKILL.md](backend/SKILL.md) for server changes and [Game/SKILL.md](Game/SKILL.md) for client changes.
3. Reproduce the issue with a seed or a specific room phase. Keep authentication tokens and unpublished guesses out of logs.
4. Exercise both seats in the changed interaction. For a new power test valid, blocked, expired and repeated commands. Check the result with the player disconnected and after rejoining.
5. Use the isolated Compose project in [TESTING](TESTING.md) for a real transport check. Match interruptions have no receipt. Completed matches have exactly one.
6. Update setup notes or the feature matrix when behavior changes. Include actual test results and any remaining deployment constraints.
