# Testing and distribution

Run commands from the repository root. Only the host needs Docker. Developing locally outside Docker also requires the Godot 4.8 Standard editor and Go 1.25 or newer. Build the production plugin with [its Dockerfile](backend/nakama/Dockerfile) so it uses the server's Go toolchain.

## Check the project on Windows

With `go` and a console Godot executable on your PATH, run

```powershell
& '.\Test Project.ps1'
```

If Godot is elsewhere, add `-Godot 'C:\path\to\Godot_console.exe'`. The script runs Go tests and vet, imports the Godot resources, opens the scenes, and connects the real Godot client to a temporary loopback test peer. It generates real server snapshots and checks screen layout with both default and larger text. The test peer exercises the protocol against the Go room in memory. It cannot detect plugin loading, proxy or container startup issues.

To include the live stack, use `& '.\Test Project.ps1' -WithCompose`. This also builds a uniquely named Compose project on loopback port 18080 with an isolated SMTP mock. It checks registration, activation, expiration, saved sessions and friend tags. The probe checks the web entry point, content types, license files and response encoding. Ten temporary players sign in, join one private match, advance the draft, submit answers and repeat the same request. The probe also forms two five-player groups and a mixed solo/duo roster in separate matches, checking that each reaches role selection. The Godot party UI test uses the disposable accounts to accept a friend request, invite a second player and queue and cancel as a duo. Use `-WithCompose -Rooms 10` for ten simultaneous rooms. Each room waits until every seat in all ten rooms is connected before it starts. This is a short concurrency check on the Docker network. The script removes only that disposable stack and its test volumes when it finishes.

## Run individual checks

```sh
go -C backend/nakama test -count=1 ./...
go -C backend/nakama vet ./...
go -C backend/nakama/integration vet ./...
go -C backend/nakama test ./internal/room -bench BenchmarkHundredSeats -benchmem
docker compose config --quiet
godot --headless --path Game --import
godot --headless --path Game --script res://tests/check_resources.gd
```

The benchmark simulates ten independent rooms, including encoding per-seat views. It measures neither network capacity nor device latency. The room tests include deadline checks, disconnects, duplicate commands, simultaneous damage, partner privacy, practice and rank rules.

To run the Godot transport and UI checks on macOS or Linux, put the editor on PATH as `godot`, then run

```sh
export GODOT_BIN="$(command -v godot)"
export GODOT_PROJECT="$PWD/Game"
export LEGENZ_FIXTURES="$(mktemp)"
go -C backend/nakama/integration test -count=1 -v -run '^Test(ClientFixtures|GodotWire)$'
godot --headless --path Game res://tests/screen_smoke.tscn -- --profile=screen_check "--fixtures=$LEGENZ_FIXTURES"
godot --headless --path Game res://tests/screen_smoke.tscn -- --profile=screen_check --large "--fixtures=$LEGENZ_FIXTURES"
```

Check for `SCREEN PASS`, zero layout violations and no script errors. To inspect rendered screens, omit `--headless` and pass `--captures=/absolute/path/to/an/existing/folder` after the standalone `--`. Fixtures exercise synthetic matches, including private content. Do not package them in player builds.

## Test a separate Docker host

The following commands are for an isolated test project. Choose a unique name if you already have a project named `legenzcheck`. They leave its data volumes in place after shutdown.

```sh
export GAME_PORT=18080
docker compose -p legenzcheck -f compose.yaml -f backend/compose.test.yaml up -d --build --wait caddy
docker compose -p legenzcheck -f compose.yaml -f backend/compose.test.yaml run --rm --build probe
docker compose -p legenzcheck -f compose.yaml -f backend/compose.test.yaml down
unset GAME_PORT
```

Before shutdown, test the web game at [http://127.0.0.1:18080/](http://127.0.0.1:18080/). Register using the disposable stack’s fixed test code 123456, sign in, open Practice and reach farming. Reload the tab, use the same profile and check **Rejoin → Reconnect** within 90 seconds. Use the test stack for this so it creates no real player records. To run the larger network test on this stack, add `-e LEGENZ_TEST_ROOMS=10` before `probe` in the run command.

For a desktop smoke test before shutting that stack down, run `godot --headless --path Game res://tests/wire.tscn -- --profile=wire_check --url=http://127.0.0.1:18080`. Look for `WIRE PASS`. First run `backend/accounts/check_flow.ps1` on a fresh disposable stack to create WireCheck. The wire test signs in and sends a farm answer. For a manual two-player session, launch a second client with `-- --profile=second_player` and join the first player's room code.

To exercise a complete match against nine bots, leave the disposable stack running on port 18080 and run

```sh
godot --headless --path Game res://tests/complete_practice.tscn -- --profile=complete_practice
```

This check buys an item, skips breaks, locks a duel answer, disconnects and reconnects, then waits for the server to finish the game. It checks match history for the resulting Practice receipt and zero mastery. Allow up to 36 minutes. Look for `REJOIN PASS` followed by `COMPLETE PRACTICE PASS`. Run only one copy at a time.

## Public link check

Follow [the public playtest steps](README.md#share-a-temporary-public-playtest). Open the resulting link on a device off the host network. Verify username and password sign-in with the code emailed to the player during registration. Check the Hall, join a private room and submit a timed answer. The game should use HTTPS and WSS automatically. The automated wire test accepts only a disposable loopback URL.

## Persistence and recovery

Set `LEGENZ_TEST_DATABASE` only to a disposable, empty PostgreSQL database under your control. Then run `go -C backend/nakama/integration test -count=1 -v -run '^TestAtomicReceipt$'`. This writes test profiles, creates the schema and checks duplicate and failed settlements. Never use the live player database for this test.

With the real host running, a Windows host can save a custom-format PostgreSQL backup and verify it in a fresh database on the same server.

```powershell
$backup = Join-Path $HOME ("LeGenZ-{0}.dump" -f (Get-Date -Format yyyyMMdd-HHmmss))
.\backend\postgres\backup.ps1 -Destination $backup
.\backend\postgres\verify_restore.ps1 -Backup $backup
```

The verifier loads the archive, counts receipts and drops its temporary database. Protect backups as private player data. Store copies outside the repository. These files do not contain host volume credentials, CA private keys or live rooms. Keep a separate protected recovery plan for host volumes.

## Export clients

The default Docker build exports the browser game and serves it from Caddy. For a manual web export, create `Game/builds/Web` and run `godot --headless --path Game --export-release Web` with the Godot 4.8 templates installed. Serve the resulting files from the same origin as the RPC and socket routes. The editable project and all four presets remain in [Game](Game/).

For desktop builds, install matching Godot 4.8 export templates in the editor. Under **Project → Export**, select **Windows**, **Linux** or **macOS**. Create the target folder first if exporting with the command line. For example

```sh
mkdir -p Game/builds/Windows Game/builds/Linux Game/builds/macOS
godot --headless --path Game --export-release Windows
godot --headless --path Game --export-release Linux
godot --headless --path Game --export-release macOS
```

Keep `LeGenZ.pck` beside its executable on Windows and Linux. Preserve the executable bit on Linux. The macOS preset targets a universal application. Sign and notarize using an appropriate Mac before public distribution. Include the [Godot license and third-party notices](https://godotengine.org/license/) and the [DejaVu notices](Game/ui/fonts/dejavu-license.txt) with builds. Package only client output. Never send the host's configuration, databases, credentials or local device profile with the client.

Use the same Git revision on the host and all clients. After changes, rebuild the server with `docker compose up -d --build --wait` between matches and re-export the clients. If a local export is present, **Play LeGenZ.cmd** uses that export. Press **F5** in the editor to run your latest source changes.
