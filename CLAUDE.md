# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

A retro demake of the 2002 Xbox game [Deathrow](https://en.wikipedia.org/wiki/Deathrow_(video_game)), a futuristic full-contact disc sport, as a simplified top-down 2D game in Go with [Ebitengine](https://ebitengine.org) v2.

**Status:** two teams of four on a scrolling court, with disc pickup, passing, charged shots, goals, steals, punches, kicks, blocks, rolls, health and AI for every player no human controls. One person can play against the computer, or two against each other. A match is four timed rounds, or ends early when a whole team is knocked out. The game opens at a title, which leads to a help screen and to the menu, for choosing both teams and for a second person to join. There is no throwing, substitution, art or audio yet.

**Controls:** move with WASD, arrows, left stick or D-pad. The other buttons depend on possession. Enter, Escape, Start or Back pauses a match, as does losing window focus or disconnecting a gamepad in use. The pause screen also reports a gamepad lost while already paused. A match starts paused if someone's gamepad is missing (`buttons.missingPad`). Enter or Start resumes the match, Escape or Back opens the menu, and the lunge button opens the help. If two people play on a gamepad each, the pass button swaps the gamepads there. After a match, Enter or Start begins a rematch and Escape or Back opens the menu. At the title and in the menu, Enter, Start or the pass button confirms; Escape or Back goes back, and closes the help. In the menu, the lunge button on a second device joins as player 2, or leaves again.

| Button | With the disc | Without it |
|---|---|---|
| J, Z or bottom face button | Pass | Switch to the teammate nearest the disc |
| K, X or left face button | Hold to charge, release to shoot | Attack: punch, punch, kick |
| L, C or top face button | Nothing | Lunge |
| I, V or right face button | Hold to block; with a direction, roll | The same |

## Commands

```sh
go run .                                              # run the game
go run . -home marines -away blackdragons             # choose teams and skip the title and menu (keys: see sim.Teams)
go build -o deathrow.exe .                            # build
go test ./...                                         # all tests
go test ./internal/sim -run TestPlayerMovement -v     # one test
go test ./internal/sim -run 'TestPlayerMovement/left_wall' -v  # one subtest
go vet ./...                                          # lint
gofmt -l .                                            # list unformatted files
go test -coverpkg=./... -coverprofile=cover.out ./...  # coverage; then: go tool cover -html=cover.out
bash .github/coverage.sh                              # after that: check the coverage minimum
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...  # known vulnerabilities
```

To build the web version in Git Bash, then serve `web/` with any local web server:

```sh
GOOS=js GOARCH=wasm go build -o web/deathrow.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/
```

On Windows, Ebitengine builds without cgo. `go test -race` does need cgo and a C compiler.

## Seeing the game run

The `go-ebiten-mcp` server (`.mcp.json`) starts the game, takes screenshots, sends input and reads game state. Use it to check visual and input changes.

- It is only in builds with `-tags mcp` (`run_mcp.go`), so releases and the web version don't carry it. CI doesn't build that tag: run `go vet -tags mcp .` after changing `main.go` or either `run*.go`.
- On Windows, `game_stop` leaves the game running, and the next `game_start` then reuses that old build. After `game_stop`, run this in PowerShell: `Stop-Process -Id (Get-NetTCPConnection -LocalPort 8384 -State Listen).OwningProcess`
- It uses a patched copy in `third_party/go-ebiten-mcp`, tied to Ebitengine v2.10.7. Read `third_party/README.md` before upgrading Ebitengine. If input stops working, check `injection` in `game_input_state`.

## Contributing

Never commit directly to `main`. When the user asks for a commit:

1. Branch from an up-to-date `main`. Put one commit in each pull request.
2. Review the whole diff as a senior engineer would review a colleague's work, and fix what you find before opening the pull request:
   - Is it correct, including edge cases, failures and the rules in this file?
   - Is it the simplest design that works, in the right package, and easy to change later?
   - Would the tests fail if the behaviour broke? Are names, comments and docs accurate?
   - Is anything insecure, slow, unrelated or missing?

   Say plainly what is wrong and why it matters, including doubts about the approach itself. Don't invent findings or list matters of taste. In the pull request, separate what was fixed from what was knowingly left, with the reason.

   Then run `gofmt -l .`, `go vet ./...` and `go test ./...`.
3. If players would notice the change, add it to `CHANGELOG.md` under "Unreleased", in the same commit and in words a player understands. Leave out refactoring, tests, workflows and docs. Update `README.md` too if its controls, tips, teams or commands no longer match.
4. Push the branch and open a pull request with `gh`. Describe the change, what the review found and the test results.
5. Wait for the checks, then ask the user for approval. Merge only once they have approved that pull request, and never while a check is failing. Approval of a plan or of an earlier pull request doesn't count.
6. Merge with `gh pr merge --rebase --delete-branch`, then update the local `main`.

When you find a bug, have an idea or see a good place to improve quality, ask the user whether to add it as a GitHub issue. Check the existing issues first, ask about several at once at a natural pause, and only raise what the code or a test actually shows. Never create an issue without the user's yes. Give each one the headings Description, Goal, Implementation and Context, and label it `bug`, `enhancement` or `documentation`. A bug in the change being worked on is fixed there instead.

`.github/workflows/build.yml` tests and builds the Windows and web versions for every pull request. It also fails a pull request for unformatted files, less than 95% test coverage of `sim` and `ai` together, or a known vulnerability in code the game uses. `game` has no minimum, because drawing and input need a window. The README's coverage shield shows the overall figure, which the build publishes as `coverage.json` next to the web version. A vulnerability can be published at any time, so that check can fail on an unrelated change: update the dependency, or the Go version in `go.mod`, in a pull request of its own first. A push to `main` also publishes the web version to GitHub Pages, and a `v*` tag creates a public release with the exe and uploads both versions to itch.io. Before tagging, move the "Unreleased" entries in `CHANGELOG.md` under a heading with the version and date, in a pull request of its own.

The itch.io upload needs two GitHub settings: the variable `ITCH_GAME` (`user/game`, from the page's address) and the secret `BUTLER_API_KEY`. Without the variable it is skipped. itch.io shows the web version in a frame, so `web/index.html` focuses the canvas itself; Ebitengine doesn't do that in a frame. To update butler, change its version and checksum in the workflow together.

## Architecture

- `internal/sim` holds all match state and rules. It must not import Ebitengine, so rules can be tested without a window.
- `internal/ai` plays every player without a human. It reads a `sim.Match` and returns `sim.Input` values, so whole matches run headless. It depends only on `sim`.
- `internal/game` is the Ebitengine front end: it reads input, steps the sim and draws. It depends on `sim` and `ai`, never the reverse.

Rules that span packages:

- **Fixed tick.** Each `Game.Update` calls `Match.Step` once, at `sim.TicksPerSecond` (60). Express durations in ticks, never wall-clock time.
- **Input is data.** `Match.Step` takes one `sim.Input` per player, by index. Keyboard, gamepad and AI all produce that same type; this is what lets local players take over AI-controlled team members. Online play is not planned. In `internal/game/input.go`, only `readDevices` asks Ebitengine what is pressed; `keyboardReading` and `gamepadReading` decide what it means, so tests cover them. `input_test.go` lists every control as the README does: update both when one changes.
- **Court versus screen coordinates.** The sim only knows court coordinates. Only `camera` converts them to screen pixels, rounding to whole pixels.
- **Who controls whom is a front-end matter.** The sim has no notion of a human player. `controls` in `internal/game/control.go` asks the AI for everyone's input, then replaces that of each `person`'s player. Each team has at most one person: person `k` plays for team `k`. They take over any teammate who gains the disc, so AI players on a human's team never pass or shoot.
- **One device per person.** `assign` gives the second person their device, and the first person the keyboard and the first other gamepad, so one person can use either. Gamepad numbers can change on reconnecting; `replaceLost` handles that. It can't tell who is who after both people's gamepads disconnect, so they can swap them on the pause screen (`Game.canSwap`).
- **One screen at a time.** Exactly one of `Game.title`, `Game.menu` and `Game.match` is set. `Game.help` lies on top of the title or a paused match, so check it first; the pause goes on behind it. While `Game.paused` is set the match isn't stepped, so anything that advances per tick belongs in `Game.step`. `Game.update` takes the pressed `buttons` as data, so tests can go through menus and matches without a window. Input rules go in files such as `menu.go` and drawing in `menu_draw.go`.
- **`Input.Pass`, `Input.Lunge` and `Input.Attack` are one-tick presses, `Input.Shoot` and `Input.Block` are held.** Releasing `Shoot` fires. A held `Pass` would pass again as soon as control moved to the receiver. A held `Block` would make them roll, so `person.take` ignores it until it is let go; always change `person.player` through `take`.
- **Button names come from the buttons.** `passButton` and the others in `control.go` hold both what is read and what it is called. Text that names an action button takes the name from there. Enter, Escape, Start and Back are plain text.
- **AI randomness comes only from `Brain`'s seed,** so the same seed replays the same match.

- **Player order must not matter.** `Match.Step` moves players in index order, then resolves strikes and lunges once everyone has moved. Resolving contact inside the movement loop once let identical teams split 73 to 23, because team 0 always struck before its target had stepped away. When adding a contact rule, put it after the loop and extend `TestOrderOfPlayersDoesNotMatter`. Equally fast teams tie for the disc at the start of every round, so `tieWinner` alternates; the lower index used to win them all. Going first costs Demons health, probably because the carrier is attacked at once: with the home team always first in round 1, the away team won 45% of 16,000 Demons mirror matches and the home team 42%. The front end therefore sets `Match.First` from the seed, like a coin toss. Do the same when simulating matches.

## Teams and AI balance

- `sim.Teams` holds the teams. `Speed` and `Strength` (lunge stun, damage by hits and Deathrows, eagerness to fight) act in the sim and affect the human too, apart from the eagerness; `Defence` (reaction time, marking, lunging) and `Teamwork` (getting open, passing) only guide the AI.
- What the attributes do to balance, measured one at a time:
  - Defence works mainly through how often AI players rethink (`md.wait`). It was 26 ticks minus twice the Defence, so Marines and Demons rethought every 10 ticks and Sea Cats every 16. Marines then won 56% against other AI teams, and the casual bot 15% as Sea Cats against Demons. With no difference at all, Marines fell to 36%. Marking and lunging matter much less.
  - A lower Defence for Demons helps people, but their AI team falls to 18% with 6 instead of 8. Teamwork helps them against AI teams and hardly touches people.
  - Strength makes Demons hard for new players mainly through eagerness to fight, so `temper` caps that at `maxTemper`. A shorter lunge stun, slower loose discs or a lower `damageScale` didn't help. Changing the eagerness of all teams instead made fighting too strong: `Fighter with Deathrows` won 71% as Sea Cats instead of 64%.
  - The team that people choose also gets worse when its AI players do. Slower rethinking cost the casual bot 8 points as Marines, until they got Defence 9.
- The goalkeeper is the last player in the formation who is still in, isn't controlled by a human and doesn't have the disc (`isKeeper`), so someone always covers when a human takes over the goalkeeper. Someone also covers while the goalkeeper is down (`coverStun`), if another AI player is left to go for the disc. A team's only player left stays outfield. While a human is within `reliefRange` of their hoop, they are the goalkeeper and the AI one plays outfield.
- Two defenders at a hoop stop nearly every shot. A person could win about three quarters of their matches by waiting in front of their goalkeeper, until two changes: `reliefRange`, and attackers without the disc who lunge at the front defender (`roleClear`, `crowding`). `waitBot` checks it: it then won 53% as Sea Cats and 48% as Marines, against 46% and 57% for the same bot playing normally. Since throws slow down, it wins 27% and 29%, against 37% and 48%. Better shooting spots or more Deathrows for the carrier didn't help. Teammates also make room for a person who carries the disc, which raised `rollBot` from 43% to 57% as Marines.
- A larger `reliefRange` also stops people waiting further out (at 110 units they still win 60 to 70%), but it leaves the goal empty too often: with 130, the casual bot loses 52% as Sea Cats instead of 47%.
- AI constants at the top of `internal/ai/ai.go` were tuned by playing many AI-only matches. After changing them, a team, or a sim speed, check the results with `go test ./internal/ai -run TestMatches -v`, which logs wins, goals and knockouts per pairing. The test fails only on stalls or hopeless mismatches. The current values give about 4 goals a match between AI teams and usually no more than one knockout. It uses few matches, so its win counts are noisy; play hundreds before judging balance.
- The bots in `internal/game/bots_test.go` stand in for people, each with one simple plan (`allBots`). AI-only matches don't show whether a person could win with one trick, so `TestNoPlanWinsAlone` limits how often some of those plans win, and `TestCasualPlayer` checks that someone new to the game isn't hopeless. Both use few matches.
- To judge a balance change, use the `playtest` skill in `.claude/skills/playtest`, which also has files for trying out values. Run the full playtest before and after the change, then compare with `git diff`: `PLAYTEST_MATCHES=300 go test ./internal/game -run 'TestPlaytest$' -count=1 -v`. It takes about a minute on 24 threads and rewrites `docs/playtest-results.md`; commit the new results with the change. With 300 matches a result can be off by about 6 percentage points. The same code always gives the same results. `docs/playtest.md` is the 0.1.0 baseline and explains the numbers.
- Goalkeepers shuffle slowly near their goal on purpose, or almost nothing scores. They run only when covering from further away, or to stay between the hoop and an opposing carrier close to it, whom they also tackle (`roleGuard`). Going for the carrier instead let anyone run past them and tap the disc in. Standing nearer the hoop than `keeperDepth` leaves its sides open to aimed shots.

## Presentation

- 16-bit (SNES/Genesis) look at a 320x240 internal resolution. `Game.DrawFinalScreen` enlarges it by whole multiples with nearest-neighbour filtering and letterboxes the rest. Only a window smaller than that, which a browser allows, gets a smaller, smoothed picture. Draw without anti-aliasing.
- The court is horizontal, with hoops at the left and right, and is larger than the screen. The camera eases toward the disc, so the controlled player can be off-screen; their marker is then pinned to the screen edge.

## Rendering and audio performance

From Ebitengine's [performance tips](https://ebitengine.org/en/documents/performancetips.html). To see the actual draw commands per frame:

```sh
go run -tags=ebitenginedebug .
```

The baseline is 4 `draw-triangles` lines per frame: background, all court content, window clear, final upscale. Adding sprites should not add a line per sprite.

- **Keep draws batchable.** Consecutive draws merge only if they share the destination, blend mode and filter (and address mode, for `DrawTriangles`). Do not alternate these between sprites.
- **Do not use offscreen images as sprite sources without need.** They usually fall outside the shared texture atlas, which splits batches.
- **Treat images as read-only once drawn from.** Do not draw into an image already used as a source, do not draw two images into each other, and never use the screen as a source.
- **No per-frame `Image.At` or `Image.WritePixels`** (the tips page uses the old name, `ReplacePixels`). Keep collision and other game data in `sim`, not in image pixels.
- **Audio:** create a new player per short sound effect with `NewPlayerFromBytes`; reuse one player for music and `Rewind` it.

The page's discrete-GPU tip is deliberately not applied: it requires cgo, and this game's rendering load is tiny.

## Disc rules

Our own interpretation where the source is silent. Tuning constants are at the top of `internal/sim/disc.go`.

- Only a disc in state `DiscShot` can score, and only by crossing the hoop's opening toward the end wall. Passes and loose discs go under the raised hoop. A goal is worth 1 point to the team attacking that hoop, whoever shot.
- Passes are aimed automatically at the teammate nearest the facing direction. Shots go exactly along it.
- Anyone who isn't stunned or recovering catches a disc they touch, except a Deathrow shot. That ends at the first player it touches (`impact`), teammates included: they lose health and are knocked down, and the disc bounces off them as a loose disc. So a Deathrow only scores if nobody able to act is in the way; stunned players are passed over.
- Everything thrown slows down (`Disc.Advance`). A pass or shot loses a share of its speed per tick (`flightDrag`), which is a fixed amount per unit flown, so `ShotReach` can tell the speed at any distance. Below `flightEnds` it becomes a loose disc, which can't score or hurt. A tapped shot gets about 300 units far, a pass 400, and a full shot crosses the court.
- Throws start faster than they did without friction. With the old speeds, passes and shots were intercepted more often: goals between AI teams fell from 3.5 to 3.3 a match, and the casual bot won 43% as Sea Cats instead of 28%. With the new ones both stayed about the same. The `Careful shooter` bot still lost about 10 points, because long shots are easier to catch.
- `impactKeep` decides how strong Deathrows are, more than damage or stun: the less the disc bounces, the nearer it stays to a goalkeeper who is down, for an easy second shot. In short runs, lowering it from 0.5 to 0.25 raised the bot that only shoots Deathrows from 54% to 68% as Marines, and 0.1 to 88%. Two things in the AI make up for that: a teammate covers for a goalkeeper who is down (`coverStun`), and defenders lunge much more often at a carrier whose Deathrow is nearly charged (`nearlyCharged`, `lateEagerness`), even within reach of a punch. Punching them more often instead doesn't stop the charge, and at 20 times as often it cut the bot that only shoots Deathrows to 12% wins. `lateEagerness` moves both Deathrow bots: lower helps the one that also fights most. `deathrowStun` was 180 ticks until teammates began to protect the carrier (`threat`). With both, the bot that also fights won 48 of 60 matches in `TestNoPlanWinsAlone`, and Marines beat Demons by 83 goals to 23.
- With all of these, the bots that shoot only Deathrows won 33% and, when they also fight, 47% as Sea Cats, and 50% and 63% as Marines. Since the stronger punches and kicks (see Combat rules) it was 24% and 61%, and 38% and 66%. `docs/playtest-results.md` has the current figures.
- Carriers move at half speed while charging, and at about a third from `lateCharge` on (`chargingScale`). A fifth, as it used to be, gave no better balance. Slowing the whole charge that much ruins ordinary aimed shots.
- Don't let carriers charge at full speed. They then take a charged Deathrow right up to the hoop, and with teammates protecting them the bot that only shoots Deathrows won 82% as Sea Cats and 95% as Marines. A longer `FullCharge` made that worse, not better (91% and 99% with 90 ticks), as they get even closer. Win rates only came back with Deathrows that hurt no more than a punch.
- Ordinary shots are as fast as they get from `hardCharge` on, so `FullCharge` can change without weakening them. In short runs without `threat`, 75 ticks instead of 60 cost the bot that also fights about 10 points.
- Without help, a carrier hardly ever finishes a Deathrow under pressure: the Deathrow bots finished 22 to 25% of the charges they began with an opponent within 60 units. So the nearest AI teammate goes for the opponent closest to the carrier (`threat`). It starts at `protectFrom` ticks, because protecting short charges too helped the AI teams' ordinary shots most: they scored 4.2 goals a match instead of 3.6, and the casual bot won 7 points less.
- `deathrowDamage` scales with the thrower's Strength, and small changes matter a lot, because every knockout makes the next goal easier. Before teammates protected the carrier, the bot that fights and shoots Deathrows won 61% as Marines with 9, 68% with 10 and 78% with 12 in shorter runs. With their protection and the current charge, it won 73% as either team with 9, and 62 to 63% with 7. A higher `lateEagerness` can hold back 12 as well, but then shooting Deathrows at Demons is hopeless (2% wins). Damage hardly affects matches between AI teams.
- Overcharging costs a fixed `overchargeDamage`. No bot or AI player ever overcharges, so the playtest can't judge that value.
- `Match.Explosions` counts Deathrows that hit someone or are overcharged, and the front end starts its explosion when the count changes. The explosion is only visual.
- The harder an ordinary shot, the closer a player must be to catch it (`ShotReach`).
- After a goal the hoop ejects the disc toward the centre spot. Nobody can touch it for the first second (`Disc.Eject`); with less, the scoring team could shoot again at once.
- Contacts are resolved in order along the disc's path within a tick, so a player in front of the hoop blocks the goal.

## Lunge rules

A lunge is a short dash that can't be steered. It knocks down the first opponent it reaches, for longer the stronger the lunging team, and a carrier also loses the disc. Missing leaves the lunger unable to act for half a second. The tackler can't pick the disc up at once, and every victim must stay stunned longer than that delay (`recatchDelay`).

- If a lunge reaches the carrier and someone else in the same tick, it takes the carrier (`lungeTarget`).
- `Match.lunge` picks every victim before anyone falls, so two players who lunge at each other both go down.
- Lunges miss whoever was tackled until shortly after they get up (`Player.tackled`), unless they have the disc again. Otherwise a tackled carrier could be tackled again at once, and anyone else held down for ever. Punches and kicks miss them too, but not a tackled carrier, who can be hit while down.
- AI players aim their lunges at the carrier, at a defender who crowds the hoop their team attacks, or at whoever threatens a teammate who is charging, and can knock down others in the way. They don't dodge lunges when they don't have the disc.
- Lunging at everyone isn't a winning trick: `Fighter who lunges` does about as well as `Fighter`.

## Match clock

`internal/sim/clock.go` runs four 60-second rounds with a 3-second break before each one, shown as a 3-2-1 countdown. The round length is our own choice; AI balance was measured on four minutes of play, so check it again after changing the length.

- Play stops the moment the clock reaches zero. A goal on the last tick counts; a shot still in the air doesn't.
- Each round starts from the formation with the disc in the centre (`lineUp`). Score, health and knockouts carry over, and everyone still in gets `roundHeal` back. `lineUp` rebuilds each `Player`, so list any new field there if it must survive a round.
- A new match starts in that break too, so a test that steps one must clear `Match.Break` first.
- `Match.Over` says whether the match has ended. Don't use `Winner` for that: it is also `NoTeam` after a draw.

## Combat rules

Tuning is in `internal/sim/combat.go`, with damage, reach and timing per move in `moves`.

- Punches and kicks hit the nearest player in front of the attacker, teammates included. Being hit stuns and interrupts. Only kicks, knockouts and lunges make a carrier drop the disc, which ends their charge. A punched carrier keeps both; the charge pauses during the stun, and letting go of shoot meanwhile fires afterwards. Lunges do no damage, and health recovers only between rounds.
- Deathrows don't count in `Hits`, so AI players don't hit back at the thrower: they are down for longer than their anger lasts.
- `checkKnockouts` runs after all contact in a tick, because both teams can lose their last player at once. Then the score decides, not the order of players.
- Players can't overlap: `separate` pushes them apart at the end of each tick.
- A punch's stun is short enough that a victim who runs at once escapes the next punch. Lengthening it lets one attacker hold anybody until they are knocked out.
- `roundHeal` is low on purpose. In 16,800 simulated matches per value, 25 cut knockouts between AI teams from 0.9 to 0.04 a match, while 10 leaves 0.3. It also makes Demons easier for human-like bots (22% wins instead of 6%), but shooting only Deathrows stronger (70% instead of 53%). These figures are from before punches and kicks did more damage.
- Knockouts are meant to be a second way to win: 11% of the `Fighter` bot's matches end by one, and 30% of `Fighter with Deathrows`. It was 19% and 38% before Deathrows and the teams were rebalanced. Computer teams knock out about one player a match but hardly ever a whole team. More damage or more punching of carriers changes that (up to 7% of their matches), but then the casual bot hardly wins against Demons.
- People who don't fight pay for higher damage first, because they are punched while carrying the disc and their teammates hit each other. So teammates take only `friendlyHit` of the damage, and the AI punches carriers half as often as it used to. AI carriers who have been hit decide quickly (`hurriedDelay`), or each punch would restart their thinking and they would never pass.
- Damage is rounded to whole points, so small changes to `damageScale` can do nothing or a lot. At 0.05 per point of strength, Demons punch for 4 instead of 3, and `Fighter` wins 14% against them as Sea Cats instead of about 50%. The lower scale and the higher damage made the Demons' AI team weaker, so they got a point of Teamwork, and later four more.
- After a kick the victim can't be hit until shortly after the stun, or combos would chain without escape.
- A knocked-out player stays in `Match.Players` with `Out` set, so indices never change. Code that loops over players must skip them; `CanAct` already does.
- AI fights through `Brain.grudges`. A player who is hit backs off or hits back, depending on their health and team strength, even if they are the goalkeeper or going for the disc, but only while the attacker is close. Marking players also sometimes pick fights. Hitting back more often (`fleeChance`, `hitBackChance`) is what keeps fighting from being the best plan.

## Block and roll rules

One held button, `Input.Block`. `Match.Step` blocks if `Move` is zero and otherwise starts a roll, once per press (`Player.rolled`).

- A block covers only the front. Since a direction means roll, a blocker can't turn, so a new block turns to the nearest opponent (`faceNearest`). Without that, blocking cost health: attackers mostly come from the side or behind.
- A blocked punch leaves the attacker unable to act for `blockedRecovery`, but their combo goes on, and its kick breaks the block. The AI must keep that combo going against a carrier who blocks (`breakChance`), or a leading team could hold the disc for ever; `TestBlockDoesNotLast` checks it.
- A block stops a lunge but not a Deathrow. Nothing hits a rolling player, who can't catch the disc either and still bumps into others.
- Rolling again and again must not cover more ground than running, or everyone would roll everywhere.
- Both cancel a charge. Otherwise a carrier could charge a Deathrow in safety.
- AI players defend rarely (`protectChance`). With 0.01, knockouts between AI teams all but vanished and goals fell from 3.8 to 3.0 a match. AI carriers ignore punches, which don't cost them the disc, and goalkeepers never dodge a shot.
- The bots that use the button don't win more: `Defender` takes about 30% less damage than `Casual` but scores a little less.

## Source game

Rules to adapt, from the Wikipedia article. Only the disc, lunge, clock and combat rules above are implemented:

- Two teams of four play four rounds. Play continues without a pause after a goal. Most points wins, or knock out the entire opposing team.
- Substitutions happen only between rounds.
- Players punch, kick, throw, stomp and block. A player at zero health is out. Friendly fire is possible.
- Controls depend on possession: on offence, block and punch become pass and shoot.
- Holding shoot charges the disc. A fully charged "Deathrow" shot incapacitates any player it hits; overcharging stuns the carrier.

The article gives no points per goal, round length or health values, so those are our own tuning choices.
