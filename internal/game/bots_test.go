package game

import (
	"math"
	"os"
	"strconv"
	"sync"
	"testing"

	"deathrowdemake/internal/sim"
)

// botStyle is a bot's plan. The bots stand in for people: they see other players
// late, as a person would, and move in eight directions.
type botStyle int

const (
	// deathrowBot goes for the disc and shoots nothing but Deathrows.
	deathrowBot botStyle = iota
	// brawlerBot goes for opponents, and also shoots nothing but Deathrows.
	brawlerBot
	// casualBot goes for the disc and takes quick shots from close by.
	casualBot
	// hoopBot goes for the disc, runs right up to the hoop and taps shoot.
	hoopBot
)

const botReaction = 14

type bot struct {
	style botStyle
	seen  []botView
	tick  int
}

type botView struct {
	players []sim.Player
	disc    sim.Disc
	// me is the player under the bot's control.
	me int
}

func keyboardDir(v sim.Vec) sim.Vec {
	if v.Len() < 3 {
		return sim.Vec{}
	}
	a := math.Round(math.Atan2(v.Y, v.X)/(math.Pi/4)) * math.Pi / 4
	return sim.Vec{X: math.Round(math.Cos(a)), Y: math.Round(math.Sin(a))}
}

func (b *bot) act(g *Game) sim.Input {
	m := g.match
	b.tick++
	b.seen = append(b.seen, botView{append([]sim.Player(nil), m.Players...), m.Disc, g.controls.player})
	if len(b.seen) > botReaction {
		b.seen = b.seen[1:]
	}
	then := b.seen[0]
	if b.style == casualBot || b.style == hoopBot {
		return b.casual(g, then)
	}
	me := m.Players[g.controls.player]

	if m.Disc.Holder == g.controls.player {
		// Line up with the hoop and always charge a Deathrow.
		to := m.Hoops[1].Sub(me.Pos)
		switch {
		case math.Abs(to.Y) > 6 && me.Charge == 0:
			return sim.Input{Move: keyboardDir(sim.Vec{Y: to.Y})}
		case to.X > 300:
			return sim.Input{Move: sim.Vec{X: 1}}
		}
		return sim.Input{Move: sim.Vec{X: 1}, Shoot: me.Charge < sim.FullCharge+2}
	}

	near, nearDist := sim.NoPlayer, math.Inf(1)
	for i, p := range then.players {
		if d := p.Pos.Sub(me.Pos).Len(); p.Team != humanTeam && !p.Out && d < nearDist {
			near, nearDist = i, d
		}
	}
	target := then.disc.Pos
	if b.style == brawlerBot && near != sim.NoPlayer {
		target = then.players[near].Pos
	}
	hit := nearDist < 26 && (b.style == brawlerBot || near == then.disc.Holder)
	return sim.Input{Move: keyboardDir(target.Sub(me.Pos)), Shoot: hit && b.tick%10 < 5}
}

// casual plays without any trick, like someone new to the game, except that
// hoopBot only shoots from right in front of the hoop.
func (b *bot) casual(g *Game, then botView) sim.Input {
	shotRange, charge := 170.0, 25 // of a quick shot
	if b.style == hoopBot {
		shotRange, charge = 32, 1
	}
	const (
		tooHigh   = 9 // off the hoop's height, for a straight shot
		hitRange  = 26
		lungeFrom = 45
		farAway   = 170
	)
	if then.me != g.controls.player {
		return sim.Input{} // has not noticed yet that control moved
	}
	me := g.match.Players[then.me]

	if then.disc.Holder == then.me {
		to := g.match.Hoops[1].Sub(me.Pos)
		if to.Len() >= shotRange || to.X <= 20 {
			return sim.Input{Move: keyboardDir(sim.Vec{X: to.X, Y: 1.2 * to.Y})}
		}
		high := math.Abs(to.Y) > tooHigh
		if high && me.Charge == 0 {
			if math.Abs(math.Abs(to.Y)-to.X) < 12 {
				return sim.Input{Move: keyboardDir(to), Shoot: true} // on a diagonal
			}
			return sim.Input{Move: keyboardDir(sim.Vec{Y: to.Y})}
		}
		in := sim.Input{Move: sim.Vec{X: 1}, Shoot: me.Charge < charge}
		if high {
			in.Move = keyboardDir(to)
		}
		return in
	}

	to := then.disc.Pos.Sub(me.Pos)
	in := sim.Input{Move: keyboardDir(to), Pass: to.Len() > farAway && b.tick%45 == 0}
	if h := then.disc.Holder; h != sim.NoPlayer && then.players[h].Team != humanTeam {
		switch d := then.players[h].Pos.Sub(me.Pos).Len(); {
		case d < hitRange:
			in.Shoot = b.tick%10 < 5
		case d < lungeFrom:
			in.Lunge = b.tick%30 == 0
		}
	}
	return in
}

type botResult struct {
	won, lost             bool
	score                 [2]int
	knockouts             int
	deathrows, scored     int
	goals, goalsInARow    int
	longestHold, holdTime int
}

// playBot plays a whole match with the bot in the human's place.
func playBot(style botStyle, home, away sim.Team, seed uint64) (r botResult) {
	g := New(home, away, seed)
	b := &bot{style: style}
	lastGoal, lastTeam, holder := -1000, sim.NoTeam, sim.NoPlayer
	mine := false
	for tick := 0; !g.over(); tick++ {
		score, disc := g.match.Score, g.match.Disc
		g.step(b.act(g))
		m := g.match
		if m.Disc.State == sim.DiscShot && disc.State != sim.DiscShot {
			mine = disc.Holder < sim.TeamSize && m.Disc.Deathrow
			if mine {
				r.deathrows++
			}
		}
		if m.Break > 0 || m.Disc.Holder != holder {
			holder, r.holdTime = m.Disc.Holder, 0
		}
		r.holdTime++
		r.longestHold = max(r.longestHold, r.holdTime)
		for team := range score {
			if m.Score[team] == score[team] {
				continue
			}
			r.goals++
			if mine && team == humanTeam {
				r.scored++
			}
			if team == lastTeam && tick-lastGoal < 3*sim.TicksPerSecond {
				r.goalsInARow++
			}
			lastGoal, lastTeam = tick, team
		}
	}
	r.won, r.lost = g.match.Winner == humanTeam, g.match.Winner == 1-humanTeam
	r.score = g.match.Score
	for i := range g.match.Players {
		if g.match.Players[i].Out {
			r.knockouts++
		}
	}
	return r
}

// TestNoPlanWinsAlone plays whole matches with one-trick bots. It fails if one
// trick beats everything, which happened before goalkeepers could stop a
// Deathrow and the AI backed away from punches.
func TestNoPlanWinsAlone(t *testing.T) {
	const matches = 60
	run := func(style botStyle) (sum botResult, wins int) {
		var mu sync.Mutex
		var wg sync.WaitGroup
		for seed := range uint64(matches) {
			wg.Go(func() {
				r := playBot(style, sim.Teams[1], sim.Teams[seed%4], seed)
				mu.Lock()
				defer mu.Unlock()
				if r.won {
					wins++
				}
				sum.score[humanTeam] += r.score[humanTeam]
				sum.deathrows += r.deathrows
				sum.scored += r.scored
				sum.goals += r.goals
				sum.goalsInARow += r.goalsInARow
				sum.longestHold = max(sum.longestHold, r.longestHold)
			})
		}
		wg.Wait()
		return sum, wins
	}

	r, wins := run(deathrowBot)
	rate, again := 100*r.scored/r.deathrows, 100*r.goalsInARow/r.goals
	t.Logf("Deathrow bot: won %d of %d, %d%% of Deathrows scored, %d%% of goals came within 3s of the last", wins, matches, rate, again)
	// Few score, since this bot always shoots at the goalkeeper.
	if rate > 65 {
		t.Errorf("%d%% of Deathrows scored, want fewer", rate)
	}
	if again > 25 {
		t.Errorf("%d%% of goals follow the same team's last within 3s", again)
	}
	if limit := 20 * sim.TicksPerSecond; r.longestHold > limit {
		t.Errorf("the disc stayed with one player, or free, for %d ticks", r.longestHold)
	}

	_, wins = run(brawlerBot)
	t.Logf("brawler: won %d of %d", wins, matches)
	if wins > matches*3/4 {
		t.Errorf("only fighting won %d of %d matches", wins, matches)
	}

	r, wins = run(hoopBot)
	t.Logf("shooting right at the hoop: won %d of %d", wins, matches)
	if wins > matches/2 {
		t.Errorf("only shooting right at the hoop won %d of %d matches", wins, matches)
	}
	// A run past the defence must stay worth trying.
	if r.score[humanTeam] == 0 {
		t.Error("shooting right at the hoop never scored")
	}
}

// TestCasualPlayer plays whole matches as someone new to the game, against every
// team. It only fails on hopeless results; run it with -v to see the rest. The
// environment variables PLAYTEST_MATCHES and PLAYTEST_TEAM set the matches per
// opponent and the bot's own team. Judging balance takes hundreds of matches.
func TestCasualPlayer(t *testing.T) {
	matches, home := 40, sim.Teams[0]
	if s := os.Getenv("PLAYTEST_MATCHES"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			t.Fatalf("PLAYTEST_MATCHES is %q, want a positive number", s)
		}
		matches = n
	}
	if s := os.Getenv("PLAYTEST_TEAM"); s != "" {
		team, err := sim.FindTeam(s)
		if err != nil {
			t.Fatalf("PLAYTEST_TEAM: %v", err)
		}
		home = team
	}
	for _, away := range sim.Teams {
		t.Run(away.Key(), func(t *testing.T) {
			results := make([]botResult, matches)
			var wg sync.WaitGroup
			for seed := range results {
				wg.Go(func() { results[seed] = playBot(casualBot, home, away, uint64(seed)) })
			}
			wg.Wait()

			var won, lost, knockouts int
			var goals [2]int
			for _, r := range results {
				if r.won {
					won++
				}
				if r.lost {
					lost++
				}
				knockouts += r.knockouts
				goals[0] += r.score[0]
				goals[1] += r.score[1]
			}
			per := func(n int) float64 { return float64(n) / float64(matches) }
			t.Logf("%s against %s: won %.0f%%, lost %.0f%%, goals %.1f-%.1f, %.1f knockouts a match, over %d matches",
				home.Name, away.Name, 100*per(won), 100*per(lost), per(goals[0]), per(goals[1]), per(knockouts), matches)
			// A handful of matches can all go one way by chance.
			if matches >= 40 && (won == matches || lost == matches || goals[0] == 0) {
				t.Errorf("won %d, lost %d and scored %d goals in %d matches; want a contest", won, lost, goals[0], matches)
			}
		})
	}
}
