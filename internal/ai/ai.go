// Package ai plays the players no human controls. It sees the match only
// through package sim and answers with the same inputs a human would give.
package ai

import (
	"math"
	"math/rand/v2"

	"deathrowdemake/internal/sim"
)

// Tuning shared by all teams. Distances are in court units, times in ticks.
const (
	aimError       = 0.02 // largest error of a shot, in radians
	carrierDelay   = 12   // time between a carrier's decisions
	hurriedDelay   = 3    // the same after being hit
	effortTime     = 90   // time between rolls for helping or drifting
	shotRange      = 200
	pressured      = 36   // an opponent this close makes the carrier look for a pass
	unpressured    = 60   // with nobody this close there is time to charge
	deathrowChance = 0.3  // of going for a full charge when there is time
	gambleChance   = 0.12 // of going for one anyway when the line is blocked
	lungeRange     = 42
	maxHold        = 5 * sim.TicksPerSecond

	swingChance   = 0.1                    // per tick, of throwing a punch or kick at a foe in reach
	fightRange    = 40                     // a marked opponent this close may be attacked
	pickTime      = 1 * sim.TicksPerSecond // how long a picked fight lasts
	fleeChance    = 0.7                    // of backing off when hit, less 0.05 per point of temper
	fleeTime      = 180                    // how long they stay away
	maxTemper     = 6                      // the most that strength adds to eagerness to fight
	hitBackChance = 0.9                    // per tick, of hitting back at an attacker in reach
	closeFoe      = 80                     // an attacker this close comes before other duties
	helpRange     = 120                    // how far teammates come to help from

	protectChance = 0.003               // per tick and point of defence, of blocking or rolling away from an attack
	nearlyCharged = sim.FullCharge - 15 // a charge this long is about to become a Deathrow
	lateEagerness = 9                   // how many times likelier the carrier is lunged at from then on
	breakChance   = 0.2                 // per tick, of hitting a carrier who blocks
	blockTime     = 15                  // how long a block is held
	dodgeTime     = 20                  // a Deathrow this many ticks away is dodged

	keeperDepth = 26    // how far in front of the hoop the goalkeeper stands
	keeperReach = 75    // how far from the hoop the goalkeeper goes for the disc
	coverStun   = 30    // a teammate covers for a goalkeeper who is down for longer than this
	reliefRange = 90    // a human this close to their hoop guards it, so the goalkeeper plays outfield
	guardChance = 0.005 // per tick and point of defence, of the goalkeeper tackling a carrier near the hoop

	crowdRange  = 90  // opponents this close to their hoop crowd it
	clearFrom   = 350 // how near to the hoop the carrier is when teammates make room
	clearChance = 0.6 // per tick, of lunging at an opponent in reach who is in the way

	protectFrom = 35    // ticks of charging after which teammates protect the carrier
	threatRange = 60.0  // opponents this close to the carrier threaten them
	escortRange = 120.0 // how near to such an opponent a teammate is who goes for them
)

type role int

const (
	roleMove  role = iota // go to the target and stay there
	roleDrift             // the same, without hurrying
	roleChase             // get to a free disc
	rolePress             // go at the opposing carrier, hit and lunge
	roleGuard             // block the carrier's way to the hoop and tackle them
	roleClear             // knock the foe out of the carrier's way
	roleFight             // go after the foe in the grudge
	roleFlee              // get away from them
	roleCarry             // advance with the disc
	roleShoot             // charge and fire
	rolePass              // pass to the player in mate
)

// mind is what one player is currently trying to do.
type mind struct {
	role   role
	target sim.Vec
	// spot is where an attacking player wants to be. It lasts for spotTicks.
	spot      sim.Vec
	spotTicks int
	// wait is the time until the next decision.
	wait int
	// helping is false while a player neglects their teammates.
	helping     bool
	effortTicks int
	held        int
	// beside counts the ticks a presser has had the carrier in reach.
	beside int

	// foe is who to knock over in roleClear.
	foe int

	mate      int
	aim       sim.Vec
	aimOffset float64
	charge    int
	// blocking is how much longer the player holds a block.
	blocking int
	// gamble means finishing the charge even with an opponent closing in.
	gamble bool
}

// Brain decides for every AI player in a match. The same seed and the same
// match always lead to the same decisions.
type Brain struct {
	rng   *rand.Rand
	minds [2 * sim.TeamSize]mind
	// grudges outlast being stunned, unlike minds.
	grudges [2 * sim.TeamSize]grudge
}

// grudge is a player's wish to fight one opponent.
type grudge struct {
	foe   int
	ticks int
	// flee means getting away instead of hitting back.
	flee bool
	// provoked is false for a fight the player picked.
	provoked bool
	// hits is how many hits the player had taken when last checked.
	hits int
}

func New(seed uint64) *Brain {
	return &Brain{rng: rand.New(rand.NewPCG(seed, 0))}
}

// people says which players humans control.
type people [2 * sim.TeamSize]bool

// Inputs fills in[i] for every player except those in humans. in must have one
// element per player.
func (b *Brain) Inputs(m *sim.Match, humans []int, in []sim.Input) {
	var human people
	for _, i := range humans {
		human[i] = true
	}
	for i := range m.Players {
		in[i] = sim.Input{}
		b.feel(m, i)
		p := &m.Players[i]
		if human[i] || !p.CanAct() {
			// A carrier punched while charging goes on with the same shot, and
			// one who has rolled remembers how long they have had the disc.
			if human[i] || m.Disc.Holder != i || (p.Charge == 0 && p.Recover == 0) {
				b.minds[i] = mind{}
			}
			continue
		}
		in[i] = b.play(m, human, i)
	}
}

// temper is how eager a team is to fight: its strength, but no more than
// maxTemper. Demons hit so hard already that more would leave new players with
// hardly a chance.
func temper(t sim.Team) int { return min(t.Strength, maxTemper) }

// feel makes player i respond to being hit by an opponent: they hit back, or
// flee when their health is low. Strong teams stand their ground for longer.
// Teammates may come to help.
func (b *Brain) feel(m *sim.Match, i int) {
	g := &b.grudges[i]
	p := &m.Players[i]
	if g.ticks > 0 {
		g.ticks--
	}
	if p.Hits == g.hits {
		return
	}
	g.hits = p.Hits
	if m.Players[p.HitBy].Team == p.Team {
		return
	}
	team := m.Teams[p.Team]
	*g = grudge{
		foe:      p.HitBy,
		ticks:    30 + 5*temper(team),
		flee:     p.Health < 45-3*temper(team) || b.chance(fleeChance-0.05*float64(temper(team))),
		provoked: true,
		hits:     p.Hits,
	}
	if g.flee {
		g.ticks = fleeTime
	}
	for j := range m.Players {
		q, help := &m.Players[j], &b.grudges[j]
		if j != i && q.Team == p.Team && help.ticks == 0 && dist(q.Pos, p.Pos) < helpRange && b.chance(0.01*float64(team.Teamwork)) {
			help.foe, help.ticks, help.flee, help.provoked = p.HitBy, pickTime, false, true
		}
	}
}

func (b *Brain) play(m *sim.Match, human people, i int) sim.Input {
	md := &b.minds[i]
	p := &m.Players[i]
	team := m.Teams[p.Team]
	carrying := m.Disc.Holder == i

	if in, ok := b.protect(m, human, i); ok {
		if carrying {
			md.held++
		}
		return in
	}
	md.wait--
	md.spotTicks--
	if md.effortTicks--; md.effortTicks <= 0 {
		md.effortTicks = effortTime
		md.helping = b.chance(0.5 + 0.05*float64(team.Teamwork))
	}

	if !carrying {
		md.held = 0
		if md.role >= roleCarry || md.wait <= 0 {
			md.wait = 20 - team.Defence
			b.decide(m, human, i)
		}
		return b.act(m, i)
	}

	md.held++
	switch {
	case md.role < roleCarry:
		// Just gained the disc: take a moment to look around.
		md.role, md.wait, md.spotTicks = roleCarry, carrierDelay, 0
		if g := &b.grudges[i]; g.ticks > 0 && g.provoked {
			// Punched while carrying: get rid of the disc before the next one.
			md.wait = hurriedDelay
		}
	case md.role == roleCarry && md.wait <= 0:
		md.wait = carrierDelay
		b.decideCarrier(m, human, i)
	}
	return b.actCarrier(m, i)
}

// protect blocks or rolls away when an attack on player i is under way. It
// returns false if they carry on with what they were doing.
func (b *Brain) protect(m *sim.Match, human people, i int) (sim.Input, bool) {
	md := &b.minds[i]
	p := &m.Players[i]
	if md.blocking > 0 {
		md.blocking--
		return sim.Input{Block: true}, true
	}
	if p.Roll > 0 || p.Lunge > 0 || p.Attack != sim.NoMove || p.Charge > 0 || md.held > maxHold {
		return sim.Input{}, false
	}
	carrying := m.Disc.Holder == i
	alert := protectChance * float64(m.Teams[p.Team].Defence)
	roll := func(away sim.Vec) (sim.Input, bool) {
		// Not straight back, where the attacker is heading too.
		side := 0.8
		if b.chance(0.5) {
			side = -side
		}
		return sim.Input{Move: rotate(unit(away), side), Block: true}, true
	}

	for j := range m.Players {
		foe := &m.Players[j]
		if foe.Team == p.Team || foe.Out {
			continue
		}
		away := p.Pos.Sub(foe.Pos)
		// Punches don't stop a carrier, but slowing down for them would.
		hit := foe.WindingUp() && m.Target(j, foe.Attack) == i && !(carrying && foe.Attack == sim.Punch)
		lunge := foe.Lunge > 0 && carrying && away.Len() < lungeRange
		if !hit && !lunge || !b.chance(alert) {
			continue
		}
		if foe.Attack == sim.Punch {
			md.blocking = blockTime
			return sim.Input{Block: true}, true
		}
		return roll(away)
	}

	// The goalkeeper stays, or the shot would go in.
	d := &m.Disc
	if d.Deathrow && !isKeeper(m, human, i) {
		to := p.Pos.Sub(d.Pos)
		ahead := to.X*d.Vel.X + to.Y*d.Vel.Y
		speed := math.Hypot(d.Vel.X, d.Vel.Y)
		beside := math.Abs(to.X*d.Vel.Y-to.Y*d.Vel.X) / speed
		if ahead > 0 && ahead < dodgeTime*speed*speed && beside < sim.PlayerRadius+sim.DiscRadius && b.chance(alert) {
			return sim.Input{Move: rotate(unit(d.Vel), math.Pi/2), Block: true}, true
		}
	}
	return sim.Input{}, false
}

// decide picks the role of a player without the disc.
func (b *Brain) decide(m *sim.Match, human people, i int) {
	md := &b.minds[i]
	p := &m.Players[i]
	holder := m.Disc.Holder
	disc := m.Disc.Pos
	own := ownHoop(m, p.Team)

	// Someone attacking at close quarters comes before anything else.
	g := &b.grudges[i]
	angry := g.ticks > 0 && !m.Players[g.foe].Out
	if angry && g.provoked && dist(p.Pos, m.Players[g.foe].Pos) < closeFoe {
		md.role = roleFight
		if g.flee {
			md.role = roleFlee
		}
		return
	}

	if isKeeper(m, human, i) {
		near := dist(disc, own) < keeperReach
		switch {
		case near && holder == sim.NoPlayer:
			md.role = roleChase
		case near && m.Players[holder].Team != p.Team:
			md.role = roleGuard
		default:
			// Shuffle along the goal, but run when covering from further away.
			md.role, md.target = roleDrift, keeperSpot(m, p.Team)
			if dist(p.Pos, md.target) > 50 {
				md.role = roleMove
			}
		}
		return
	}

	if holder == sim.NoPlayer || m.Players[holder].Team != p.Team {
		if b.goesForDisc(m, human, i) {
			md.role = roleChase
			if holder != sim.NoPlayer {
				md.role = rolePress
			}
			return
		}
	}
	if angry && !g.flee {
		md.role = roleFight
		return
	}
	if !md.helping {
		md.role, md.target = roleDrift, homeSpot(i)
		return
	}

	md.role = roleMove
	switch {
	case holder == sim.NoPlayer:
		// Stay in shape, shifted toward the disc.
		home := homeSpot(i)
		md.target = sim.Vec{X: home.X + (disc.X-sim.CourtWidth/2)*0.6, Y: home.Y + (disc.Y-home.Y)*0.2}
	case m.Players[holder].Team == p.Team:
		foe := b.threat(m, human, i)
		if foe == sim.NoPlayer {
			foe = crowding(m, p.Team)
		}
		if foe != sim.NoPlayer {
			md.role, md.foe = roleClear, foe
			return
		}
		if md.spotTicks <= 0 {
			md.spot, md.spotTicks = b.openSpot(m, i), 60
		}
		md.target = md.spot
	default:
		var mark int
		md.target, mark = markSpot(m, human, i)
		if mark != sim.NoPlayer && dist(p.Pos, m.Players[mark].Pos) < fightRange && b.chance(0.004*float64(temper(m.Teams[p.Team]))) {
			g.foe, g.ticks, g.flee, g.provoked = mark, pickTime, false, false
			md.role = roleFight
		}
	}
}

// goesForDisc reports whether player i is their team's quickest AI outfield
// player to the disc.
func (b *Brain) goesForDisc(m *sim.Match, human people, i int) bool {
	best, bestTime := sim.NoPlayer, math.Inf(1)
	for j := range m.Players {
		p := &m.Players[j]
		if human[j] || isKeeper(m, human, j) || p.Team != m.Players[i].Team || !p.CanAct() {
			continue
		}
		if _, t := intercept(m, j); t < bestTime {
			best, bestTime = j, t
		}
	}
	return best == i
}

// crowding returns the opponent to knock over when the carrier of team is near
// the hoop and two or more opponents crowd it, as shots seldom get past two. It
// is the one furthest from the hoop, since the goalkeeper stands closest.
// Otherwise it is sim.NoPlayer.
func crowding(m *sim.Match, team int) int {
	goal := targetHoop(m, team)
	if dist(m.Players[m.Disc.Holder].Pos, goal) > clearFrom {
		return sim.NoPlayer
	}
	front, frontDist, count := sim.NoPlayer, 0.0, 0
	for j := range m.Players {
		o := &m.Players[j]
		if d := dist(o.Pos, goal); o.Team != team && o.CanAct() && d < crowdRange {
			count++
			if d > frontDist {
				front, frontDist = j, d
			}
		}
	}
	if count < 2 {
		return sim.NoPlayer
	}
	return front
}

// threat returns the opponent nearest to a teammate who has been charging for a while, if
// player i is the one to stop them. Only the nearest AI teammate who is helping
// goes, so that others stay open for a pass. Otherwise it is sim.NoPlayer.
func (b *Brain) threat(m *sim.Match, human people, i int) int {
	carrier := &m.Players[m.Disc.Holder]
	if carrier.Charge < protectFrom {
		return sim.NoPlayer
	}
	foe, foeDist := sim.NoPlayer, threatRange
	for j := range m.Players {
		o := &m.Players[j]
		if d := dist(o.Pos, carrier.Pos); o.Team != carrier.Team && o.CanAct() && d < foeDist {
			foe, foeDist = j, d
		}
	}
	if foe == sim.NoPlayer {
		return sim.NoPlayer
	}
	escort, escortDist := sim.NoPlayer, escortRange
	for j := range m.Players {
		p := &m.Players[j]
		if j == m.Disc.Holder || p.Team != carrier.Team || human[j] || !p.CanAct() || !b.minds[j].helping || isKeeper(m, human, j) {
			continue
		}
		if d := dist(p.Pos, m.Players[foe].Pos); d < escortDist {
			escort, escortDist = j, d
		}
	}
	if escort != i {
		return sim.NoPlayer
	}
	return foe
}

// openSpot looks for a place ahead of the carrier where a pass can arrive.
func (b *Brain) openSpot(m *sim.Match, i int) sim.Vec {
	p := &m.Players[i]
	carrier := m.Players[m.Disc.Holder].Pos
	goal, dir := targetHoop(m, p.Team), attackDir(p.Team)
	best, bestScore := p.Pos, math.Inf(-1)
	for range 8 {
		spot := sim.Vec{
			X: carrier.X + dir*(b.rng.Float64()*200-40),
			Y: 40 + b.rng.Float64()*(sim.CourtHeight-80),
		}
		spot.X = max(60, min(spot.X, sim.CourtWidth-60))
		score := min(nearestOpponent(m, p.Team, spot), 80)
		score += min(laneClearance(m, p.Team, carrier, spot), 40)
		score -= 0.3 * dist(p.Pos, spot)
		score -= 0.15 * dist(spot, goal)
		for j := range m.Players {
			if j != i && m.Players[j].Team == p.Team && !m.Players[j].Out {
				score -= max(0, 80-dist(m.Players[j].Pos, spot))
			}
		}
		if score > bestScore {
			best, bestScore = spot, score
		}
	}
	return best
}

// markSpot pairs the team's free outfield players with the opponents nearest
// to them. It returns player i's place between their opponent and the hoop, and
// the opponent, who may be sim.NoPlayer.
func markSpot(m *sim.Match, human people, i int) (spot sim.Vec, mark int) {
	p := &m.Players[i]
	own := ownHoop(m, p.Team)
	taken := [2 * sim.TeamSize]bool{}
	for j := range m.Players {
		q := &m.Players[j]
		if human[j] || isKeeper(m, human, j) || q.Team != p.Team || q.Out {
			continue
		}
		best := math.Inf(1)
		mark = sim.NoPlayer
		for k := range m.Players {
			o := &m.Players[k]
			if o.Team == p.Team || o.Out || k == m.Disc.Holder || isKeeper(m, human, k) || taken[k] {
				continue
			}
			if d := dist(q.Pos, o.Pos); d < best {
				mark, best = k, d
			}
		}
		if mark == sim.NoPlayer {
			break
		}
		taken[mark] = true
		if j == i {
			gap := 55 - 3*float64(m.Teams[p.Team].Defence)
			pos := m.Players[mark].Pos
			return pos.Add(unit(own.Sub(pos)).Scale(gap)), mark
		}
	}
	return homeSpot(i), sim.NoPlayer
}

func keeperSpot(m *sim.Match, team int) sim.Vec {
	own := ownHoop(m, team)
	y := (m.Disc.Pos.Y - own.Y) * 0.4
	return sim.Vec{X: own.X + attackDir(team)*keeperDepth, Y: own.Y + max(-34, min(y, 34))}
}

// act carries out the role of a player without the disc.
func (b *Brain) act(m *sim.Match, i int) sim.Input {
	md := &b.minds[i]
	p := &m.Players[i]
	switch md.role {
	case roleChase:
		if m.Disc.Holder == sim.NoPlayer {
			at, _ := intercept(m, i)
			return sim.Input{Move: toward(m, i, at)}
		}
	case rolePress:
		if h := m.Disc.Holder; h != sim.NoPlayer && m.Players[h].Team != p.Team {
			prey := m.Players[h].Pos
			in := sim.Input{Move: unit(prey.Sub(p.Pos))}
			eager := 0.002 + 0.001*float64(m.Teams[p.Team].Defence)
			// Punches don't stop a charge, but lunges do.
			if m.Players[h].Charge >= nearlyCharged && dist(p.Pos, prey) < lungeRange && b.chance(eager*lateEagerness) {
				in.Lunge = true
				return in
			}
			if b.canHit(m, i) {
				// The longer the chance lasts, the likelier the swing.
				md.beside++
				in.Attack = b.chance(eager*0.3 + 0.00025*float64(md.beside))
				if m.Players[h].Blocking {
					// Only the kick at the end of a combo breaks a block.
					in.Attack = b.chance(breakChance)
				}
			} else {
				md.beside = 0
				in.Lunge = dist(p.Pos, prey) < lungeRange && b.chance(eager)
			}
			return in
		}
	case roleGuard:
		if h := m.Disc.Holder; h != sim.NoPlayer && m.Players[h].Team != p.Team {
			prey, own := m.Players[h].Pos, ownHoop(m, p.Team)
			if dist(p.Pos, prey) < lungeRange && b.chance(guardChance*float64(m.Teams[p.Team].Defence)) {
				return sim.Input{Move: unit(prey.Sub(p.Pos)), Lunge: true}
			}
			return sim.Input{Move: toward(m, i, own.Add(unit(prey.Sub(own)).Scale(keeperDepth)))}
		}
	case roleClear:
		if h := m.Disc.Holder; h != sim.NoPlayer && m.Players[h].Team == p.Team {
			to := m.Players[md.foe].Pos.Sub(p.Pos)
			return sim.Input{Move: unit(to), Lunge: to.Len() < lungeRange && b.chance(clearChance)}
		}
	case roleFight:
		g := &b.grudges[i]
		if foe := &m.Players[g.foe]; g.ticks > 0 && !foe.Out {
			eager := swingChance
			if g.provoked {
				eager = hitBackChance
			}
			return sim.Input{
				Move:   unit(foe.Pos.Sub(p.Pos)),
				Attack: b.canHit(m, i) && b.chance(eager),
			}
		}
	case roleFlee:
		// Away from the attacker, bending toward the middle to avoid corners.
		away := unit(p.Pos.Sub(m.Players[b.grudges[i].foe].Pos))
		middle := unit(sim.Vec{X: sim.CourtWidth / 2, Y: sim.CourtHeight / 2}.Sub(p.Pos))
		return sim.Input{Move: unit(away.Add(middle.Scale(0.5)))}
	case roleDrift:
		return sim.Input{Move: toward(m, i, md.target).Scale(0.3)}
	case roleMove:
		return sim.Input{Move: toward(m, i, md.target)}
	}
	// The situation changed since the last decision, and the player has not
	// noticed yet.
	return sim.Input{}
}

// canHit reports whether player i's next move would hit an opponent. It is
// false when a teammate is in the way.
func (b *Brain) canHit(m *sim.Match, i int) bool {
	p := &m.Players[i]
	target := m.Target(i, p.NextMove())
	return target != sim.NoPlayer && m.Players[target].Team != p.Team
}

// decideCarrier chooses between shooting, passing and carrying on.
func (b *Brain) decideCarrier(m *sim.Match, human people, i int) {
	md := &b.minds[i]
	p := &m.Players[i]
	pressure := nearestOpponent(m, p.Team, p.Pos)
	mustAct := md.held > maxHold

	if b.considerShot(m, i, pressure, mustAct) {
		return
	}

	willing := 0.25 + 0.07*float64(m.Teams[p.Team].Teamwork)
	if pressure > pressured {
		willing *= 0.2
	}
	if g := &b.grudges[i]; g.ticks > 0 && g.provoked && dist(p.Pos, m.Players[g.foe].Pos) < closeFoe {
		willing = 1
	}
	if mustAct || b.chance(willing) {
		if mate := bestPass(m, human, i); mate != sim.NoPlayer {
			md.role, md.mate = rolePass, mate
			return
		}
	}

	goal := targetHoop(m, p.Team)
	if md.spotTicks <= 0 || dist(p.Pos, md.spot) < 10 {
		md.spotTicks = 2 * sim.TicksPerSecond
		md.spot = sim.Vec{
			X: goal.X - attackDir(p.Team)*(70+b.rng.Float64()*80),
			Y: goal.Y + b.rng.Float64()*160 - 80,
		}
	}
	md.target = md.spot
}

// considerShot starts a shot if one looks promising.
func (b *Brain) considerShot(m *sim.Match, i int, pressure float64, mustAct bool) bool {
	md := &b.minds[i]
	p := &m.Players[i]
	goal := targetHoop(m, p.Team)
	ahead := (goal.X - p.Pos.X) * attackDir(p.Team)
	if ahead < 25 || (dist(p.Pos, goal) > shotRange && !mustAct) {
		return false
	}

	// Aim at the part of the opening that is hardest to block.
	best, bestClear := 0.0, math.Inf(-1)
	for offset := -8.0; offset <= 8; offset += 4 {
		aim := sim.Vec{X: goal.X, Y: goal.Y + offset}
		if c := laneClearance(m, p.Team, p.Pos, aim); c > bestClear {
			best, bestClear = offset, c
		}
	}
	// A harder shot takes longer but is harder to catch.
	charge := 12 + b.rng.IntN(15)
	if pressure > pressured {
		charge = 35 + b.rng.IntN(20)
	}
	clear := bestClear > sim.ShotReach(charge, dist(p.Pos, goal))

	gamble := false
	switch {
	case pressure > unpressured && bestClear > sim.ShotReach(sim.FullCharge, dist(p.Pos, goal)) && b.chance(deathrowChance):
		// Anyone in the way would stop a Deathrow.
		md.charge = sim.FullCharge + 3
	case clear:
		md.charge = charge
	case mustAct || b.chance(gambleChance):
		md.charge = sim.FullCharge + 3
		gamble = true
	default:
		return false
	}
	md.role, md.gamble = roleShoot, gamble
	md.aim = sim.Vec{X: goal.X, Y: goal.Y + best}
	md.aimOffset = (b.rng.Float64()*2 - 1) * aimError
	return true
}

// bestPass finds the teammate best placed to receive, or sim.NoPlayer.
func bestPass(m *sim.Match, human people, i int) int {
	p := &m.Players[i]
	goal := targetHoop(m, p.Team)
	best, bestScore := sim.NoPlayer, math.Inf(-1)
	for j := range m.Players {
		q := &m.Players[j]
		if j == i || isKeeper(m, human, j) || q.Team != p.Team || !q.CanAct() {
			continue
		}
		clear := laneClearance(m, p.Team, p.Pos, q.Pos)
		if d := dist(p.Pos, q.Pos); clear < 18 || d < 50 || d > 330 {
			continue
		}
		score := min(clear, 60) + min(nearestOpponent(m, p.Team, q.Pos), 80) - 0.3*dist(q.Pos, goal)
		if score > bestScore {
			best, bestScore = j, score
		}
	}
	return best
}

func (b *Brain) actCarrier(m *sim.Match, i int) sim.Input {
	md := &b.minds[i]
	p := &m.Players[i]
	switch md.role {
	case rolePass:
		md.role = roleCarry
		return sim.Input{Move: unit(m.Players[md.mate].Pos.Sub(p.Pos)), Pass: true}
	case roleShoot:
		aim := rotate(unit(md.aim.Sub(p.Pos)), md.aimOffset)
		rushed := !md.gamble && nearestOpponent(m, p.Team, p.Pos) < 28
		close := (md.aim.X-p.Pos.X)*attackDir(p.Team) < 22
		if p.Charge >= md.charge || (p.Charge > 0 && (rushed || close)) {
			md.role = roleCarry
			return sim.Input{Move: aim}
		}
		return sim.Input{Move: aim, Shoot: true}
	}
	if md.target == (sim.Vec{}) {
		return sim.Input{}
	}

	// Run for the target, bending away from opponents in the way.
	dir := unit(md.target.Sub(p.Pos))
	for j := range m.Players {
		o := &m.Players[j]
		if o.Team == p.Team || !o.CanAct() {
			continue
		}
		away := p.Pos.Sub(o.Pos)
		if d := away.Len(); d > 0 && d < 60 {
			dir = dir.Add(away.Scale((60 - d) / 60 * 1.2 / d))
		}
	}
	return sim.Input{Move: unit(dir)}
}

func (b *Brain) chance(p float64) bool { return b.rng.Float64() < p }

// intercept estimates where and how soon player i can meet the disc.
func intercept(m *sim.Match, i int) (sim.Vec, float64) {
	p := &m.Players[i]
	speed := m.Teams[p.Team].RunSpeed()
	d := m.Disc
	if d.Holder != sim.NoPlayer {
		return d.Pos, dist(p.Pos, d.Pos) / speed
	}
	const horizon = 90
	for t := range horizon {
		if d.Eject == 0 && dist(p.Pos, d.Pos) <= float64(t)*speed+sim.PlayerRadius {
			return d.Pos, float64(t)
		}
		d.Advance()
	}
	return d.Pos, max(horizon, dist(p.Pos, d.Pos)/speed)
}

// toward steers player i to a point without overshooting it.
func toward(m *sim.Match, i int, to sim.Vec) sim.Vec {
	p := &m.Players[i]
	v := to.Sub(p.Pos)
	speed := m.Teams[p.Team].RunSpeed()
	if v.Len() <= speed {
		return v.Scale(1 / speed)
	}
	return unit(v)
}

// nearestOpponent is the distance from a point to the closest opponent of team
// who can act.
func nearestOpponent(m *sim.Match, team int, from sim.Vec) float64 {
	best := math.Inf(1)
	for j := range m.Players {
		if o := &m.Players[j]; o.Team != team && o.CanAct() {
			best = min(best, dist(from, o.Pos))
		}
	}
	return best
}

// laneClearance is how far the nearest able opponent of team is from the
// straight line between two points.
func laneClearance(m *sim.Match, team int, from, to sim.Vec) float64 {
	best := math.Inf(1)
	line := to.Sub(from)
	length2 := line.X*line.X + line.Y*line.Y
	for j := range m.Players {
		o := &m.Players[j]
		if o.Team == team || !o.CanAct() {
			continue
		}
		t := 0.0
		if length2 > 0 {
			rel := o.Pos.Sub(from)
			t = max(0, min((rel.X*line.X+rel.Y*line.Y)/length2, 1))
		}
		best = min(best, dist(o.Pos, from.Add(line.Scale(t))))
	}
	return best
}

// isKeeper reports whether player i is their team's goalkeeper: the last in
// the formation who is still in and free to do it. The carrier and players whom
// humans control are not, so the next one covers for them. A team's only player
// left stays outfield, or nobody would go for the disc. While a human guards the
// hoop, their team has no goalkeeper: two of them would stop nearly every shot.
//
// The next one also covers for a goalkeeper who is down for a while, provided
// another AI player is left for the disc.
func isKeeper(m *sim.Match, human people, i int) bool {
	own := ownHoop(m, m.Players[i].Team)
	last, in := sim.NoPlayer, 0
	cover, able := sim.NoPlayer, 0 // among those who are not down
	for j := range m.Players {
		p := &m.Players[j]
		if p.Team != m.Players[i].Team || p.Out {
			continue
		}
		in++
		switch {
		case j == m.Disc.Holder:
		case !human[j]:
			last = j
			if p.Stun <= coverStun {
				cover = j
				able++
			}
		case p.CanAct() && dist(p.Pos, own) < reliefRange:
			return false
		}
	}
	if able > 1 {
		last = cover
	}
	return i == last && in > 1
}

func homeSpot(i int) sim.Vec { return sim.StartPos(i) }

func ownHoop(m *sim.Match, team int) sim.Vec    { return m.Hoops[team] }
func targetHoop(m *sim.Match, team int) sim.Vec { return m.Hoops[1-team] }

// attackDir is the sign of X toward the hoop that team attacks.
func attackDir(team int) float64 { return float64(1 - 2*team) }

func dist(a, b sim.Vec) float64 { return a.Sub(b).Len() }

func unit(v sim.Vec) sim.Vec {
	if l := v.Len(); l > 0 {
		return v.Scale(1 / l)
	}
	return v
}

func rotate(v sim.Vec, angle float64) sim.Vec {
	sin, cos := math.Sincos(angle)
	return sim.Vec{X: v.X*cos - v.Y*sin, Y: v.X*sin + v.Y*cos}
}
