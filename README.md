# LeGenZ

LeGenZ is a team quiz game in early development. The first playable prototype is **World Explorer**, a solo Scholar duel against a bot on the middle bridge.

![Sky League quiz with the player on the left and the bot on the right](docs/sky-league.png)

## Play

**Windows x64** — [Download the project ZIP](https://github.com/kimo18/LeGenZ/archive/refs/heads/main.zip), extract it, then double-click **Play LeGenZ.cmd**. If the launcher cannot find Godot locally or on your PATH, press **Y** to download the official portable Godot 4.8 editor (70 MB). The launcher checks the archive's SHA-512 hash before extracting it into `.tools` inside the project.

**Manual setup on Windows, macOS or Linux** — Open [Godot 4.8 Standard](https://godotengine.org/download/), import [game/project.godot](game/project.godot), then press **F5**. No game server or account is needed.

1. Press **Start duel** or hit **Enter**.
2. Identify three flags. For each one, click or press **1–4** to select, then press **Enter** or click **Lock answer** within eight seconds. A timeout counts as a miss.
3. Check the duel score below each mascot and tower health above it. A win takes 300 HP off the other tower. A draw leaves both untouched. Each tower starts at 3,000 HP.
4. Choose **Next duel** to keep playing with the same towers. After a tower falls, **New match** restores both. Closing the game resets progress.

## Scope

The practice bot has a two-in-three chance per flag. Each lock reveals both choices immediately. The deck has 12 flags. The prototype ends at the tower, before the Core. The full team clock, online play, rewards and character abilities are deferred.

For the first playtest, see if both of you can tell whose tower took the hit and why. Then try a private two-player duel with a shared deadline and server-checked answers. Add another role once that feels fair.

## Development

The Godot client uses GDScript. The offline rules and flag data live in [round.gd](game/round.gd), separate from the controls and drawing in [duel.gd](game/duel.gd). Keep answer keys and authoritative scoring on the server when adding online play.

With Godot on your PATH, run the rule checks from the repository root.

```sh
godot --headless --path game --import
godot --headless --path game --script res://tests.gd
godot --headless --path game --script res://input_test.gd
```

## Working together

Clone the project once on each computer.

```sh
git clone https://github.com/kimo18/LeGenZ.git
cd LeGenZ
```

Start each change from the latest `main`. For example, to add more flags, run

```sh
git switch main
git pull --ff-only
git switch -c more-flags
```

Before committing, run `git status` and check that only the files you meant to change are staged. Push your branch with `git push -u origin HEAD` and open a pull request describing how your teammate can test the change.

Coordinate before editing the same scene or binary asset. Git may be unable to combine both versions automatically.
