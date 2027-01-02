# LeGenZ

Win a duel. Break a tower. Open a bridge to the enemy Core.

LeGenZ is a locally hosted 5v5 game for a group of friends. You can also play a practice match against nine bots. One PC runs the server in Docker. Play in a browser on the host or use a desktop build on your own PC. Both clients come from the same editable Godot project.

![The Hall and five roles in the Godot client](Game/preview/hall.png)

## Start on one PC

1. Get the source from the `Karim` branch. If you have an older copy, keep your changes and clone this rebuild into a **new folder**.

   ```sh
   git clone --branch Karim --single-branch https://github.com/kimo18/LeGenZ.git LeGenZ-playtest
   cd LeGenZ-playtest
   ```

2. Start Docker Desktop in Linux container mode, or use Docker Engine with Compose on Linux. On Windows, complete Docker's first-run setup and confirm that `docker info` shows a running server. The first build downloads container images, Go modules, fonts for the exporter and the Godot 4.8 editor and web template. These build tools run inside Docker.
3. Run **Start Host.cmd** on Windows. From a terminal on any host, the equivalent command at the repository root is

   ```sh
   docker compose up -d --build --wait
   docker compose ps
   ```

4. On the host PC, open **[http://127.0.0.1:8080/](http://127.0.0.1:8080/)** in a browser with WebAssembly and WebGL 2. No editor is needed to play. **Play LeGenZ.cmd** on Windows prefers a local desktop export, then the installed editor, then the browser.
5. Enter a display name, keep `http://127.0.0.1:8080` and choose **Enter the Hall → Play → Practice → Open practice room**. Select **Start** to fill the other seats. Use **Next step** to advance the quick draft.

For the same player each time, use the same browser profile and URL. Clearing site data removes access to that browser identity. The installed app has its own separate player. To edit the game, import [Game/project.godot](Game/project.godot) in [Godot 4.8 Standard](https://godotengine.org/download/) and press **F5**. Rebuild the host between games to publish edits to browsers.

To stop the host, finish active matches and run **Stop Host.cmd** or `docker compose down`. Named volumes keep accounts and results. Avoid `down -v` on a real host. It removes stored records, credentials and certificates.

## Play a round

Choose Guardian for top, Scholar for middle, Duelist or Tactician for bottom, or Strategist to roam. Ban a game, pick a favorite and choose a champion and two shared skills. The first minute lets you earn gold and plan. After that, each minute gives you 40 seconds to play, 15 to farm and five to plan.

![A Scholar playing World Explorer](Game/preview/duel.png)

- Tap a choice or press its number. Use **Lock choice** or **Enter** to submit when the game requires confirmation. Other games ask you to type, trace a path, divide resources or hit a target.
- Open **Relic shop** during farming or planning. Use **Powers & gear** to select a target or trigger a power. **Q / W / R** use champion abilities and **D / F** use shared skills.
- **G** opens pings. **Tab** shows scores. **Esc** closes the current panel or opens settings. Settings include left-handed controls, larger text, reduced motion and a switch for tower and timer sounds.
- In Practice, use **Pause / Play** or **Practice tools** to skip farming, repeat a duel, pick the next game for your role, or try level 10 with extra gold. Practice does not change rank.

## Invite friends on the same LAN

The default published ports accept connections on the host PC only. Enable LAN access only on a trusted private network. No router port forwarding is needed.

1. Find the host's private IPv4 address with `ipconfig`. Replace the example address with your own. In PowerShell from the repository root run

   ```powershell
   powershell -NoProfile -File .\backend\host\lan.ps1 -Address 192.168.1.23
   ```

2. The script prints the HTTPS address and a SHA-256 fingerprint, and copies the public CA certificate to `$HOME\legenz-ca.crt`. Give friends that certificate and the matching client build. Compare the fingerprint over a separate trusted channel. Keep private keys and Docker volumes on the host.
3. On the friend's PC, open the **desktop client** and enter the exact address, for example `https://192.168.1.23:8443`. Select **Import host certificate**, verify the fingerprint and sign in. Trust is saved inside the game for this host. If a firewall blocks the connection, allow TCP 8443 only on the trusted private LAN.
4. On the host, choose **Play → Private** and share the room code. Friends choose **Join** and an open seat. Alternatively, add their Hall tags in **Friends** and invite them from the lobby. Start when ready. Empty private seats become bots.

On macOS or Linux, copy `.env.example` to `.env`, set `BIND_ADDRESS` and `GAME_HOST` to your private IPv4 address, then run the Compose start command. Use `docker compose cp caddy:/data/caddy/pki/authorities/local/root.crt ./legenz-ca.crt` and `shasum -a 256 legenz-ca.crt`. To return to local-only mode, restore the loopback defaults and run the start command again. Finish matches before changing host settings.

## Edit, test and share

| Need | Start here |
|---|---|
| Edit screens, actions or mini-games | [Game](Game/) and [client skill](Game/SKILL.md) |
| Change authoritative rules or add a question | [backend](backend/) and [server skill](backend/SKILL.md) |
| Understand service boundaries and saved data | [Architecture](ARCHITECTURE.md) and [wire format](backend/PROTOCOL.md) |
| Check playtest scope and limitations | [Feature notes](FEATURES.md) |
| Test clients, restore a backup or build a release | [Testing and exports](TESTING.md) |
| Work across client and server | [Project conventions](AGENTS.md) and [playtest skill](SKILL.md) |

The Git branch includes the Godot scenes, GDScript, source artwork, import metadata, export presets and server code. Generated clients, editor caches, host data and private keys stay out of Git. Artwork is adapted from the supplied LeGenZ player's guide. Two original sound effects were trimmed and level-matched for the client. Include the [DejaVu license](Game/ui/fonts/dejavu-license.txt) and [Godot notices](Game/web_export/) with client builds. Check rights before distributing art or binaries outside your playtest.

## If the game cannot connect

- Run `docker compose ps -a`. The initializer should exit successfully. PostgreSQL, Nakama and Caddy should all be healthy. For startup errors run `docker compose logs --tail 80 initialize postgres nakama caddy` locally. Redact credentials before sharing logs.
- If Windows reports WSL 2 is unavailable, check firmware virtualization (AMD SVM or Intel VT-x), the Virtual Machine Platform feature and any pending restart. See [Microsoft's WSL setup](https://learn.microsoft.com/en-us/windows/wsl/install-manual) and [Docker Desktop for Windows](https://docs.docker.com/desktop/setup/install/windows-install/).
- If 8080 is busy, copy `.env.example` to `.env` and change `GAME_PORT`. Open that port in the browser or use it on the desktop sign-in screen. `docker compose port caddy 8080` shows the current local endpoint. A second PC must use the host's HTTPS address, not its own loopback address.
- Keep the desktop player's `user://player.cfg` private. If a browser cannot run the game, use a desktop export or open the project in Godot. On a brief disconnect, reconnect with the same profile within 90 seconds. Restarting the server ends active rooms.
