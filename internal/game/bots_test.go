package game

import (
	"math"
	"runtime"
	"sync"
	"testing"

	"deathrowdemake/internal/ai"
	"deathrowdemake/internal/sim"
)

// bot stands in for a person with one simple plan. It sees the match late, as a
// person would, and moves in eight directions.
type bot struct {
	plan botPlan
	seen []botView
	tick int
}

type botPlan struct {
	name string
	// shotRange is how close to the hoop the bot starts to shoot, and charge
	// how many ticks it charges.
	shotRange float64
	charge    int
	// aimsAside is for shooting past the side of the hoop the goalkeeper
	// leaves open.
	aimsAside bool
	// fights is for going after opponents instead of the disc.
	fights bool
	// rolls is for rolling whenever an opponent is near while carrying.
	rolls bool
	// lunges is for lunging at every opponent who is near.
	lunges bool
	// defends is for blocking punches without the disc, and rolling onward from
	// attacks with it.
	defends bool
	// guards is how far in front of its own hoop the bot waits for the disc,
	// or zero to go after it.
	guards float64
}

var (
	casualBot   = botPlan{name: "Casual", shotRange: 170, charge: 25}
	carefulBot  = botPlan{name: "Careful shooter", shotRange: 150, charge: 50, aimsAside: true}
	fighterBot  = botPlan{name: "Fighter", shotRange: 170, charge: 25, fights: true}
	deathrowBot = botPlan{name: "Deathrows only", shotRange: 330, charge: sim.FullCharge + 2}
	brawlerBot  = botPlan{name: "Fighter with Deathrows", shotRange: 330, charge: sim.FullCharge + 2, fights: true}
	// hoopBot runs right up to the hoop and taps shoot.
	hoopBot = botPlan{name: "Runs to the hoop", shotRange: 32, charge: 1}

	rollBot = botPlan{name: "Rolls to the hoop", shotRange: 32, charge: 1, rolls: true}
	// guardBot is a casual player who also uses the block button.
	guardBot = botPlan{name: "Defender", shotRange: 170, charge: 25, defends: true}

	// lungeBot fights and also lunges at whoever is near.
	lungeBot = botPlan{name: "Fighter who lunges", shotRange: 170, charge: 25, fights: true, lunges: true}

	// waitBot is a second goalkeeper, and leaves everything else to its team.
	waitBot = botPlan{name: "Waits by the hoop", shotRange: 150, charge: 50, aimsAside: true, guards: 45}

	allBots = []botPlan{casualBot, carefulBot, fighterBot, deathrowBot, brawlerBot, hoopBot, rollBot, guardBot, lungeBot, waitBot}
)

// humanTeam is the team the bots play for, like the first person.
const humanTeam = 0

const botReaction = 14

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
	b.seen = append(b.seen, botView{append([]sim.Player(nil), m.Players...), m.Disc, g.controls.people[0].player})
	if len(b.seen) > botReaction {
		b.seen = b.seen[1:]
	}
	then := b.seen[0]
	if then.me != g.controls.people[0].player {
		return sim.Input{} // has not noticed yet that control moved
	}
	near := math.Inf(1) // the nearest opponent
	for _, p := range then.players {
		if p.Team == humanTeam || p.Out {
			continue
		}
		away := m.Players[then.me].Pos.Sub(p.Pos)
		near = min(near, away.Len())
		if !b.plan.defends || away.Len() > 40 {
			continue
		}
		switch attacked := p.Attack != sim.NoMove; {
		case then.disc.Holder == then.me && (attacked || p.Lunge > 0):
			return sim.Input{Move: sim.Vec{X: 1, Y: keyboardDir(away).Y}, Block: true}
		case attacked && then.disc.Holder != then.me:
			return sim.Input{Block: true}
		}
	}
	if then.disc.Holder == then.me {
		in := b.attack(m, then)
		in.Block = b.plan.rolls && !in.Shoot && near < 50 && b.tick%40 < 20
		return in
	}
	return b.defend(m, then)
}

// attack runs to the hoop with the disc, lines up and shoots.
func (b *bot) attack(m *sim.Match, then botView) sim.Input {
	const tooHigh = 9 // off the target's height, for a straight shot
	me := m.Players[then.me]
	hoop := m.Hoops[1-humanTeam]
	to, lineUp := hoop.Sub(me.Pos), float64(tooHigh)
	if b.plan.aimsAside {
		lineUp = 3
		keeper := then.players[len(then.players)-1]
		if keeper.Pos.Y > hoop.Y {
			to.Y -= 8
		} else {
			to.Y += 8
		}
	}
	if to.Len() >= b.plan.shotRange || to.X <= 20 {
		return sim.Input{Move: keyboardDir(sim.Vec{X: to.X, Y: 1.2 * to.Y})}
	}
	if math.Abs(to.Y) > lineUp && me.Charge == 0 {
		if math.Abs(math.Abs(to.Y)-to.X) < 12 {
			return sim.Input{Move: keyboardDir(to), Shoot: true} // on a diagonal
		}
		return sim.Input{Move: keyboardDir(sim.Vec{Y: to.Y})}
	}
	in := sim.Input{Move: sim.Vec{X: 1}, Shoot: me.Charge < b.plan.charge}
	if math.Abs(to.Y) > tooHigh {
		in.Move = keyboardDir(to)
	}
	return in
}

// defend goes for the disc and its carrier, or for the nearest opponent.
func (b *bot) defend(m *sim.Match, then botView) sim.Input {
	const (
		hitRange  = 26
		lungeFrom = 45
		farAway   = 170
	)
	me := m.Players[then.me].Pos
	if b.plan.guards > 0 {
		own := m.Hoops[humanTeam]
		to := then.disc.Pos.Sub(own)
		post := own.Add(to.Scale(b.plan.guards / max(1, to.Len())))
		return sim.Input{Move: keyboardDir(post.Sub(me))}
	}
	swing := b.tick%10 < 5
	if b.plan.fights {
		near, nearDist := sim.NoPlayer, math.Inf(1)
		for i, p := range then.players {
			if d := p.Pos.Sub(me).Len(); p.Team != humanTeam && !p.Out && d < nearDist {
				near, nearDist = i, d
			}
		}
		if near != sim.NoPlayer {
			to := then.players[near].Pos.Sub(me)
			lunge := b.plan.lunges && nearDist < lungeFrom && b.tick%30 == 0
			return sim.Input{Move: keyboardDir(to), Shoot: nearDist < hitRange && swing, Lunge: lunge}
		}
	}

	to := then.disc.Pos.Sub(me)
	in := sim.Input{Move: keyboardDir(to), Pass: to.Len() > farAway && b.tick%45 == 0}
	if h := then.disc.Holder; h != sim.NoPlayer && then.players[h].Team != humanTeam {
		switch d := then.players[h].Pos.Sub(me).Len(); {
		case d < hitRange:
			in.Shoot = swing
		case d < lungeFrom:
			in.Lunge = b.tick%30 == 0
		}
	}
	return in
}

// tally adds up what happened in one or more matches.
type tally struct {
	matches, won, lost int // by the home team
	score              [2]int
	knockouts          int
	// Matches won and lost by knocking out a whole team before full time.
	wonByKnockout, lostByKnockout int
	// Shots by the players being watched: the bot's team, or everyone.
	shots, shotGoals         int // without Deathrows
	deathrows, deathrowGoals int
	goalsInARow              int // within 3 seconds of the same team's last
	longestHold              int // ticks with one player, or free
}

func (t *tally) add(o tally) {
	t.matches += o.matches
	t.won += o.won
	t.lost += o.lost
	t.score[0] += o.score[0]
	t.score[1] += o.score[1]
	t.knockouts += o.knockouts
	t.wonByKnockout += o.wonByKnockout
	t.lostByKnockout += o.lostByKnockout
	t.shots += o.shots
	t.shotGoals += o.shotGoals
	t.deathrows += o.deathrows
	t.deathrowGoals += o.deathrowGoals
	t.goalsInARow += o.goalsInARow
	t.longestHold = max(t.longestHold, o.longestHold)
}

func (t tally) goals() int { return t.score[0] + t.score[1] }

// percent is n as a rounded percentage of all, or 0 of nothing.
func percent(n, all int) int {
	if all == 0 {
		return 0
	}
	return int(math.Round(100 * float64(n) / float64(all)))
}

// playBot plays a whole match with a bot in the human's place.
func playBot(plan botPlan, home, away sim.Team, seed uint64) tally {
	g := New(home, away, seed)
	b := &bot{plan: plan}
	return watch(g.match, func() { g.step(b.act(g)) }, func(team int) bool { return team == humanTeam })
}

// playAI plays a whole match between two AI teams.
func playAI(home, away sim.Team, seed uint64) tally {
	m, brain := sim.NewMatch(home, away), ai.New(seed)
	m.First = firstTeam(seed)
	in := make([]sim.Input, len(m.Players))
	step := func() {
		brain.Inputs(m, nil, in)
		m.Step(in)
	}
	return watch(m, step, func(int) bool { return true })
}

// watch steps a match to its end. It counts the shots of the teams for which
// watched returns true.
func watch(m *sim.Match, step func(), watched func(team int) bool) tally {
	r := tally{matches: 1}
	lastGoal, lastTeam := -1000, sim.NoTeam
	holder, held := sim.NoPlayer, 0
	shooter, deathrow := sim.NoTeam, false // of the last shot
	for tick := 0; !m.Over; tick++ {
		score, disc := m.Score, m.Disc
		step()
		if m.Disc.State == sim.DiscShot && disc.State != sim.DiscShot {
			shooter, deathrow = m.Players[disc.Holder].Team, m.Disc.Deathrow
			switch {
			case !watched(shooter):
			case deathrow:
				r.deathrows++
			default:
				r.shots++
			}
		}
		if m.Break > 0 || m.Disc.Holder != holder {
			holder, held = m.Disc.Holder, 0
		}
		held++
		r.longestHold = max(r.longestHold, held)
		for team := range score {
			if m.Score[team] == score[team] {
				continue
			}
			if team == shooter && watched(team) {
				if deathrow {
					r.deathrowGoals++
				} else {
					r.shotGoals++
				}
			}
			if team == lastTeam && tick-lastGoal < 3*sim.TicksPerSecond {
				r.goalsInARow++
			}
			lastGoal, lastTeam = tick, team
		}
	}
	switch m.Winner {
	case 0:
		r.won = 1
	case 1:
		r.lost = 1
	}
	r.score = m.Score
	if m.Clock > 0 {
		r.wonByKnockout, r.lostByKnockout = r.won, r.lost
	}
	for i := range m.Players {
		if m.Players[i].Out {
			r.knockouts++
		}
	}
	return r
}

// playMany adds up matches with seeds from 0. It leaves a few processor threads
// free, so that a long playtest doesn't slow down the computer.
func playMany(matches int, play func(seed uint64) tally) (sum tally) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	free := make(chan struct{}, max(1, runtime.NumCPU()-4))
	for seed := range uint64(matches) {
		free <- struct{}{}
		wg.Go(func() {
			r := play(seed)
			<-free
			mu.Lock()
			defer mu.Unlock()
			sum.add(r)
		})
	}
	wg.Wait()
	return sum
}

// TestNoPlanWinsAlone plays whole matches with one-trick bots. It fails if one
// trick beats everything, which happened before goalkeepers could stop a
// Deathrow and the AI backed away from punches.
func TestNoPlanWinsAlone(t *testing.T) {
	const matches = 60
	run := func(plan botPlan) tally {
		r := playMany(matches, func(seed uint64) tally {
			return playBot(plan, sim.Teams[1], sim.Teams[seed%4], seed)
		})
		t.Logf("%s: won %d of %d", plan.name, r.won, matches)
		return r
	}

	r := run(deathrowBot)
	if r.won > matches*3/5 {
		t.Errorf("only shooting Deathrows won %d of %d matches", r.won, matches)
	}
	rate, again := percent(r.deathrowGoals, r.deathrows), percent(r.goalsInARow, r.goals())
	t.Logf("%d%% of Deathrows scored, %d%% of goals came within 3s of the last", rate, again)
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

	if r := run(brawlerBot); r.won > matches*3/4 {
		t.Errorf("only fighting won %d of %d matches", r.won, matches)
	}

	// Knocking out a whole team is a second way to win, not the usual one.
	r = run(fighterBot)
	if out := r.wonByKnockout + r.lostByKnockout; out < matches/20 || out > matches/2 {
		t.Errorf("%d of %d matches of a fighter ended by knockout, want some but not most", out, matches)
	}

	if r := run(lungeBot); r.won > matches*3/4 {
		t.Errorf("only lunging and fighting won %d of %d matches", r.won, matches)
	}

	if r := run(rollBot); r.won > matches*3/5 {
		t.Errorf("only rolling to the hoop won %d of %d matches", r.won, matches)
	}

	if r := run(waitBot); r.won > matches*3/5 {
		t.Errorf("only waiting by the hoop won %d of %d matches", r.won, matches)
	}

	r = run(hoopBot)
	if r.won > matches/2 {
		t.Errorf("only shooting right at the hoop won %d of %d matches", r.won, matches)
	}
	// A run past the defence must stay worth trying.
	if r.score[humanTeam] == 0 {
		t.Error("shooting right at the hoop never scored")
	}
}

// TestCasualPlayer plays whole matches as someone new to the game, against every
// team. It only fails on hopeless results. TestPlaytest measures balance.
func TestCasualPlayer(t *testing.T) {
	const matches = 40
	home := sim.Teams[0]
	for _, away := range sim.Teams {
		t.Run(away.Key(), func(t *testing.T) {
			r := playMany(matches, func(seed uint64) tally { return playBot(casualBot, home, away, seed) })
			t.Logf("%s against %s: won %d, lost %d, goals %d-%d in %d matches",
				home.Name, away.Name, r.won, r.lost, r.score[0], r.score[1], matches)
			if r.won == matches || r.lost == matches || r.score[humanTeam] == 0 {
				t.Error("want a contest")
			}
		})
	}
}
