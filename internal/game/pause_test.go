package game

import (
	"reflect"
	"testing"

	"deathrowdemake/internal/sim"
)

// snapshot copies everything that moves during a match.
func (g *Game) snapshot() Game {
	s := *g
	m := *g.match
	m.Players = append([]sim.Player(nil), m.Players...)
	s.match = &m
	s.controls = controls{}
	return s
}

// playing returns a match in progress, with something of everything going on.
func playing() *Game {
	g := New(sim.Teams[1], sim.Teams[3], 7)
	g.match.Break = 0
	for range 90 {
		g.step(sim.Input{Move: sim.Vec{X: 1}})
	}
	g.blast.ticks, g.flashes[2].ticks = 9, 3
	return g
}

func TestPauseStopsEverything(t *testing.T) {
	countdown := New(sim.Teams[1], sim.Teams[3], 7)
	for name, g := range map[string]*Game{"play": playing(), "countdown": countdown} {
		for button, press := range map[string]buttons{"start": pressStart, "back": pressBack} {
			before := g.snapshot()
			g.update(press)
			if !g.paused || g.menu != nil {
				t.Fatalf("%s: %s did not pause", name, button)
			}
			for range 100 {
				tap(g, buttons{play: [maxPeople]sim.Input{{Move: sim.Vec{Y: 1}, Pass: true, Lunge: true, Shoot: true}}})
			}
			g.update(pressStart)
			if g.paused {
				t.Fatalf("%s: start did not resume", name)
			}
			if after := g.snapshot(); !reflect.DeepEqual(before, after) {
				t.Errorf("%s: something changed while paused with %s", name, button)
			}
			clock, pause := g.match.Clock, g.match.Break
			g.update(buttons{})
			if g.match.Clock == clock && g.match.Break == pause {
				t.Errorf("%s: time stands still after resuming", name)
			}
		}
	}
}

func TestPressesWhilePausedDoNothingLater(t *testing.T) {
	g := newGame(0, 1)
	g.match.Disc.Pos = sim.Vec{X: 600, Y: 20}
	held := buttons{play: [maxPeople]sim.Input{{Shoot: true}}}
	tap(g, pressStart, buttons{play: [maxPeople]sim.Input{{Pass: true, Lunge: true, Shoot: true}}})
	resume := held
	resume.start = true
	g.update(resume)
	g.update(held)
	p := &g.match.Players[0]
	if g.paused || g.controls.people[0].player != 0 || p.Lunge != 0 || p.Attack != sim.NoMove {
		t.Errorf("after resuming: paused %v, controlling %d, lunge %d, attack %v; want none of it", g.paused, g.controls.people[0].player, p.Lunge, p.Attack)
	}
	g.update(buttons{})
	g.update(held)
	if p.Attack != sim.Punch {
		t.Error("the next press did not attack")
	}
}

func TestPauseKeepsTheCharge(t *testing.T) {
	held := buttons{play: [maxPeople]sim.Input{{Shoot: true}}}
	charging := func() (*Game, int) {
		g := newGame(0)
		g.give(0)
		for range 20 {
			g.update(held)
		}
		charge := g.match.Players[0].Charge
		if charge == 0 {
			t.Fatal("not charging")
		}
		g.update(pressBack)
		for range 50 {
			g.update(buttons{})
		}
		if g.match.Players[0].Charge != charge {
			t.Fatalf("charge went from %d to %d while paused", charge, g.match.Players[0].Charge)
		}
		return g, charge
	}

	g, _ := charging()
	g.update(pressStart)
	g.update(buttons{})
	if g.match.Disc.State != sim.DiscShot {
		t.Error("the shot did not fire after letting go")
	}

	g, charge := charging()
	g.update(held)
	resume := held
	resume.start = true
	g.update(resume)
	g.update(held)
	if got := g.match.Players[0].Charge; got != charge+1 {
		t.Errorf("charge = %d after resuming with shoot held, want %d", got, charge+1)
	}
}

func TestLeavingFromThePause(t *testing.T) {
	g := playing()
	g.second = second{device: firstGamepad, team: 1}
	tap(g, pressBack, pressBack)
	if g.menu == nil || g.paused {
		t.Fatal("back did not open the menu")
	}
	if g.menu.teams != [2]int{1, 3} || !g.second.joined() {
		t.Error("the menu forgot the teams or the second person")
	}
	if g.seed == 7 {
		t.Error("the next match would replay this one")
	}
	tap(g, pressStart, pressStart)
	if g.menu != nil || g.paused {
		t.Error("the next match did not start, or started paused")
	}
}

func TestLosingFocusPauses(t *testing.T) {
	focused := buttons{focused: true}
	g := playing()
	g.update(buttons{})
	if g.paused {
		t.Fatal("paused without having had the focus")
	}
	g.update(focused)
	g.update(buttons{})
	if !g.paused {
		t.Fatal("losing the focus did not pause")
	}
	g.update(pressStart) // such as with a gamepad
	for range 5 {
		g.update(buttons{})
	}
	if g.paused {
		t.Error("paused again without the focus changing")
	}

	g = playing()
	g.match.Over = true
	g.update(focused)
	g.update(buttons{})
	if g.paused {
		t.Error("paused after the match")
	}
	g = openTestMenu()
	g.update(focused)
	g.update(buttons{})
	if g.paused {
		t.Error("paused in the menu")
	}
}

func TestBlockAndPause(t *testing.T) {
	block := sim.Input{Block: true}
	resume := func(during sim.Input) buttons {
		return buttons{start: true, play: [maxPeople]sim.Input{during}}
	}
	held := buttons{play: [maxPeople]sim.Input{block}}

	g := newGame(0)
	tap(g, pressStart)
	g.update(resume(block))
	g.update(held)
	if g.paused || g.match.Players[0].Blocking {
		t.Error("a press while paused blocked after resuming")
	}
	tap(g, held)
	if !g.match.Players[0].Blocking {
		t.Error("the next press did not block")
	}

	g.update(resume(block)) // pauses
	g.update(held)
	g.update(resume(block))
	g.update(held)
	if g.paused || !g.match.Players[0].Blocking {
		t.Error("a block held all through the pause ended")
	}
}
