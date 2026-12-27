// Package sim holds the match rules. It must not import Ebitengine: everything
// here runs headless, in court coordinates, one fixed tick at a time.
package sim

import "math"

// TicksPerSecond is the simulation rate. Express durations in ticks.
const TicksPerSecond = 60

// Court dimensions and entity sizes, in court units (one unit is one pixel at
// the internal resolution).
const (
	CourtWidth  = 640.0
	CourtHeight = 360.0

	PlayerRadius = 8.0
	DiscRadius   = 4.0

	// HoopInset is the distance from a hoop to the end wall behind it.
	HoopInset = 24.0
	// HoopRadius is half the width of a hoop's opening. Seen from above, the
	// opening is a line along Y.
	HoopRadius = 12.0
)

// TeamSize is the number of players each team has on the court.
const TeamSize = 4

const (
	// chargingSpeed scales the carrier's movement while charging a shot, and
	// lateChargingSpeed does so from lateCharge ticks on. Neither may be 0:
	// players turn by moving, so a carrier could no longer aim.
	chargingSpeed     = 0.5
	lateChargingSpeed = 0.35
	lateCharge        = hardCharge / 2

	// lungeSpeed scales running speed during a lunge.
	lungeSpeed    = 2.5
	lungeTicks    = 10
	lungeRecovery = 30
	// lungeMargin lets a lunge connect without the bodies overlapping.
	lungeMargin = 2.0

	// rollSpeed scales running speed during a roll. With the recovery, rolling
	// must not cover more ground than running.
	rollSpeed    = 2.0
	rollTicks    = 14
	rollRecovery = 14
)

// Vec is a position or direction in court coordinates: +X right, +Y down.
type Vec struct{ X, Y float64 }

func (v Vec) Add(o Vec) Vec             { return Vec{v.X + o.X, v.Y + o.Y} }
func (v Vec) Sub(o Vec) Vec             { return Vec{v.X - o.X, v.Y - o.Y} }
func (v Vec) Scale(s float64) Vec       { return Vec{v.X * s, v.Y * s} }
func (v Vec) Len() float64              { return math.Hypot(v.X, v.Y) }
func (v Vec) dot(o Vec) float64         { return v.X*o.X + v.Y*o.Y }
func (v Vec) lerp(o Vec, t float64) Vec { return v.Add(o.Sub(v).Scale(t)) }

// Input is what one player wants to do this tick, whoever is deciding:
// keyboard, gamepad or AI.
type Input struct {
	// Move is the desired direction. Lengths above 1 are treated as 1.
	Move Vec
	// Pass passes the disc this tick. Set it for a single tick per pass.
	Pass bool
	// Shoot charges a shot while true and fires when it becomes false.
	Shoot bool
	// Lunge starts a dash along the facing direction, which knocks down the
	// first opponent it reaches. Set it for a single tick; carriers ignore it.
	Lunge bool
	// Attack starts the next punch or kick of the combo. Set it for a single
	// tick per press; carriers ignore it.
	Attack bool
	// Block blocks while true and Move is zero. With a direction it starts a
	// roll that way instead, once per press.
	Block bool
}

type Player struct {
	// Team is 0 (attacks the right hoop) or 1 (attacks the left hoop).
	Team int
	Pos  Vec
	// Facing is a unit vector.
	Facing Vec
	// Stun is how many more ticks the player is unable to act.
	Stun int
	// Charge is how many ticks the player has been charging a shot.
	Charge int
	// Lunge is how many more ticks the player's lunge lasts.
	Lunge int
	// Roll is how many more ticks the player's roll lasts. Everything but other
	// players' bodies misses them meanwhile.
	Roll int
	// Recover is how many more ticks a roll, a missed lunge or a blocked attack
	// keeps the player from acting.
	Recover int
	// Blocking is whether the player blocks what comes from the front.
	Blocking bool

	Health int
	// Out marks a knocked-out player, who takes no further part.
	Out bool
	// Hits counts the punches and kicks taken, the last of them from HitBy.
	Hits  int
	HitBy int
	// Attack is the punch or kick in progress.
	Attack Move

	attackTicks int
	// combo is the position of the next move in the combo.
	combo      int
	comboPause int
	// queued means the button was pressed again during the current move.
	queued bool
	// guard is how many more ticks punches and kicks miss the player.
	guard int
	// tackled is how many more ticks lunges miss the player, unless they have
	// the disc. Without it, a tackled carrier could be tackled again at once.
	tackled int
	// slide is the velocity left over from a shove.
	slide Vec
	// rolled means the block button has been held since the last roll.
	rolled bool
}

// CanAct reports whether the player is in play and neither stunned nor
// recovering.
func (p *Player) CanAct() bool { return !p.Out && p.Stun == 0 && p.Recover == 0 }

// Match is the complete state of a match.
type Match struct {
	// Players holds team 0, then team 1.
	Players []Player
	Disc    Disc
	// Explosions counts the Deathrows that have gone off, by hitting a player or
	// being overcharged. ExplosionPos is where the last one did.
	Explosions   int
	ExplosionPos Vec
	// Teams is indexed by Player.Team.
	Teams [2]Team
	// Hoops holds the left hoop, then the right hoop.
	Hoops [2]Vec
	// Score is indexed by team.
	Score [2]int
	// First is the team that wins dead heats for the disc in round 1. Going
	// first is a slight disadvantage between teams that fight a lot, so set it
	// at random before the match, or one side is always worse off.
	First int
	// Round counts from 1 to Rounds.
	Round int
	// Clock is how many ticks are left in the round.
	Clock int
	// Break is how many ticks are left before the round starts.
	Break int
	// Over is set at the end of the last round, or once a whole team is
	// knocked out.
	Over bool
	// Winner is NoTeam until the match is over, and after a draw.
	Winner int
}

// formation is team 0's starting positions. Team 1 mirrors it.
var formation = [TeamSize]Vec{{260, 180}, {190, 80}, {190, 280}, {90, 180}}

// NewMatch sets up a match. The home team attacks the right hoop.
func NewMatch(home, away Team) *Match {
	m := &Match{
		Teams:  [2]Team{home, away},
		Round:  1,
		Clock:  RoundTicks,
		Break:  breakTicks,
		Winner: NoTeam,
		Hoops: [2]Vec{
			{HoopInset, CourtHeight / 2},
			{CourtWidth - HoopInset, CourtHeight / 2},
		},
	}
	for i := range 2 * TeamSize {
		m.Players = append(m.Players, Player{Team: i / TeamSize, Health: MaxHealth, HitBy: NoPlayer})
	}
	m.lineUp()
	return m
}

// StartPos is where player i starts a round.
func StartPos(i int) Vec {
	p := formation[i%TeamSize]
	if i >= TeamSize {
		p.X = CourtWidth - p.X
	}
	return p
}

// Step advances the match by one tick. inputs[i] drives Players[i]; players
// without an input stand still. Nothing moves during a break or once
// the match is over.
func (m *Match) Step(inputs []Input) {
	if m.Over {
		return
	}
	if m.Break > 0 {
		m.Break--
		return
	}
	// Contact is resolved after everyone has moved, so that neither team gains
	// from the order of players.
	var strikes, lunges, blocks []int
	for i := range m.Players {
		var in Input
		if i < len(inputs) {
			in = inputs[i]
		}
		p := &m.Players[i]
		if p.Out {
			continue
		}
		p.guard, p.tackled = max(0, p.guard-1), max(0, p.tackled-1)
		blocking := p.Blocking
		p.Blocking = false
		if !in.Block {
			p.rolled = false
		}
		if p.Stun > 0 {
			p.Stun--
			p.shift(p.slide)
			p.slide = p.slide.Scale(slideKeep)
			continue
		}
		if p.Recover > 0 {
			p.Recover--
			continue
		}
		if p.Roll > 0 {
			p.roll(m.Teams[p.Team].RunSpeed())
			continue
		}
		carrying := m.Disc.Holder == i
		if p.Attack == NoMove {
			if p.comboPause > 0 {
				p.comboPause--
			} else {
				p.combo = 0
			}
			if in.Attack && !in.Block && !carrying && p.Lunge == 0 {
				p.startAttack()
			}
		}
		if p.Attack != NoMove {
			p.move(limit(in.Move).Scale(attackSpeed), m.Teams[p.Team].RunSpeed())
			if p.attack(in.Attack) {
				strikes = append(strikes, i)
			}
			continue
		}
		if in.Block && p.Lunge == 0 && !(carrying && in.Pass) {
			if in.Move == (Vec{}) {
				p.Blocking, p.rolled, p.Charge = true, false, 0
				if !blocking {
					blocks = append(blocks, i)
				}
				continue
			}
			if !p.rolled {
				p.face(in.Move)
				p.Roll, p.rolled, p.Charge = rollTicks, true, 0
				p.roll(m.Teams[p.Team].RunSpeed())
				continue
			}
		}
		if p.Lunge == 0 && in.Lunge && !carrying {
			p.face(in.Move)
			p.Lunge = lungeTicks
		}
		if p.Lunge > 0 {
			p.shift(p.Facing.Scale(lungeSpeed * m.Teams[p.Team].RunSpeed()))
			lunges = append(lunges, i)
			continue
		}
		if carrying && in.Shoot {
			in.Move = limit(in.Move).Scale(p.chargingScale())
		}
		p.move(in.Move, m.Teams[p.Team].RunSpeed())
		if carrying {
			m.carry(i, in)
		}
	}
	for _, i := range blocks {
		m.faceNearest(i)
	}
	m.strike(strikes)
	m.lunge(lunges)
	m.separate()
	m.stepDisc()
	m.checkKnockouts()
	m.tickClock()
}

// chargingScale is how much of their speed a charging carrier keeps.
func (p *Player) chargingScale() float64 {
	if p.Charge >= lateCharge {
		return lateChargingSpeed
	}
	return chargingSpeed
}

// separate pushes overlapping players apart equally. All pushes are added up
// before any is applied, so the order of players does not matter.
func (m *Match) separate() {
	var push [2 * TeamSize]Vec
	for i := range m.Players {
		for j := i + 1; j < len(m.Players); j++ {
			p, q := &m.Players[i], &m.Players[j]
			if p.Out || q.Out {
				continue
			}
			apart := q.Pos.Sub(p.Pos)
			d := apart.Len()
			if d >= 2*PlayerRadius {
				continue
			}
			by := Vec{0, PlayerRadius} // for players in exactly the same place
			if d > 0 {
				by = apart.Scale((2*PlayerRadius - d) / 2 / d)
			}
			push[j] = push[j].Add(by)
			push[i] = push[i].Sub(by)
		}
	}
	for i := range m.Players {
		m.Players[i].shift(push[i])
	}
	if h := m.Disc.Holder; h != NoPlayer {
		m.Disc.Pos = carriedPos(&m.Players[h])
	}
}

// tackle is a lunge that has reached an opponent.
type tackle struct {
	by, victim       int
	carrier, blocked bool
}

// lunge resolves the lunges of the given players. Everyone's victim is chosen
// before anyone falls, so that two players who lunge at each other both do.
func (m *Match) lunge(lungers []int) {
	var tackles []tackle
	for _, i := range lungers {
		p := &m.Players[i]
		if p.Lunge == 0 {
			continue // interrupted by a hit this tick
		}
		p.Lunge--
		if v := m.lungeTarget(i); v != NoPlayer {
			p.Lunge = 0
			t := tackle{by: i, victim: v, carrier: m.Disc.Holder == v, blocked: m.Players[v].blocks(p.Pos)}
			tackles = append(tackles, t)
			if !t.blocked {
				continue
			}
		}
		if p.Lunge == 0 {
			p.Recover = lungeRecovery
		}
	}

	for _, t := range tackles {
		if t.blocked {
			continue
		}
		p, victim := &m.Players[t.by], &m.Players[t.victim]
		team := m.Teams[p.Team]
		if m.Disc.Holder == t.victim {
			m.release(t.victim, DiscLoose, p.Facing.Scale(team.knockSpeed()))
			// The tackler has to chase the disc like everyone else. The victim
			// is stunned for longer than the delay.
			m.Disc.thrower = t.by
		}
		victim.stun(max(victim.Stun, team.tackleStun()))
		victim.tackled = victim.Stun + guardTicks
		if !t.carrier {
			victim.guard = victim.tackled
		}
	}
}

// lungeTarget returns the opponent whom player i's dash has reached, or
// NoPlayer: the carrier if it can, otherwise the nearest.
func (m *Match) lungeTarget(i int) int {
	p := &m.Players[i]
	target, nearest := NoPlayer, 2*PlayerRadius+lungeMargin
	for j := range m.Players {
		o := &m.Players[j]
		if o.Team == p.Team || o.Out || o.Roll > 0 {
			continue
		}
		d := p.Pos.Sub(o.Pos).Len()
		if m.Disc.Holder == j {
			if d <= 2*PlayerRadius+lungeMargin || p.Pos.Sub(m.Disc.Pos).Len() <= reach {
				return j
			}
			continue
		}
		if o.tackled == 0 && o.guard == 0 && d <= nearest {
			target, nearest = j, d
		}
	}
	return target
}

// roll moves the player through one tick of a roll.
func (p *Player) roll(speed float64) {
	p.shift(p.Facing.Scale(rollSpeed * speed))
	p.Roll--
	if p.Roll == 0 {
		p.Recover = rollRecovery
	}
}

func (p *Player) move(dir Vec, speed float64) {
	dir = limit(dir)
	p.face(dir)
	p.shift(dir.Scale(speed))
}

// face turns the player toward dir, unless it is zero.
func (p *Player) face(dir Vec) {
	if l := dir.Len(); l > 0 {
		p.Facing = dir.Scale(1 / l)
	}
}

func (p *Player) shift(by Vec) {
	p.Pos.X = clamp(p.Pos.X+by.X, PlayerRadius, CourtWidth-PlayerRadius)
	p.Pos.Y = clamp(p.Pos.Y+by.Y, PlayerRadius, CourtHeight-PlayerRadius)
}

func (p *Player) stun(ticks int) {
	p.Stun = ticks
	p.Charge = 0
	p.Lunge = 0
	p.Roll = 0
	p.Recover = 0
	p.Blocking = false
	p.slide = Vec{}
	p.stopAttack()
}

// limit shortens v to length 1 if it is longer.
func limit(v Vec) Vec {
	if l := v.Len(); l > 1 {
		return v.Scale(1 / l)
	}
	return v
}

func clamp(v, lo, hi float64) float64 {
	return max(lo, min(v, hi))
}
