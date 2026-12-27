# Playtest metrics

Results of 16,800 simulated matches, played on 25 December 2026 with the rules and AI of version 0.1.0. They show how balanced the game is, and give a baseline for later changes.

## Summary

- **Demons are too hard for a person.** No test bot won more than 12% of its matches against them. Between AI teams they are average.
- **The default match is one of the worst.** A casual player as Sea Cats wins 7% against Demons, but 28% against Black Dragons and 45% against other Sea Cats.
- **Shooting only Deathrows works very well** against every team except Demons: it wins 55–86% of matches.
- **AI teams are fairly even.** No pairing is more one-sided than 51% to 30%.

## Bots against the AI

Each bot stands in for a person with one simple plan. It controls one player at a time, as a person does, and sees the match about a quarter of a second late. The AI plays its teammates.

| Bot | Plan |
|---|---|
| Casual | Goes for the disc, takes quick shots from close by |
| Careful shooter | The same, but charges longer and aims beside the goalkeeper |
| Fighter | Goes for opponents instead of the disc, takes quick shots |
| Deathrows only | Goes for the disc, shoots nothing but Deathrows |
| Fighter with Deathrows | Goes for opponents, shoots nothing but Deathrows |

Five bots were added later, so they are only in [playtest-results.md](playtest-results.md):

| Bot | Plan |
|---|---|
| Runs to the hoop | Runs right up to the hoop and taps shoot |
| Rolls to the hoop | The same, but rolls whenever an opponent is near |
| Defender | Like Casual, but blocks punches, and rolls onward from attacks when it has the disc |
| Fighter who lunges | Like Fighter, but also lunges at any opponent who is near |
| Waits by the hoop | Stays between the disc and its own hoop, leaves the rest to its team, and shoots like Careful shooter |

### Playing as Sea Cats (the default team)

Matches won / lost by the bot. The rest were draws.

| Bot | vs Sea Cats | vs Marines | vs Demons | vs Black Dragons | Average goals, for–against |
|---|---|---|---|---|---|
| Casual | 45% / 34% | 20% / 64% | 7% / 82% | 28% / 50% | 1.4–2.8 |
| Careful shooter | 58% / 25% | 19% / 64% | 3% / 87% | 31% / 43% | 1.7–2.9 |
| Fighter | 48% / 31% | 36% / 50% | 12% / 78% | 54% / 30% | 2.0–3.2 |
| Deathrows only | 75% / 12% | 55% / 32% | 7% / 85% | 68% / 19% | 3.3–3.4 |
| Fighter with Deathrows | 77% / 16% | 55% / 35% | 8% / 90% | 78% / 12% | 3.5–3.9 |

### Playing as Marines

Matches won / lost by the bot. The rest were draws.

| Bot | vs Sea Cats | vs Marines | vs Demons | vs Black Dragons | Average goals, for–against |
|---|---|---|---|---|---|
| Casual | 53% / 25% | 31% / 39% | 5% / 87% | 46% / 29% | 1.4–2.5 |
| Careful shooter | 72% / 14% | 47% / 26% | 4% / 91% | 59% / 21% | 1.9–2.5 |
| Fighter | 48% / 27% | 60% / 24% | 8% / 89% | 56% / 28% | 1.9–3.3 |
| Deathrows only | 86% / 5% | 56% / 29% | 6% / 89% | 71% / 17% | 3.1–2.8 |
| Fighter with Deathrows | 79% / 11% | 65% / 24% | 2% / 96% | 71% / 18% | 3.7–4.2 |

## AI teams against each other

Each pairing played 600 matches, half with each team at home.

| Teams | First wins | Draw | Second wins | Average goals | Knockouts per match |
|---|---|---|---|---|---|
| Sea Cats – Marines | 30% | 19% | 51% | 1.7–2.3 | 0.3 |
| Sea Cats – Demons | 39% | 20% | 41% | 1.9–1.9 | 0.8 |
| Sea Cats – Black Dragons | 42% | 18% | 40% | 2.2–2.1 | 0.4 |
| Marines – Demons | 38% | 15% | 47% | 2.1–2.8 | 2.5 |
| Marines – Black Dragons | 43% | 19% | 38% | 2.2–2.0 | 0.4 |
| Demons – Black Dragons | 30% | 20% | 50% | 1.8–2.3 | 1.2 |

### Same team on both sides

| Team | Home wins | Away wins | Goals per match | Knockouts per match |
|---|---|---|---|---|
| Sea Cats | 41% | 41% | 4.3 | 0.3 |
| Marines | 38% | 42% | 4.1 | 1.1 |
| Demons | 47% | 50% | 7.5 | 4.5 |
| Black Dragons | 43% | 43% | 4.5 | 0.6 |

Together, the home team won 42% and the away team 44%, so neither side has a clear advantage. Two Demons teams play very differently from the others, with far more goals and knockouts.

## Shots and match flow

| Measure | AI teams | Casual bot | Deathrows-only bot |
|---|---|---|---|
| Ordinary shots that score | 10% | 7% | 74% |
| Deathrows that score | 23% | none taken | 9% |
| Deathrows per match | 0.9 | 0 | 21.2 |
| Goals per match, both teams | 4.2 | 4.0 | 6.3 |
| Knockouts per match, both teams | 0.9 | 1.3 | 1.7 |
| Matches ended early by a knockout win | 0.5% | 4.9% | 10.4% |

The AI column leaves out matches between two identical teams. For the bots, shots count only their own.

The Deathrows-only bot's ordinary shots are 2 a match that left before they were fully charged. Most were from right in front of the hoop, about 30 units away, which is why so many went in. In a separate test of 400 matches as Sea Cats, firing every shot just before full charge won only 31% of matches, against 51% with Deathrows, so stopping short is no trick.

## How to read these numbers

- **Accuracy:** a result from 300 matches can be off by about 6 percentage points, and one from 600 by about 4. Smaller differences may be chance.
- **Bots are not people.** They repeat one plan and never learn. Use them to compare versions, not to predict how a particular person will do.
- **Settings:** 300 matches for each pairing and home side, using AI seeds 0 to 299. Bots always play at home.
- **Repeating it:** run this command in Git Bash. It takes about a minute and writes the results for the current code to [playtest-results.md](playtest-results.md):

  ```sh
  PLAYTEST_MATCHES=300 go test ./internal/game -run 'TestPlaytest$' -count=1 -v
  ```

  Those results differ from the ones here because the rules and the AI have changed since 0.1.0. They also include the bots added later. Their last column, "Won / lost by knockout", counts matches that ended early because a whole team was knocked out. It replaces "Matches ended early by a knockout win", which didn't say who won.
