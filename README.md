# Deathrow Demake

[![Build status](https://img.shields.io/github/actions/workflow/status/d-jeffery/DeathrowDemake/build.yml?branch=main&label=build)](https://github.com/d-jeffery/DeathrowDemake/actions/workflows/build.yml?query=branch%3Amain)
[![Test coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fdaniel-jeffery.me%2FDeathrowDemake%2Fcoverage.json)](https://github.com/d-jeffery/DeathrowDemake/actions/workflows/build.yml?query=branch%3Amain)

A retro, top-down 2D take on [Deathrow](https://en.wikipedia.org/wiki/Deathrow_(video_game)), the 2002 Xbox game about a violent, futuristic disc sport. Written in Go with [Ebitengine](https://ebitengine.org).

**[Play it in your browser](https://daniel-jeffery.me/DeathrowDemake/)** with a keyboard or gamepad, or **[play or download it on itch.io](https://slothlikeman.itch.io/deathrow)**. The first link always has the latest changes; itch.io has the numbered releases.

To play on Windows without a browser, download the game from itch.io or get `deathrow.exe` from the [latest release](https://github.com/d-jeffery/DeathrowDemake/releases/latest).

![A Deathrow shot explodes on a player in front of the hoop](docs/screenshot.png)

The game is playable but unfinished: players are still plain circles, and there is no sound yet. See the [changelog](CHANGELOG.md) for what's in so far.

## How to play

You lead the red team of four and attack the hoop on the right. You control the player with the yellow ring; the computer plays everyone else. When a teammate gets the disc, you take over that player.

Score the most goals in four one-minute rounds, or knock out the whole opposing team.

### Controls

Move with WASD, the arrow keys, the left stick or the D-pad. The other buttons depend on whether you have the disc:

| Keyboard | Xbox gamepad | With the disc | Without the disc |
|---|---|---|---|
| J or Z | A | Pass | Switch to the teammate nearest the disc |
| K or X | X | Hold to charge, release to shoot | Attack: punch, punch, kick |
| L or C | Y | – | Lunge |
| I or V | B | Hold to block; with a direction, roll | The same |

The game opens at the title. Choose Play or Help with up and down, and confirm with Enter, Start or the pass button. Help explains the controls and rules: turn its pages with left and right, and close it with Escape or the gamepad's Back button.

Play opens the menu, where you choose your team and then the opponent in the same way. Escape or Back returns to your team, and from there to the title. During a match, Enter, Escape, Start or Back pauses, and so does switching to another window. Enter or Start then resumes, Escape or Back opens the menu, and L, C or Y opens the help. A shot you were charging fires on resuming unless you hold shoot again.

The match also pauses if a gamepad in use disconnects. Player 2's gamepad counts as soon as they join. Player 1's gamepad counts straight away if player 2 has the keyboard. Otherwise it only counts once player 1 uses it to start or play the match. If a gamepad that someone needs is missing when a match begins, the match starts paused. In a browser, press a button on the gamepad after reconnecting so the game can see it again.

After a match, Enter or Start begins a rematch, and Escape or Back opens the menu.

### Two players

Two people can play against each other on one computer, one with the keyboard and one with a gamepad, or with a gamepad each. In the menu, press L, C or Y on the second device to join as player 2, and press it again to leave. If you each have the other's gamepad, for example after both reconnected, pause and press J or A to swap them.

Player 1 leads the red team and has a yellow ring. Player 2 leads the blue team, which attacks the hoop on the left, and has a violet ring. The computer plays everyone else.

### Tips

- **Only shots score.** Passes go under the hoop. Passes find a teammate by themselves, but shots go exactly where you face.
- **Get close or charge up:** the disc slows down as it flies, and a slow shot is easy to catch. A light tap stops scoring before it gets halfway across the court.
- **Deathrow:** hold a shot for a little over a second, until the disc pulses green, then let go. The first player it hits is knocked down for almost two seconds and loses some health, teammates included, and strong teams hit harder. The disc drops close by, so be quick to pick it up. You slow down while charging, most of all after the first half second, and opponents come for you near the end. A computer teammate nearby tries to knock over whoever is closest to you, but finding some space first helps. Hold it too long and you hurt and stun yourself.
- **Getting the disc:** a kick or a lunge knocks it loose; punches don't.
- **Lunge at anyone:** it knocks down the first opponent it reaches, with or without the disc, for longer if your team is strong. It does no damage, and a miss leaves you open for a moment.
- **Guard the hoop yourself:** while you stay close to it, your goalkeeper leaves it to you and joins the play.
- **Block or roll:** hold block while standing still to stop punches and lunges from the front. A blocked punch leaves the attacker open for a moment, but a kick still gets through. Add a direction to roll instead: nothing hits you during the roll, not even a Deathrow, but you need a moment to get up. Both cancel a shot you were charging.
- **Win by knockout:** kicks do by far the most damage, so finish the combo. Expect the others to hit back.
- **Look after your health.** Only a little comes back between rounds, and a player who runs out is gone for the rest of the match. You can hurt your own teammates too, though punches and kicks do them much less harm.

## Run it yourself

To run the game from source, you need [Go](https://go.dev/dl/) 1.27.5 or later; the Windows download above doesn't need it. The game is developed and tested on Windows; other systems may need Ebitengine's [extra packages](https://ebitengine.org/en/documents/install.html).

```sh
git clone https://github.com/d-jeffery/DeathrowDemake.git
cd DeathrowDemake
go run .
```

To skip the title and menu, choose the teams with `-home` (yours) and `-away`:

```sh
go run . -home marines -away blackdragons
```

| Team | Option | Speed | Strength | Defence | Teamwork |
|---|---|---|---|---|---|
| Sea Cats (default home) | `seacats` | 9 | 3 | 5 | 7 |
| Marines | `marines` | 6 | 6 | 8 | 8 |
| Demons | `demons` | 5 | 9 | 8 | 4 |
| Black Dragons (default away) | `blackdragons` | 8 | 5 | 6 | 5 |

Defence and teamwork only affect computer-controlled players.

## Development

| Folder | Contents |
|---|---|
| `internal/sim` | The rules, without any graphics |
| `internal/ai` | The computer-controlled players |
| `internal/game` | Input, camera and drawing |
| `web` | The page that runs the browser version |

```sh
go test ./...
go vet ./...
gofmt -l .
```

Changes go through pull requests, which are checked for formatting, test coverage and known vulnerabilities. Merging to `main` updates the browser version. [CLAUDE.md](CLAUDE.md) covers the design, the rules in detail, the web build and how the game is balanced.

## Licence

The code is available under the [MIT licence](LICENSE). This is an unofficial fan project, not connected to the makers of the original game.
