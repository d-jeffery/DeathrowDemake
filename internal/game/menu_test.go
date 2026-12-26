package game

import (
	"testing"

	"deathrowdemake/internal/sim"
)

var (
	pressUp    = buttons{play: [maxPeople]sim.Input{sim.Input{Move: sim.Vec{Y: -1}}}}
	pressDown  = buttons{play: [maxPeople]sim.Input{sim.Input{Move: sim.Vec{Y: 1}}}}
	pressLeft  = buttons{play: [maxPeople]sim.Input{sim.Input{Move: sim.Vec{X: -1}}}}
	pressRight = buttons{play: [maxPeople]sim.Input{sim.Input{Move: sim.Vec{X: 1}}}}
	pressStart = buttons{start: true}
	pressPass  = buttons{play: [maxPeople]sim.Input{sim.Input{Pass: true}}}
	pressBack  = buttons{back: true}
)

// tap feeds each input for one tick, releasing everything in between.
func tap(g *Game, inputs ...buttons) {
	for _, in := range inputs {
		g.update(buttons{})
		g.update(in)
	}
}

func openTestMenu() *Game { return NewMenu(sim.Teams[0], sim.Teams[2], 7) }

func TestMenuOpensOnGivenTeams(t *testing.T) {
	g := openTestMenu()
	if g.menu.team(0) != sim.Teams[0] || g.menu.team(1) != sim.Teams[2] || g.menu.side != 0 {
		t.Errorf("menu opened as %+v", g.menu)
	}
}

func TestMenuChoosesBothTeams(t *testing.T) {
	for name, confirm := range map[string]buttons{"start": pressStart, "pass": pressPass} {
		t.Run(name, func(t *testing.T) {
			g := openTestMenu()
			tap(g, pressDown, confirm)
			if g.menu == nil || g.menu.side != 1 {
				t.Fatal("confirming the first team did not go on to the second")
			}
			tap(g, pressDown, confirm)
			if g.menu != nil {
				t.Fatal("confirming the second team did not start the match")
			}
			if want := [2]sim.Team{sim.Teams[1], sim.Teams[3]}; g.match.Teams != want {
				t.Errorf("match between %v, want %v", g.match.Teams, want)
			}
			if g.seed != 7 {
				t.Errorf("seed %d, want 7", g.seed)
			}
		})
	}
}

func TestMenuWraps(t *testing.T) {
	g := openTestMenu()
	last := len(sim.Teams) - 1
	tap(g, pressUp)
	if g.menu.teams[0] != last {
		t.Errorf("up from the first team gives %d, want %d", g.menu.teams[0], last)
	}
	tap(g, pressDown)
	if g.menu.teams[0] != 0 {
		t.Errorf("down from the last team gives %d, want 0", g.menu.teams[0])
	}
}

func TestMenuChangesSide(t *testing.T) {
	g := openTestMenu()
	for _, step := range []struct {
		name string
		in   buttons
		side int
	}{
		{"left at the left", pressLeft, 0},
		{"right", pressRight, 1},
		{"right at the right", pressRight, 1},
		{"left", pressLeft, 0},
		{"right again", pressRight, 1},
		{"back", pressBack, 0},
		{"back at the start", pressBack, 0},
	} {
		tap(g, step.in)
		if g.menu.side != step.side {
			t.Errorf("%s: side %d, want %d", step.name, g.menu.side, step.side)
		}
	}
	if g.menu.teams != [2]int{0, 2} {
		t.Errorf("changing side changed the teams to %v", g.menu.teams)
	}
}

func TestMenuMovesOncePerPress(t *testing.T) {
	g := openTestMenu()
	g.update(buttons{})
	for range 30 {
		g.update(pressDown)
	}
	if g.menu.teams[0] != 1 {
		t.Errorf("holding down moved to %d, want 1", g.menu.teams[0])
	}
}

// A player may still be running when the match ends and the menu opens.
func TestMenuIgnoresWhatWasAlreadyHeld(t *testing.T) {
	g := openTestMenu()
	for range 5 {
		g.update(pressDown)
	}
	if g.menu.teams[0] != 0 {
		t.Errorf("a direction held from before moved to %d", g.menu.teams[0])
	}
	tap(g, pressDown)
	if g.menu.teams[0] != 1 {
		t.Error("the next press did not move")
	}
}

func TestMenuDir(t *testing.T) {
	for _, tt := range []struct {
		move sim.Vec
		x, y int
	}{
		{sim.Vec{}, 0, 0},
		{sim.Vec{X: 0.3, Y: 0.4}, 0, 0},
		{sim.Vec{X: 0.9, Y: 0.4}, 1, 0},
		{sim.Vec{X: -0.4, Y: -0.9}, 0, -1},
	} {
		if x, y := menuDir(tt.move); x != tt.x || y != tt.y {
			t.Errorf("menuDir(%v) = %d, %d, want %d, %d", tt.move, x, y, tt.x, tt.y)
		}
	}
}

// The button that starts the match also passes and switches player.
func TestStartingAMatchDoesNothingElse(t *testing.T) {
	g := openTestMenu()
	tap(g, pressPass, pressPass)
	if g.menu != nil {
		t.Fatal("the match did not start")
	}
	g.update(buttons{})
	if g.controls.people[0].player != 0 {
		t.Errorf("control moved to player %d", g.controls.people[0].player)
	}
}

func TestAfterTheMatch(t *testing.T) {
	finished := func() *Game {
		g := New(sim.Teams[1], sim.Teams[3], 7)
		g.match.Over = true
		return g
	}

	g := finished()
	g.update(pressPass)
	if g.menu != nil || !g.over() {
		t.Error("a play button left the result")
	}
	g.update(pressStart)
	if g.menu != nil || g.over() || g.match.Teams != [2]sim.Team{sim.Teams[1], sim.Teams[3]} {
		t.Error("start did not begin a rematch")
	}

	g = finished()
	g.update(pressBack)
	if g.menu == nil {
		t.Fatal("back did not open the menu")
	}
	if g.menu.teams != [2]int{1, 3} {
		t.Errorf("menu shows teams %v, want the ones that just played", g.menu.teams)
	}
	if g.seed == 7 {
		t.Error("the next match would replay the last one")
	}
}

func TestBackDoesNotLeaveAMatch(t *testing.T) {
	g := newGame(0)
	g.update(pressBack)
	if g.menu != nil {
		t.Error("back left a match in progress")
	}
}

// Text wider than the screen would be cut off.
func TestMenuTextFits(t *testing.T) {
	m := sim.NewMatch(sim.Teams[0], sim.Teams[1])
	m.Over = true
	_, after := announcement(m)
	for _, text := range []string{(&menu{side: 0}).help(), (&menu{side: 1}).help(), after} {
		if w := glyphWidth * (len(text) + 3); w > ScreenWidth {
			t.Errorf("%q is %d pixels wide", text, w)
		}
	}
}
