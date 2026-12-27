package game

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"deathrowdemake/internal/sim"
)

const playtestFile = "../../docs/playtest-results.md"

// playtest holds the results of all matches. Teams are indices in sim.Teams,
// home team first.
type playtest struct {
	bots map[botGame]tally
	ai   map[[2]int]tally
}

type botGame struct {
	plan       botPlan
	home, away int
}

// botHomes are the teams the bots play as: the default one, and a stronger one.
var botHomes = []int{0, 1}

// TestPlaytest plays every bot against every team and all teams against each
// other, and writes the results to docs/playtest-results.md. It only runs with
// the environment variable PLAYTEST_MATCHES, the matches per pairing. Use
// -count=1 too, or Go may reuse an earlier run and leave the file alone.
func TestPlaytest(t *testing.T) {
	s := os.Getenv("PLAYTEST_MATCHES")
	if s == "" {
		t.Skip("PLAYTEST_MATCHES is not set")
	}
	matches, err := strconv.Atoi(s)
	if err != nil || matches < 1 {
		t.Fatalf("PLAYTEST_MATCHES is %q, want a positive number", s)
	}
	version, err := codeVersion()
	if err != nil {
		t.Fatal(err)
	}

	p := playtest{bots: map[botGame]tally{}, ai: map[[2]int]tally{}}
	for a, away := range sim.Teams {
		for _, h := range botHomes {
			for _, plan := range allBots {
				p.bots[botGame{plan, h, a}] = playMany(matches, func(seed uint64) tally {
					return playBot(plan, sim.Teams[h], away, seed)
				})
			}
		}
		for h, home := range sim.Teams {
			p.ai[[2]int{h, a}] = playMany(matches, func(seed uint64) tally { return playAI(home, away, seed) })
		}
	}

	var out bytes.Buffer
	fmt.Fprintf(&out, "# Playtest results\n\n")
	fmt.Fprintf(&out, "Written by `TestPlaytest`; don't edit by hand. [playtest.md](playtest.md) explains the bots and how to read the numbers.\n\n")
	fmt.Fprintf(&out, "- **Date:** %s\n- **Version:** %s\n- **Matches:** %d per pairing and home side, %d in total\n",
		time.Now().Format("2 January 2006"), version, matches, matches*(len(p.bots)+len(p.ai)))
	p.write(&out)
	if err := os.WriteFile(playtestFile, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", playtestFile)
}

// codeVersion names the commit being tested, and says whether the code has
// changed since.
func codeVersion() (string, error) {
	version, err := exec.Command("git", "describe", "--tags", "--always").Output()
	if err != nil {
		return "", fmt.Errorf("git describe: %w", err)
	}
	changes, err := exec.Command("git", "status", "--porcelain", "--", "..", "../../go.mod").Output()
	if err != nil {
		return "", fmt.Errorf("git status: %w", err)
	}
	v := strings.TrimSpace(string(version))
	if len(changes) > 0 {
		v += " with uncommitted changes"
	}
	return v, nil
}

// write prints the results as Markdown tables.
func (p playtest) write(w io.Writer) {
	fmt.Fprintf(w, "\n## Bots against the AI\n\nMatches won / lost by the bot. The rest were draws.\n")
	for _, h := range botHomes {
		fmt.Fprintf(w, "\n### Playing as %s\n\n| Bot |", sim.Teams[h].Name)
		for _, away := range sim.Teams {
			fmt.Fprintf(w, " vs %s |", away.Name)
		}
		fmt.Fprintf(w, " All | Average goals, for–against |\n|---|%s---|---|\n", strings.Repeat("---|", len(sim.Teams)))
		for _, plan := range allBots {
			fmt.Fprintf(w, "| %s |", plan.name)
			var all tally
			for a := range sim.Teams {
				r := p.bots[botGame{plan, h, a}]
				all.add(r)
				fmt.Fprintf(w, " %d%% / %d%% |", percent(r.won, r.matches), percent(r.lost, r.matches))
			}
			fmt.Fprintf(w, " %d%% / %d%% | %s–%s |\n", percent(all.won, all.matches), percent(all.lost, all.matches),
				average(all.score[0], all.matches), average(all.score[1], all.matches))
		}
	}

	fmt.Fprintf(w, "\n## AI teams against each other\n\nBoth home sides together.\n\n")
	fmt.Fprintf(w, "| Teams | First wins | Draw | Second wins | Average goals | Knockouts per match |\n|---|---|---|---|---|---|\n")
	var mixed, same tally
	for i, first := range sim.Teams {
		for j := i + 1; j < len(sim.Teams); j++ {
			r := p.ai[[2]int{i, j}]
			r.add(swapped(p.ai[[2]int{j, i}]))
			mixed.add(r)
			fmt.Fprintf(w, "| %s – %s | %d%% | %d%% | %d%% | %s–%s | %s |\n", first.Name, sim.Teams[j].Name,
				percent(r.won, r.matches), percent(r.matches-r.won-r.lost, r.matches), percent(r.lost, r.matches),
				average(r.score[0], r.matches), average(r.score[1], r.matches), average(r.knockouts, r.matches))
		}
	}

	fmt.Fprintf(w, "\n### Same team on both sides\n\n")
	fmt.Fprintf(w, "| Team | Home wins | Away wins | Goals per match | Knockouts per match |\n|---|---|---|---|---|\n")
	row := func(name string, r tally) {
		fmt.Fprintf(w, "| %s | %d%% | %d%% | %s | %s |\n", name, percent(r.won, r.matches), percent(r.lost, r.matches),
			average(r.goals(), r.matches), average(r.knockouts, r.matches))
	}
	for i, team := range sim.Teams {
		r := p.ai[[2]int{i, i}]
		same.add(r)
		row(team.Name, r)
	}
	row("All", same)

	fmt.Fprintf(w, "\n## Shots and match flow\n\nThe AI row leaves out matches between two identical teams. For the bots, shots count only their own team's.\n\n")
	fmt.Fprintf(w, "| Player | Ordinary shots that score | Deathrows that score | Deathrows per match | Goals per match | Knockouts per match | Won / lost by knockout |\n|---|---|---|---|---|---|---|\n")
	flow := func(name string, r tally) {
		fmt.Fprintf(w, "| %s | %s | %s | %s | %s | %s | %d%% / %d%% |\n", name, scored(r.shotGoals, r.shots), scored(r.deathrowGoals, r.deathrows),
			average(r.deathrows, r.matches), average(r.goals(), r.matches), average(r.knockouts, r.matches),
			percent(r.wonByKnockout, r.matches), percent(r.lostByKnockout, r.matches))
	}
	flow("AI teams", mixed)
	for _, plan := range allBots {
		var all tally
		for g, r := range p.bots {
			if g.plan == plan {
				all.add(r)
			}
		}
		flow(plan.name, all)
	}
}

// swapped looks at the same matches from the away team's side.
func swapped(r tally) tally {
	r.won, r.lost = r.lost, r.won
	r.wonByKnockout, r.lostByKnockout = r.lostByKnockout, r.wonByKnockout
	r.score[0], r.score[1] = r.score[1], r.score[0]
	return r
}

func average(sum, matches int) string {
	return fmt.Sprintf("%.1f", float64(sum)/float64(max(1, matches)))
}

func scored(goals, shots int) string {
	if shots == 0 {
		return "none taken"
	}
	return fmt.Sprintf("%d%%", percent(goals, shots))
}

func TestPlaytestTables(t *testing.T) {
	p := playtest{
		bots: map[botGame]tally{
			{casualBot, 0, 0}: {matches: 10, won: 4, lost: 3, score: [2]int{20, 10}, shots: 40, shotGoals: 10},
			{casualBot, 0, 2}: {matches: 10, won: 1, lost: 8, score: [2]int{5, 30}, shots: 10, shotGoals: 0, wonByKnockout: 1, lostByKnockout: 3},
		},
		ai: map[[2]int]tally{
			// Marines win 6 of 10 away and 8 of 10 at home against Sea Cats.
			{0, 1}: {matches: 10, won: 3, lost: 6, score: [2]int{10, 20}, knockouts: 4},
			{1, 0}: {matches: 10, won: 8, lost: 1, score: [2]int{30, 14}, knockouts: 6, wonByKnockout: 2, deathrows: 8, deathrowGoals: 2},
			{2, 2}: {matches: 10, won: 5, lost: 4, score: [2]int{40, 35}, knockouts: 45},
		},
	}
	var out bytes.Buffer
	p.write(&out)
	for _, want := range []string{
		"| Casual | 40% / 30% | 0% / 0% | 10% / 80% | 0% / 0% | 25% / 55% | 1.2–2.0 |",
		"| Sea Cats – Marines | 20% | 10% | 70% | 1.2–2.5 | 0.5 |",
		"| Demons | 50% | 40% | 7.5 | 4.5 |",
		"| AI teams | none taken | 25% | 0.4 | 3.7 | 0.5 | 0% / 10% |",
		"| Casual | 20% | none taken | 0.0 | 3.2 | 0.0 | 5% / 15% |",
	} {
		if !strings.Contains(out.String(), want+"\n") {
			t.Errorf("missing row %s", want)
		}
	}
	if t.Failed() {
		t.Log(out.String())
	}
}
