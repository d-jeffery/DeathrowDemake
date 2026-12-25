package game

import (
	"math"

	"deathrowdemake/internal/sim"
)

// menuThreshold is how far a stick must be pushed to count as a direction.
const menuThreshold = 0.5

// menu lets the human choose both teams before a match: first their own, then
// the opponent.
type menu struct {
	// teams holds the index in sim.Teams of each side's choice.
	teams [2]int
	// side is the one being chosen.
	side int
	// heldX and heldY are the directions held on the previous tick.
	heldX, heldY int
	// ready is false until the first tick has recorded what was already held.
	ready bool
}

// newMenu opens the menu with the given teams selected.
func newMenu(home, away sim.Team) *menu {
	m := &menu{}
	for side, team := range [2]sim.Team{home, away} {
		for i, t := range sim.Teams {
			if t == team {
				m.teams[side] = i
			}
		}
	}
	return m
}

// team is the choice of the given side.
func (m *menu) team(side int) sim.Team { return sim.Teams[m.teams[side]] }

// update applies one tick of input and reports whether to start the match.
// Holding a direction moves only once.
func (m *menu) update(in buttons) bool {
	x, y := menuDir(in.play.Move)
	movedX, movedY := x, y
	if x == m.heldX || !m.ready {
		movedX = 0
	}
	if y == m.heldY || !m.ready {
		movedY = 0
	}
	m.heldX, m.heldY, m.ready = x, y, true

	if movedX != 0 {
		m.side = (movedX + 1) / 2
	}
	if movedY != 0 {
		n := len(sim.Teams)
		m.teams[m.side] = (m.teams[m.side] + movedY + n) % n
	}
	switch {
	case in.back:
		m.side = 0
	case (in.start || in.play.Pass) && m.side == 0:
		m.side = 1
	case in.start || in.play.Pass:
		return true
	}
	return false
}

// menuDir turns a movement into a single step along its longer axis.
func menuDir(v sim.Vec) (x, y int) {
	switch {
	case max(math.Abs(v.X), math.Abs(v.Y)) < menuThreshold:
		return 0, 0
	case math.Abs(v.X) > math.Abs(v.Y):
		return int(math.Copysign(1, v.X)), 0
	}
	return 0, int(math.Copysign(1, v.Y))
}
