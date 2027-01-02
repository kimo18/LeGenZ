# Transport contract

The client uses Godot HTTPRequest and WebSocketPeer to speak Nakama's HTTP and JSON WebSocket protocol. No additional SDK checkout is required. Web builds use the page origin for every call. Keep the proxy's upstream `Accept-Encoding` set to `identity` for JSON requests. The browser decodes gzip before the Godot HTTP layer reads the payload.

| Operation | Request | Reply |
|---|---|---|
| Registration | POST `/account/register` with username, email and password | Pending challenge |
| Activation | POST `/account/verify` with challenge and code, or `/account/resend` with challenge | activated or replacement challenge |
| Sign in | POST `/account/login` with username, password and remember ("yes" or "no") | Pending challenge or username, token and optional remember credential |
| Saved session | POST `/account/resume` or `/account/logout` with remember credential | Game session or signed_out |
| Profile | POST `/v2/rpc/hall?unwrap=true` with bearer JWT | Profile and public catalogue |
| Party | POST `/v2/rpc/party?unwrap=true` with bearer JWT | Members, Leader, Friends, Invitations, Pool, Waiting or Assigned |
| Admission | POST `/v2/rpc/room?unwrap=true` | Match ID, code and assigned seat |
| Cup | POST `/v2/rpc/cup?unwrap=true` | Cup bracket or a series admission ticket |
| Play | Connect `/ws?format=json&token=…`, then `match_join` | Private snapshots |
| Command | `match_data_send` opcode 1 with base64 JSON | Opcode 2 snapshot, opcode 3 on seat release |

Account requests use JSON string fields. Hall save uses the signed player name and returns Profile.Tag in XXXX#XX format. Login and activation are separate operations.

Admission reservations expire after 15 seconds. A private room requires its random code. A resume request uses the same authenticated account. The plugin binds inputs to the authenticated user and current socket session. The server rejects spectators' actions. Commands carry a request ID, action and optionally a question ID, value, target, picks or text. The last 256 request IDs per player are retained. Question locks also reject repeated submissions with fresh IDs.

```json
{"ID":"device-session-42","Action":"answer","Question":"917","Picks":[2]}
```

Slots, options and target roles are zero-based. Game IDs 1–52 follow the library. Game 0 selects the shared question scene. Snapshots use milliseconds. Read `Time` for an individual prompt and `Left` for the entire phase. A player's clock interpolates from local receipt time and never decides the score. See [command validation](nakama/internal/room/commands.go) and [snapshot projection](nakama/internal/room/snapshot.go).

The Go plugin keeps private solutions, seed material and authentication IDs out of the public card. A study card includes its clue only while studying. Avoid recording bearer tokens, WebSocket URLs or answer payloads in debug logs.

## Ranked matchmaking

Party actions are poll, invite, accept, decline, leave, queue and cancel. Invite and accept require a confirmed friend Tag. The leader selects Pool Five for exactly five members or SoloDuo for one or two. Each pool is independent. The server removes a member after 25 seconds without a Hall heartbeat. Invitations expire after 90 seconds. Leaving or timing out cancels the search and promotes the next member if necessary. Any member can cancel. Party state is in memory on the host.

The server matches compatible waiting parties in arrival order, with at most two pairs on either side. Five duos alone cannot fill two five-player teams. Role swaps stay on the same side. This version does not use rating-based matching. Each client receiving Assigned calls room with Action collect within 30 seconds. The server looks up its assigned room and seat using the authenticated user. Direct queue and code-based player entry are disabled for ranked. A failed assembly or readiness check returns the remaining players to the Hall. The party ends at assignment. Both queues use the existing per-role Ranked records.
