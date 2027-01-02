# Local playtest scope

This build uses the LeGenZ Player’s Guide, edition 02, and first-playtest architecture as its design references. The guide's illustrated matches are examples. The room computes each outcome from actual submissions.

## Modes

| Mode | Who plays | What changes |
|---|---|---|
| Practice | One person and nine bots | Quick draft, pausing, phase skips, ability reset and role game selection. No rank or mastery. |
| Custom | One to ten people | Room code, team and role selection, optional quick draft and half building HP. The host fills empty seats with bots. |
| Core Siege • Ranked 5v5 | Two parties of five | Both leaders queue their entire team. Ten players confirm before draft. |
| Core Siege • Solo/Duo | Parties of one or two | The host forms two teams of five, preserving pairs. No bots or full stacks. |
| Watch | Room code | Delayed map, building totals and clock. Spectators have no player controls. |

## Playtest checklist

| Role | Lane | Good first games |
|---|---|---|
| Guardian | Top | 21 Photographic Memory · 24 Memory Grid · 26 Spot the Difference |
| Strategist | Chosen route | 12 Escape Route · 14 Resource Empire · 15 Prisoner's Dilemma |
| Scholar | Middle | 01 World Explorer · 02 Timeline · 09 Closest Wins |
| Duelist | Bottom | 31 Math Blitz · 34 Word Scramble · 37 True or False |
| Tactician | Bottom | 41 Two Truths, One Lie · 45 Bluff Master · 47 Word Connection |

The [Godot scene index](Game/minigames/scene_index.gd) and [Go catalogue](backend/nakama/internal/games/catalog.go) use the same 52 IDs. Games 46, 49, 50 and 52 are team events. Game 51 belongs to the Strategist. Shared input scenes handle repeated mechanics such as choosing cards, typing, drawing paths and allocating resources. Game-specific grading lives on the server.

- There are 15 champions, eight shared skills and 40 shop entries. Gear, supply, XP and gold are match-local. Open **Champions** and **Relics** in the Hall to see effects and costs.
- Five duels settle together. A standard tower starts at 3,000 HP and the Core at 5,000. A hit that breaks a tower stops there. Later hits along that bridge can reach the Core.
- Dragons appear at minutes 4, 9, 12, 16, 20, 24 and 28. The Oracle appears at minute 8 and the Titan at 15. Team games replace normal duels at 11 and 21. Overtime begins at 30. If Core health and combined tower health still tie at 32, a five-question quiz decides the result or a draw.
- Both Strategists can volunteer to partner their Tacticians. Both pairs need humans for partner play. Private Draw and Guess supports freehand ink and three guesses. Ranked uses shapes. Some clue games use a limited vocabulary or an automated partner. A freehand sketch goes only to the partner.
- The Hall shows the signed-in player above the party, incoming requests and online and offline friends. Profiles support friend requests, room invitations, private messages, blocking, reports, history, mastery and per-role rankings. The match screen offers preset pings and assists.

## Limits to plan around

- A single local Nakama instance owns live rooms, admission and tournament state. Restarting it ends active games and cups. PostgreSQL preserves completed receipts and account records. Backups contain player data. Store them privately.
- Open queues use available local roles. There is no global skill or latency matching, cross-host identity, voice chat, public matchmaking infrastructure or automatic seasonal reset.
- This is a playable interpretation of the guide. Some illustrations, cinematic introductions, partner interactions and rewards are simplified. Art and controls target a landscape desktop window or browser with WebGL 2. Web and desktop profiles are separate. Mobile signing, phone safe areas and physical touchscreen validation remain separate work.
- The English [seed bank](backend/nakama/internal/games/questions.json) contains 44 sample questions alongside generated and game-specific challenges. The seed status allows local testing. A human editorial review and the guide's proposed 5,000-question library are still outstanding. Keep spoilers, ambiguous alternatives and outdated answers out of a live competition.
- Automated checks cover room rules, serialization and a short network test with up to 100 test connections across ten rooms. They do not establish a device limit or competitive fairness. Try ten real players on the intended network, measure late answers and reconnects, and verify a database restore before using a ranked board for a competition.
