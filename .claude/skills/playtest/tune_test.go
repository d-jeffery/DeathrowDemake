package game

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"deathrowdemake/internal/sim"
)

// TestTune prints a short summary for comparing values. Copy it into
// internal/game of a copy of the project. N is the matches per pairing, and
// BOTS the bots to play, by name and separated by semicolons, or "all".
func TestTune(t *testing.T) {
	matches, err := strconv.Atoi(os.Getenv("N"))
	if err != nil || matches < 1 {
		t.Fatal("set N to the matches per pairing")
	}
	var plans []botPlan
	for _, name := range strings.Split(os.Getenv("BOTS"), ";") {
		i := slices.IndexFunc(allBots, func(p botPlan) bool { return p.name == name })
		switch {
		case name == "all":
			plans = allBots
		case i >= 0:
			plans = append(plans, allBots[i])
		case name != "":
			t.Fatalf("no bot is called %q", name)
		}
	}

	for _, h := range botHomes {
		for _, plan := range plans {
			var all, demons tally
			for _, away := range sim.Teams {
				r := playMany(matches, func(seed uint64) tally { return playBot(plan, sim.Teams[h], away, seed) })
				all.add(r)
				if away.Key() == "demons" {
					demons = r
				}
			}
			fmt.Printf("%-9s %-23s won/lost %s, by knockout %s, against Demons %s, goals %s, knockouts %s\n",
				sim.Teams[h].Name, plan.name, share(all.won, all.lost, all), share(all.wonByKnockout, all.lostByKnockout, all),
				share(demons.won, demons.lost, demons), average(all.goals(), all.matches), average(all.knockouts, all.matches))
		}
	}

	var all tally
	for i, home := range sim.Teams {
		for _, away := range sim.Teams[i+1:] {
			r := playMany(matches, func(seed uint64) tally { return playAI(home, away, seed) })
			all.add(r)
			fmt.Printf("%s - %s %s\n", home.Name, away.Name, share(r.won, r.lost, r))
		}
	}
	fmt.Printf("Computer teams: goals %s, knockouts %s, ended by knockout %d%%\n",
		average(all.goals(), all.matches), average(all.knockouts, all.matches), percent(all.wonByKnockout+all.lostByKnockout, all.matches))
}

func share(won, lost int, of tally) string {
	return fmt.Sprintf("%d/%d%%", percent(won, of.matches), percent(lost, of.matches))
}
