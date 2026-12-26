package game

import (
	"math"

	"deathrowdemake/internal/sim"
)

// menuThreshold is how far a stick must be pushed to count as a direction.
const menuThreshold = 0.5

// menu lets people choose both teams before a match: first the home team, which
// the first person plays for, then the other. Everyone moves in the same menu.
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
	play := merge(in.play[0], in.play[1])
	x, y := menuDir(play.Move)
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
	case (in.start || play.Pass) && m.side == 0:
		m.side = 1
	case in.start || play.Pass:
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

// second is the person who can join in the menu, on a device of their own.
type second struct {
	device device
	team   int
}

func (s second) joined() bool { return s.device != noDevice }

// join returns what a press of the lunge button in the menu leads to. The first
// press joins against the first person, the next one with them, and the third
// leaves again.
func (s second) join(in buttons) second {
	switch {
	case in.join == noDevice:
		return s
	case !s.joined():
		if in.join == keyboard && in.gamepads == 0 {
			return s // nothing would be left for the first person
		}
		return second{device: in.join, team: 1}
	case in.join != s.device:
		return s
	case s.team == 1:
		s.team = 0
		return s
	}
	return second{}
}
