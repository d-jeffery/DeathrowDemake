package game

import (
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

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
		for button, press := range map[string]buttons{
			"start":                pressStart,
			"back":                 pressBack,
			"gamepad disconnected": {lostGamepad: true},
		} {
			before := g.snapshot()
			g.update(press)
			if !g.paused || g.menu != nil || g.lostGamepad != press.lostGamepad {
				t.Fatalf("%s: wrong pause state after %s", name, button)
			}
			for range 100 {
				tap(g, buttons{play: [maxPeople]sim.Input{{Move: sim.Vec{Y: 1}, Pass: true, Shoot: true}}})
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
	tap(g, pressStart, buttons{play: [maxPeople]sim.Input{{Pass: true, Shoot: true}}})
	resume := held
	resume.start, resume.play[0].Lunge = true, true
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
	g.second = firstGamepad
	tap(g, pressBack, pressBack)
	if g.menu == nil || g.paused {
		t.Fatal("back did not open the menu")
	}
	if g.menu.teams != [2]int{1, 3} || g.second != firstGamepad {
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

func TestFirstPersonsGamepad(t *testing.T) {
	g := playing()
	keys := reading{device: keyboard, in: sim.Input{Shoot: true}}
	pad := reading{device: gamepad(0)}
	spare := reading{device: gamepad(1), in: sim.Input{Pass: true}}
	g.update(assign([]reading{keys, pad, spare}, noDevice))
	if g.firstPad != noDevice {
		t.Error("using the keyboard or a spare gamepad counted as using the first gamepad")
	}
	pad.in.Move.X = 1
	g.update(assign([]reading{pad}, noDevice))
	pad.in.Move.X = 0
	g.update(assign([]reading{pad}, noDevice))
	if g.firstPad != pad.device {
		t.Error("forgot the gamepad as soon as the stick was let go")
	}
	g.update(assign([]reading{{device: spare.device}}, noDevice))
	if g.firstPad != noDevice {
		t.Error("an unused replacement counted as playing")
	}

	g = newGameForTwo()
	g.second = spare.device
	g.update(assign([]reading{pad, spare}, g.second))
	if g.firstPad != noDevice {
		t.Error("the second person's input counted as the first person's")
	}
	g = newGameForTwo()
	g.update(assign([]reading{keys, pad}, g.second))
	if g.firstPad != pad.device {
		t.Error("the second person has the keyboard, so the first needs the gamepad")
	}
}

func TestGamepadLostWhilePaused(t *testing.T) {
	for name, pause := range map[string]buttons{
		"manual":     {focused: true, back: true},
		"focus loss": {},
	} {
		t.Run(name, func(t *testing.T) {
			g := playing()
			g.update(buttons{focused: true})
			g.update(pause)
			if !g.paused || g.lostGamepad {
				t.Fatal("expected an ordinary pause")
			}
			clock := g.match.Clock
			g.update(buttons{focused: pause.focused, lostGamepad: true})
			if !g.paused || !g.lostGamepad {
				t.Fatal("the pause did not report the disconnection")
			}
			for range 3 {
				g.update(buttons{focused: true})
			}
			if !g.paused || !g.lostGamepad || g.match.Clock != clock {
				t.Fatal("the pause or its reason did not last")
			}
			g.update(buttons{focused: true, start: true})
			if g.paused || g.lostGamepad || g.match.Clock != clock {
				t.Fatal("resume should clear the pause and its reason without stepping")
			}
			g.update(buttons{focused: true})
			if g.match.Clock != clock-1 {
				t.Error("play did not resume on the next tick")
			}
		})
	}
}

func TestGamepadLostOnResume(t *testing.T) {
	g := playing()
	g.update(pressBack)
	g.update(buttons{start: true, lostGamepad: true})
	if g.paused || g.lostGamepad {
		t.Error("start should resume even if a gamepad disconnects on the same tick")
	}
}

// TestStartWithoutAGamepad starts matches from the menu and after another match,
// with some of the devices that people joined on.
func TestStartWithoutAGamepad(t *testing.T) {
	const pad1, pad2, new2 = firstGamepad, firstGamepad + 1, firstGamepad + 5
	for _, tt := range []struct {
		name string
		// second is the device the second person joined on.
		second device
		// connected lists the gamepads there are, and added those that have
		// just been connected.
		connected, added []device
		paused           bool
	}{
		{"second's gone", pad2, []device{pad1}, nil, true},
		{"second's gone, first on the keyboard", pad2, nil, nil, true},
		{"first's gone, second on the keyboard", keyboard, nil, nil, true},
		{"second's back", pad2, []device{pad1, pad2}, []device{pad2}, false},
		{"second's back with another number", pad2, []device{pad1, new2}, []device{new2}, false},
		{"gamepad each", pad2, []device{pad1, pad2}, nil, false},
		{"second on the keyboard", keyboard, []device{pad1}, nil, false},
		{"one person on the keyboard", noDevice, nil, nil, false},
		{"one person with a gamepad", noDevice, []device{pad1}, nil, false},
	} {
		// tick updates the game with these devices. Start is on the keyboard.
		tick := func(g *Game, start bool, added []device) {
			readings := []reading{{device: keyboard, start: start}}
			for _, d := range tt.connected {
				readings = append(readings, reading{device: d})
			}
			var ids []ebiten.GamepadID
			for _, d := range added {
				ids = append(ids, ebiten.GamepadID(d-firstGamepad))
			}
			g.update(g.sample(readings, ids, func(ebiten.GamepadID) bool { return false }))
		}

		menu := openTestMenu()
		menu.menu.side = 1
		rematch := playing()
		rematch.match.Over = true
		for from, g := range map[string]*Game{"menu": menu, "rematch": rematch} {
			g.second = tt.second
			tick(g, false, tt.added)
			tick(g, true, nil)
			if g.match == nil || g.over() {
				t.Fatalf("%s, %s: no new match", tt.name, from)
			}
			if g.paused != tt.paused || g.lostGamepad != tt.paused {
				t.Errorf("%s, %s: paused %v, gamepad lost %v; want %v", tt.name, from, g.paused, g.lostGamepad, tt.paused)
			}
			if !tt.paused {
				continue
			}
			countdown := g.match.Break
			tick(g, false, nil)
			if g.match.Break != countdown {
				t.Errorf("%s, %s: the countdown runs during the pause", tt.name, from)
			}
			tick(g, true, nil)
			tick(g, false, nil)
			if g.paused || g.match.Break != countdown-1 {
				t.Errorf("%s, %s: start did not begin the countdown", tt.name, from)
			}
		}
	}
}
