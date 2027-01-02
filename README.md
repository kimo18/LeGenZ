# LeGenZ

Win a duel. Break a tower. Open a bridge to the enemy Core.

LeGenZ is a locally hosted 5v5 game for a group of friends. You can also play a practice match against nine bots. One PC runs the server in Docker. Share one temporary browser link with friends or play locally. Only the host needs Docker. Both clients come from the same editable Godot project.

![The Hall and five roles in the Godot client](Game/preview/hall.png)

## The Hall

After signing in, use **+ Friends** to add people by username or friend tag. Accept requests in the left sidebar. Use **+** beside an online friend to invite them to a party. The party leader opens **Play → Core Siege** and chooses **Ranked 5v5** (exactly five) or **Solo / Duo** (one or two). Teams are filled with real players. Duos stay together. All ten players confirm the match before role swaps and drafting.

![Solo and duo queue with sample friends](Game/preview/party.png)

Play also includes **Practice** with nine bots and **Custom** with room codes. Open **Profile** for career progress and the shop icon for item prices and effects. Purchases happen during matches.

## Download website

The [React landing page](frontend/README.md) runs in its own Docker container on [localhost:3000](http://127.0.0.1:3000). Start the game host first. Use **Configure ngrok.cmd** once and **Start Website.cmd** to publish the site. **Stop Website.cmd** stops only the website and its ngrok tunnel. The three desktop archives are served by the game backend from the host’s ignored `Game/builds` directory.

## Start on one PC

1. Get the source from the `Karim` branch. If you have an older copy, keep your changes and clone this rebuild into a **new folder**.

   ```sh
   git clone --branch Karim --single-branch https://github.com/kimo18/LeGenZ.git LeGenZ-playtest
   cd LeGenZ-playtest
   ```

2. Configure [Gmail activation](backend/accounts/README.md) on the host using **Configure Gmail.cmd**. Start Docker Desktop in Linux container mode, or use Docker Engine with Compose on Linux. On Windows, complete Docker's first-run setup and confirm that `docker info` shows a running server. The first build downloads container images, Go modules, fonts for the exporter and the Godot 4.8 editor and web template. These build tools run inside Docker.
3. Run **Start Host.cmd** on Windows. From a terminal on any host, the equivalent command at the repository root is

   ```sh
   docker compose up -d --build --wait
   docker compose ps
   ```

4. On the host PC, open **[http://127.0.0.1:8080/](http://127.0.0.1:8080/)** in a browser with WebAssembly and WebGL 2. No editor is needed to play. **Play LeGenZ.cmd** on Windows prefers a local desktop export, then the installed editor, then the browser.
5. Choose **Create account**, enter an email, username and matching passwords. Check your email and enter the six-digit code in the game, then **Sign in → Play → Practice → Open practice room**. Select **Start** to fill the other seats. Use **Next step** to advance the quick draft.

Use the same account on desktop and web. **Remember me** stores a 30-day session on this device. Choose **Sign out** on a shared PC. Old guest profiles are kept separately and do not transfer by name. See [account setup](backend/accounts/README.md).

To edit the game, import [Game/project.godot](Game/project.godot) in [Godot 4.8 Standard](https://godotengine.org/download/) and press **F5**. Rebuild the host between games to publish edits to browsers.

To stop the host, finish active matches and run **Stop Host.cmd** or `docker compose --profile discovery down`. Named volumes keep accounts and results. Avoid `down -v` on a real host. It removes stored records, credentials and certificates.

## Play a round

Choose Guardian for top, Scholar for middle, Duelist or Tactician for bottom, or Strategist to roam. Ban a game, pick a favorite and choose a champion and two shared skills. The first minute lets you earn gold and plan. After that, each minute gives you 40 seconds to play, 15 to farm and five to plan.

![A Scholar playing World Explorer](Game/preview/duel.png)

- Tap a choice or press its number. Use **Lock choice** or **Enter** to submit when the game requires confirmation. Other games ask you to type, trace a path, divide resources or hit a target.
- Open **Relic shop** during farming or planning. Use **Powers & gear** to select a target or trigger a power. **Q / W / R** use champion abilities and **D / F** use shared skills.
- **G** opens pings. **Tab** shows scores. **Esc** closes the current panel or opens settings. Settings include left-handed controls, larger text, reduced motion and a switch for tower and timer sounds.
- In Practice, use **Pause / Play** or **Practice tools** to skip farming, repeat a duel, pick the next game for your role, or try level 10 with extra gold. Practice does not change rank.

## Share a temporary public playtest

1. On the host PC, run **Start Public Playtest.cmd**. This starts the game and one outbound Cloudflare connector. The designated host also starts the [GitHub publisher](backend/discovery/README.md) when its token file exists. The console prints the current HTTPS link. Keep the PC, Docker and the tunnel running.
2. Send that link to your friends. Each player receives their own activation email. There are no server fields, certificate imports or downloads to configure.
3. Create a match using **Play → Custom → Create**. Share the room code separately. Friends choose **Play → Custom → Join**, enter the code and choose an available seat.
4. Use **Stop Public Playtest.cmd** to close internet access while keeping local play available. **Stop Host.cmd** stops everything. Starting the local host alone does not turn off an already running tunnel.

Run these commands from the checkout for the same setup on other systems. Read the latest HTTPS link from the tunnel log after it registers.

```sh
docker compose --profile public up -d --build --wait
docker compose --profile public logs --tail 60 tunnel
# When the public session is finished
docker compose --profile public stop tunnel
```

[Cloudflare Quick Tunnels](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/) are temporary. A restart can change the URL. Browser storage is specific to the URL, so you may need to sign in again after a link change. Cloudflare processes public connections. Keep sensitive information out of this playtest. Use a named tunnel and stable domain for a permanent deployment.

### Desktop clients and automatic discovery

Download the updated desktop build and sign in with your verified account. The game reads the latest signed address from the [server-discovery branch](https://github.com/kimo18/LeGenZ/tree/server-discovery) when signing in or reconnecting. If the tunnel has just restarted, wait briefly and retry. Desktop profiles use a stable server identity across address changes. Older builds with an embedded address need this one-time upgrade.

The publishing PC runs `docker compose --profile discovery up -d --build --wait` with the [private host setup](backend/discovery/README.md). Automatic updates require the host's GitHub token, signing volume and a running Docker engine. Local development and browser clients do not need a token. Web players open the latest HTTPS link. For local desktop development, run `"Play LeGenZ.cmd" --local` on Windows or pass `-- --local` to Godot.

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
- If 8080 is busy, copy `.env.example` to `.env` and change `GAME_PORT`. Open that port in the local browser. `docker compose port caddy 8080` shows the current local endpoint. Remote players use the public link.
- Keep the desktop player's `user://player.cfg` private. If a browser cannot run the game, use a desktop export or open the project in Godot. On a brief disconnect, reconnect with the same profile within 90 seconds. Restarting the server ends active rooms.
