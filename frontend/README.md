# LeGenZ download site

React renders the landing page, role selector and desktop download chooser. The frontend container serves the production bundle. The separate ngrok agent publishes only the website. Existing players keep their original signed game discovery flow.

## Host

Run from the repository root. Start the normal game host first. After upgrading an existing host, run `docker compose up -d --no-deps caddy` between games to enable its private release listener. Set WEBSITE_PORT in .env to override port 3000.

On Windows run **Configure ngrok.cmd** with your [ngrok authtoken](https://dashboard.ngrok.com/get-started/your-authtoken). It writes the ignored .env.ngrok file. Then run **Start Website.cmd**. The window prints the current public URL. **Stop Website.cmd** stops only these two containers.

On Linux or macOS use an ngrok v3 configuration file named .env.ngrok in the project root, with agent.authtoken set and agent.web_addr set to 0.0.0.0:4040 for private URL lookup. The dashboard port is never published. Do not commit the configuration.

```sh
# Local site, no ngrok account needed
docker compose --profile website up -d --build --wait frontend
# Publish the site
docker compose --profile website up -d ngrok
docker compose --profile website exec -T frontend wget -qO- http://ngrok:4040/api/tunnels
# Take only the website offline
docker compose --profile website stop ngrok frontend
```

Stopping the frontend alone leaves the game up. The download endpoint needs the backend Caddy service. The website proxies only the three archive paths on its private port 8090. Archives contain the Godot application, its required game data and notices. For a new host, export the desktop clients using [the project instructions](../TESTING.md) and package them under Game/builds as LeGenZ-Windows.zip, LeGenZ-macOS.zip and LeGenZ-Linux.tar.gz. Preserve Linux executable permissions. The files are intentionally excluded from Git. Replace them in place to update downloads without rebuilding React.

## Checks

Run with the local site and game host up. The test opens Chromium at five screen sizes and downloads the Windows build locally.

```sh
docker build -t legenz-web-qa frontend/tests
docker run --rm --network legenz_website legenz-web-qa node check.cjs
```

The website uses the existing Hall illustration, role atlas and DejaVu fonts. The three victory illustrations use CSS sprite positions from the approved concept art. The text, navigation, buttons and sections are native HTML.
