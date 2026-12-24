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
	playerSpeed = 120.0 / TicksPerSecond
	// chargingSpeed scales the carrier's movement while charging a shot.
	chargingSpeed = 0.5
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
}

// Match is the complete state of a match.
type Match struct {
	// Players holds team 0, then team 1.
	Players []Player
	Disc    Disc
	// Hoops holds the left hoop, then the right hoop.
	Hoops [2]Vec
	// Score is indexed by team.
	Score [2]int
}

// formation is team 0's starting positions. Team 1 mirrors it.
var formation = [TeamSize]Vec{{260, 180}, {190, 80}, {190, 280}, {90, 180}}

func NewMatch() *Match {
	m := &Match{
		Disc: Disc{Pos: Vec{CourtWidth / 2, CourtHeight / 2}, Holder: NoPlayer, thrower: NoPlayer},
		Hoops: [2]Vec{
			{HoopInset, CourtHeight / 2},
			{CourtWidth - HoopInset, CourtHeight / 2},
		},
	}
	for _, p := range formation {
		m.Players = append(m.Players, Player{Team: 0, Pos: p, Facing: Vec{1, 0}})
	}
	for _, p := range formation {
		m.Players = append(m.Players, Player{Team: 1, Pos: Vec{CourtWidth - p.X, p.Y}, Facing: Vec{-1, 0}})
	}
	return m
}

// Step advances the match by one tick. inputs[i] drives Players[i]; players
// without an input stand still.
func (m *Match) Step(inputs []Input) {
	for i := range m.Players {
		var in Input
		if i < len(inputs) {
			in = inputs[i]
		}
		p := &m.Players[i]
		if p.Stun > 0 {
			p.Stun--
			continue
		}
		carrying := m.Disc.Holder == i
		if carrying && in.Shoot {
			in.Move = limit(in.Move).Scale(chargingSpeed)
		}
		p.move(in.Move)
		if carrying {
			m.carry(i, in)
		}
	}
	m.stepDisc()
}

func (p *Player) move(dir Vec) {
	dir = limit(dir)
	if l := dir.Len(); l > 0 {
		p.Facing = dir.Scale(1 / l)
	}
	p.Pos.X = clamp(p.Pos.X+dir.X*playerSpeed, PlayerRadius, CourtWidth-PlayerRadius)
	p.Pos.Y = clamp(p.Pos.Y+dir.Y*playerSpeed, PlayerRadius, CourtHeight-PlayerRadius)
}

func (p *Player) stun(ticks int) {
	p.Stun = ticks
	p.Charge = 0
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
