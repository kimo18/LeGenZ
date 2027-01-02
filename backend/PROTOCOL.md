# Transport contract

The client uses Godot HTTPRequest and WebSocketPeer to speak Nakama's HTTP and JSON WebSocket protocol. No additional SDK checkout is required. Web builds use the page origin for every call. Keep the proxy's upstream `Accept-Encoding` set to `identity` for JSON requests. The browser decodes gzip before the Godot HTTP layer reads the payload.

| Operation | Request | Reply |
|---|---|---|
| Registration | POST `/account/register` with username, email and password | Pending challenge |
| Activation | POST `/account/verify` with challenge and code, or `/account/resend` with challenge | activated or replacement challenge |
| Sign in | POST `/account/login` with username, password and remember ("yes" or "no") | Pending challenge or username, token and optional remember credential |
| Saved session | POST `/account/resume` or `/account/logout` with remember credential | Game session or signed_out |
| Profile | POST `/v2/rpc/hall?unwrap=true` with bearer JWT | Profile and public catalogue |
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
