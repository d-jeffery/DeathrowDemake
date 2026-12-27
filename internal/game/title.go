package game

import "deathrowdemake/internal/sim"

// title is the first screen. It leads to the others.
type title struct {
	// teams are the ones to select in the menu.
	teams [2]sim.Team
	// entry is the chosen one of titleEntries.
	entry int
	steps steps
}

// titleResult is what a tick at the title leads to.
type titleResult int

const (
	titleStay titleResult = iota
	titlePlay
	titleHelp
)

var titleEntries = []struct {
	name   string
	result titleResult
}{
	{"Play", titlePlay},
	{"Help", titleHelp},
}

// update applies one tick of input.
func (t *title) update(in buttons) titleResult {
	_, y := t.steps.next(in)
	n := len(titleEntries)
	t.entry = (t.entry + y + n) % n
	if in.confirm() {
		return titleEntries[t.entry].result
	}
	return titleStay
}
