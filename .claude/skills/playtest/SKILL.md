---
name: playtest
description: Playtest Deathrow Demake and judge its balance with simulated matches. Use when asked to playtest the game, to tune or rebalance a rule, speed, damage value, team or AI constant, or to update docs/playtest-results.md.
---

# Playtest

Bots stand in for people and play thousands of matches without a window. They show whether a change is fair, not whether it is fun, so say in the report that nobody has played it by hand.

Read `docs/playtest.md` for what the bots do. Read the notes in `CLAUDE.md` on the rules involved: many record values that were tried before and why they failed.

## Which kind

- **"Playtest the game" or "update the results":** run the full playtest, compare it with the committed results and report. Change nothing else.
- **"Change X and playtest it":** agree on targets, tune in a copy, apply the result, then run the full playtest.
- **"Look for bugs too":** also play the running game, as under "On screen".

## Full playtest

```sh
PLAYTEST_MATCHES=300 go test ./internal/game -run 'TestPlaytest$' -count=1
git diff docs/playtest-results.md
```

It takes one to two minutes, so run it in the background. It rewrites `docs/playtest-results.md`. The same code always gives the same results, so any difference comes from the code. Don't change the code until it has finished.

A single pairing can be off by about 6 percentage points, and a bot's "All" column by about 3. Don't call a smaller difference an effect.

## Tuning

1. **Set targets first,** in numbers, with the current value beside each. If how far to go is a matter of taste, ask the user. Unless they say otherwise:
   - No bot with one simple plan wins more than about 60%.
   - `Casual` stays within about 6 points of its current result, on both teams.
   - Computer teams score about 3.2 goals a match or more, and none of them falls clearly behind the others.
   - Demons don't get clearly harder for people. They are the toughest opponent already.
2. **Make a copy** in the scratchpad, never in the project:

   ```sh
   cp -r go.mod go.sum internal third_party "$COPY/"
   cp .claude/skills/playtest/tune_test.go "$COPY/internal/game/"
   cp .claude/skills/playtest/env.go "$COPY/internal/sim/"
   ```

   In the copy, replace each constant to tune with `sim.Env("NAME", current)`, or `Env` inside the `sim` package. A constant used by other constants has to become a variable.
3. **Check the copy** gives the current results before changing any value.
4. **Compare values.** Build once, then run it for each set of values:

   ```sh
   go test -c -o tune.exe ./internal/game
   KICK=9 N=50 BOTS="Casual;Fighter" ./tune.exe -test.run 'TestTune$'
   ```

   `N` is the matches per pairing. Use 50 to narrow the field and 100 or more for finalists, and keep one command to about a minute. The matches already use nearly all processor threads, so don't run several at once. An empty `BOTS` plays only the computer teams, which is quick, and `BOTS=all` plays every bot.
5. **Change one thing at a time,** then combine. When a result is surprising, switch the changes off one by one, or measure where the effect comes from, instead of guessing.
6. **Run every bot before settling.** A set that looks right for three bots can ruin a fourth.
7. **Apply the values to the project,** run `go test ./...`, then the full playtest. If a balance test fails, find out why before touching its limit.

### Traps

- Damage is rounded to whole health points. With a small base value, a tiny change to a multiplier does nothing or adds a third.
- An edit to the copy that doesn't match anything fails silently. If two sets give identical results, check that the value is used.
- What helps one plan often helps another more. Always watch `Deathrows only` and `Fighter with Deathrows` together.
- The bots don't dodge, wait or learn, and no bot ever overcharges a shot.

## On screen

Check what a player would see with the `go-ebiten-mcp` tools, as described in `CLAUDE.md`. Live matches are hard to steer. For one particular moment, set up the players in a copy of the project and start that build with `EBITEN_MCP_ADDR=127.0.0.1:8384`. Stop only programs you started, by process id.

## Report

- Start with whether the targets were met, and name each one that wasn't.
- Show before and after in one short table: only the bots and teams that matter to the question.
- List every extra change that was needed, and why.
- Say what wasn't tested.

If the change goes into the project, commit the new `docs/playtest-results.md` with it and update the measurements in `CLAUDE.md`. Follow "Contributing" in `CLAUDE.md` for the pull request.
