package sim

import "math"

// MaxHealth is every player's health at the start of a match.
const MaxHealth = 100

const (
	// comboPause is how many ticks after a move the next press still
	// continues the combo.
	comboPause = 15
	// attackSpeed scales movement during a punch or kick.
	attackSpeed = 0.5
	// attackArc is the cosine of the widest angle to either side of the facing
	// direction at which a move lands.
	attackArc = 0.5
	// strikeTicks is how long a move counts as Striking.
	strikeTicks = 6
	// guardTicks is how long after a kick's stun the victim stays safe.
	guardTicks = 30
	// slideKeep is the fraction of a shove's speed kept each tick.
	slideKeep = 0.8
)

// Move is a kind of attack.
type Move int

const (
	NoMove Move = iota
	Punch
	Kick
)

// combo is the order of moves when attacking repeatedly.
var combo = [...]Move{Punch, Punch, Kick}

// moveStats describes a move. Times are in ticks. Reach is measured between
// the players' centres.
type moveStats struct {
	damage float64
	reach  float64
	windUp int
	total  int
	stun   int
	// shove is how fast the victim starts sliding away.
	shove float64
	// guard protects the victim from further moves until after the stun.
	guard bool
	// drops makes a carrier lose the disc.
	drops bool
}

var moves = map[Move]moveStats{
	Punch: {damage: 2, reach: 22, windUp: 4, total: 16, stun: 8},
	Kick:  {damage: 7, reach: 28, windUp: 10, total: 32, stun: 35, shove: 4, guard: true, drops: true},
}

// hit is a move that landed this tick.
type hit struct {
	attacker, victim int
	move             Move
}

// NextMove is the move the player's next press would start.
func (p *Player) NextMove() Move { return combo[p.combo] }

// Striking reports whether the player's fist or foot is extended.
func (p *Player) Striking() bool {
	since := p.attackTicks - moves[p.Attack].windUp
	return p.Attack != NoMove && since >= 0 && since < strikeTicks
}

func (p *Player) startAttack() {
	p.Attack = p.NextMove()
	p.attackTicks = 0
	p.queued = false
}

// stopAttack ends the current move and starts the combo over.
func (p *Player) stopAttack() {
	p.Attack = NoMove
	p.combo = 0
	p.queued = false
}

// attack advances the player's move by one tick and reports whether it
// strikes now.
func (p *Player) attack(press bool) bool {
	stats := moves[p.Attack]
	p.attackTicks++
	if press && p.attackTicks > stats.windUp {
		p.queued = true
	}
	if p.attackTicks >= stats.total {
		p.Attack = NoMove
		p.combo = (p.combo + 1) % len(combo)
		p.comboPause = comboPause
		if p.queued {
			p.startAttack()
		}
	}
	return p.attackTicks == stats.windUp
}

// strike lands the moves of the given players. All targets are chosen before
// any hit takes effect, so that players can hit each other at the same time.
func (m *Match) strike(attackers []int) {
	var hits []hit
	for _, i := range attackers {
		move := m.Players[i].Attack
		if victim := m.Target(i, move); victim != NoPlayer {
			hits = append(hits, hit{i, victim, move})
		}
	}
	for _, h := range hits {
		m.land(h)
	}
}

// Target returns the player whom a move by player i would hit right now, or
// NoPlayer. Teammates count.
func (m *Match) Target(i int, move Move) int {
	p := &m.Players[i]
	best, bestDist := NoPlayer, math.Inf(1)
	for j := range m.Players {
		o := &m.Players[j]
		if j == i || o.Out || o.guard > 0 {
			continue
		}
		to := o.Pos.Sub(p.Pos)
		d := to.Len()
		if d <= moves[move].reach && to.dot(p.Facing) >= attackArc*d && d < bestDist {
			best, bestDist = j, d
		}
	}
	return best
}

// land applies a hit.
func (m *Match) land(h hit) {
	attacker, victim := &m.Players[h.attacker], &m.Players[h.victim]
	if victim.Out {
		return
	}
	stats := moves[h.move]
	team := m.Teams[attacker.Team]

	away := attacker.Facing
	if d := victim.Pos.Sub(attacker.Pos); d.Len() > 0 {
		away = d.Scale(1 / d.Len())
	}
	damage := int(math.Round(stats.damage * team.damageScale()))
	if m.Disc.Holder == h.victim && (stats.drops || damage >= victim.Health) {
		m.release(h.victim, DiscLoose, away.Scale(team.knockSpeed()))
	}

	victim.Hits++
	victim.HitBy = h.attacker
	charge := victim.Charge
	victim.stun(max(victim.Stun, stats.stun))
	if m.Disc.Holder == h.victim {
		victim.Charge = charge // it goes on after the stun
	}
	victim.slide = away.Scale(stats.shove)
	if stats.guard {
		victim.guard = victim.Stun + guardTicks
	}
	victim.hurt(damage)
}

// hurt takes health from the player, and knocks them out when none is left.
func (p *Player) hurt(damage int) {
	p.Health = max(0, p.Health-damage)
	p.Out = p.Health == 0
}

// checkKnockouts ends the match when everyone on a team is out. Call it once
// all contact in a tick is resolved: both teams can lose their last player at
// the same time, and then the score decides.
func (m *Match) checkKnockouts() {
	var in, out [2]int
	for i := range m.Players {
		if p := &m.Players[i]; p.Out {
			out[p.Team]++
		} else {
			in[p.Team]++
		}
	}
	gone := func(team int) bool { return in[team] == 0 && out[team] > 0 }
	switch {
	case gone(0) && gone(1):
		m.endOnScore()
	case gone(0):
		m.end(1)
	case gone(1):
		m.end(0)
	}
}
