package sim

import "math"

// NoPlayer is Disc.Holder's value when nobody has the disc.
const NoPlayer = -1

// Shot timing, in ticks.
const (
	// FullCharge is the charge at which a shot becomes a Deathrow.
	FullCharge = 60
	// Overcharge is the charge at which the carrier is stunned.
	Overcharge = 105

	overchargeStun = 90
	deathrowStun   = 180
	// recatchDelay stops the thrower from catching their own throw.
	recatchDelay = 15
)

// Speeds, in units per tick.
const (
	passSpeed    = 300.0 / TicksPerSecond
	minShotSpeed = 240.0 / TicksPerSecond
	maxShotSpeed = 480.0 / TicksPerSecond
	restSpeed    = 0.05
)

// Fractions of its speed that the disc keeps.
const (
	looseDrag  = 0.97 // per tick, while loose
	bounceKeep = 0.5  // after hitting a wall
	goalKeep   = 0.25 // after scoring
)

const reach = PlayerRadius + DiscRadius

type DiscState int

const (
	// DiscLoose is on the ground or slowing down.
	DiscLoose DiscState = iota
	DiscHeld
	DiscPass
	// DiscShot is the only state that can score.
	DiscShot
)

type Disc struct {
	Pos   Vec
	Vel   Vec
	State DiscState
	// Holder is the index of the carrying player, or NoPlayer.
	Holder int
	// Deathrow marks a fully charged shot, which stuns whoever it hits.
	Deathrow bool

	thrower int
	// recatch is how many more ticks the thrower cannot touch the disc.
	recatch int
}

// carry handles the actions of player i, who has the disc.
func (m *Match) carry(i int, in Input) {
	p := &m.Players[i]
	m.Disc.Pos = carriedPos(p)

	if in.Pass {
		if target := m.passTarget(i); target != NoPlayer {
			dir := m.Players[target].Pos.Sub(m.Disc.Pos)
			if l := dir.Len(); l > 0 {
				m.release(i, DiscPass, dir.Scale(passSpeed/l))
				return
			}
		}
	}

	if in.Shoot {
		p.Charge++
		if p.Charge >= Overcharge {
			m.release(i, DiscLoose, Vec{})
			p.stun(overchargeStun)
		}
		return
	}

	if p.Charge > 0 {
		power := min(float64(p.Charge)/FullCharge, 1)
		speed := minShotSpeed + (maxShotSpeed-minShotSpeed)*power
		m.release(i, DiscShot, p.Facing.Scale(speed))
		m.Disc.Deathrow = power == 1
	}
}

// release takes the disc from player i and sends it off.
func (m *Match) release(i int, state DiscState, vel Vec) {
	m.Players[i].Charge = 0
	m.Disc = Disc{
		Pos:     m.Disc.Pos,
		Vel:     vel,
		State:   state,
		Holder:  NoPlayer,
		thrower: i,
		recatch: recatchDelay,
	}
}

// passTarget picks the teammate closest to the direction player i faces,
// preferring the nearer one on a tie.
func (m *Match) passTarget(i int) int {
	from := &m.Players[i]
	best, bestCos, bestDist := NoPlayer, 0.0, 0.0
	for j := range m.Players {
		p := &m.Players[j]
		if j == i || p.Team != from.Team || p.Out || p.Stun > 0 {
			continue
		}
		to := p.Pos.Sub(from.Pos)
		dist := to.Len()
		cos := 1.0
		if dist > 0 {
			cos = to.dot(from.Facing) / dist
		}
		const eps = 1e-9
		if best == NoPlayer || cos > bestCos+eps || (cos > bestCos-eps && dist < bestDist) {
			best, bestCos, bestDist = j, cos, dist
		}
	}
	return best
}

// stepDisc moves a free disc along this tick's path and resolves what it meets
// first: a player or a hoop.
func (m *Match) stepDisc() {
	d := &m.Disc
	if d.State == DiscHeld {
		return
	}
	from := d.Pos
	to := from.Add(d.Vel)
	goalAt, scorer := m.goalCrossing(from, to)

	catcher, catchAt, catchDist := NoPlayer, math.Inf(1), 0.0
	for i := range m.Players {
		p := &m.Players[i]
		if p.Out || p.Stun > 0 || (i == d.thrower && d.recatch > 0) {
			continue
		}
		at, ok := firstTouch(from, to, p.Pos)
		if !ok || at > goalAt {
			continue
		}
		if d.Deathrow {
			p.stun(deathrowStun)
			continue
		}
		if !p.CanAct() {
			continue
		}
		dist := p.Pos.Sub(from).Len()
		if at < catchAt || (at == catchAt && dist < catchDist) {
			catcher, catchAt, catchDist = i, at, dist
		}
	}
	if d.recatch > 0 {
		d.recatch--
	}

	if catcher != NoPlayer {
		m.Players[catcher].Lunge = 0
		m.Players[catcher].stopAttack()
		*d = Disc{Pos: carriedPos(&m.Players[catcher]), State: DiscHeld, Holder: catcher, thrower: NoPlayer}
		return
	}

	d.Advance()
	if scorer != NoTeam {
		m.Score[scorer]++
		d.loosen(goalKeep)
	}
}

// Advance moves a free disc by one tick, ignoring players and hoops. Call it
// on a copy to predict where the disc is going.
func (d *Disc) Advance() {
	d.Pos = d.Pos.Add(d.Vel)
	if d.State == DiscLoose {
		d.Vel = d.Vel.Scale(looseDrag)
		if d.Vel.Len() < restSpeed {
			d.Vel = Vec{}
		}
	}
	d.bounce()
}

// NoTeam stands for neither team.
const NoTeam = -1

// goalCrossing reports where along the path a shot goes through a hoop, as a
// fraction, and which team scores. Without a goal it returns +Inf and NoTeam.
func (m *Match) goalCrossing(from, to Vec) (at float64, scorer int) {
	if m.Disc.State != DiscShot {
		return math.Inf(1), NoTeam
	}
	for i, hoop := range m.Hoops {
		var crossed bool
		if i == 0 {
			crossed = from.X > hoop.X && to.X <= hoop.X
		} else {
			crossed = from.X < hoop.X && to.X >= hoop.X
		}
		if !crossed {
			continue
		}
		at := (hoop.X - from.X) / (to.X - from.X)
		if math.Abs(from.lerp(to, at).Y-hoop.Y) <= HoopRadius {
			// Team 1 attacks the left hoop (0), team 0 the right hoop (1).
			return at, 1 - i
		}
	}
	return math.Inf(1), NoTeam
}

// loosen ends a pass or shot, keeping a fraction of its speed.
func (d *Disc) loosen(keep float64) {
	d.State = DiscLoose
	d.Deathrow = false
	d.Vel = d.Vel.Scale(keep)
}

func (d *Disc) bounce() {
	pos := clampDisc(d.Pos)
	if pos == d.Pos {
		return
	}
	if pos.X != d.Pos.X {
		d.Vel.X = -d.Vel.X
	}
	if pos.Y != d.Pos.Y {
		d.Vel.Y = -d.Vel.Y
	}
	d.Pos = pos
	d.loosen(bounceKeep)
}

// firstTouch reports how far along the path, as a fraction, the disc first
// comes within reach of a player at centre.
func firstTouch(from, to, centre Vec) (float64, bool) {
	rel := from.Sub(centre)
	c := rel.dot(rel) - reach*reach
	if c <= 0 {
		return 0, true
	}
	path := to.Sub(from)
	a, b := path.dot(path), rel.dot(path)
	disc := b*b - a*c
	if a == 0 || b >= 0 || disc < 0 {
		return 0, false
	}
	at := (-b - math.Sqrt(disc)) / a
	return at, at <= 1
}

func carriedPos(p *Player) Vec {
	return clampDisc(p.Pos.Add(p.Facing.Scale(reach)))
}

func clampDisc(p Vec) Vec {
	return Vec{
		clamp(p.X, DiscRadius, CourtWidth-DiscRadius),
		clamp(p.Y, DiscRadius, CourtHeight-DiscRadius),
	}
}
