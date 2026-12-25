package game

import (
	"math"
	"sync"
	"testing"

	"deathrowdemake/internal/sim"
)

// The bots stand in for people with one simple plan each: go for the disc, or
// for opponents. Both shoot Deathrows whenever they have the disc. They see other
// players late, as a person would, and move in eight directions.
const botReaction = 14

type bot struct {
	brawler bool
	seen    []botView
	tick    int
}

type botView struct {
	players []sim.Player
	disc    sim.Disc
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
	b.seen = append(b.seen, botView{append([]sim.Player(nil), m.Players...), m.Disc})
	if len(b.seen) > botReaction {
		b.seen = b.seen[1:]
	}
	then := b.seen[0]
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
	if b.brawler && near != sim.NoPlayer {
		target = then.players[near].Pos
	}
	hit := nearDist < 26 && (b.brawler || near == then.disc.Holder)
	return sim.Input{Move: keyboardDir(target.Sub(me.Pos)), Shoot: hit && b.tick%10 < 5}
}

type botResult struct {
	won                   bool
	deathrows, scored     int
	goals, goalsInARow    int
	longestHold, holdTime int
}

func playBot(brawler bool, seed uint64) (r botResult) {
	g := New(sim.Teams[1], sim.Teams[seed%4], seed)
	b := &bot{brawler: brawler}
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
	r.won = g.match.Winner == humanTeam
	return r
}

// TestNoPlanWinsAlone plays whole matches with one-trick bots. It fails if one
// trick beats everything, which happened before goalkeepers could stop a
// Deathrow and the AI backed away from punches.
func TestNoPlanWinsAlone(t *testing.T) {
	const matches = 60
	run := func(brawler bool) (sum botResult, wins int) {
		var mu sync.Mutex
		var wg sync.WaitGroup
		for seed := range uint64(matches) {
			wg.Go(func() {
				r := playBot(brawler, seed)
				mu.Lock()
				defer mu.Unlock()
				if r.won {
					wins++
				}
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

	r, wins := run(false)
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

	_, wins = run(true)
	t.Logf("brawler: won %d of %d", wins, matches)
	if wins > matches*3/4 {
		t.Errorf("only fighting won %d of %d matches", wins, matches)
	}
}
