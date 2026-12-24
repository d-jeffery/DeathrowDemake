package game

import (
	"testing"

	"deathrowdemake/internal/sim"
)

// newGame returns a game in which only the listed players can act.
func newGame(active ...int) *Game {
	g := New(sim.Teams[0], sim.Teams[1], 1)
	for i := range g.match.Players {
		g.match.Players[i].Stun = 1 << 30
	}
	for _, i := range active {
		g.match.Players[i].Stun = 0
	}
	return g
}

func (g *Game) give(i int) {
	g.match.Disc = sim.Disc{Pos: g.match.Players[i].Pos, State: sim.DiscHeld, Holder: i}
}

func TestControlFollowsPass(t *testing.T) {
	g := newGame(0, 1)
	g.give(0)
	g.step(sim.Input{Pass: true})
	if g.match.Disc.State != sim.DiscPass || g.controls.player != 0 {
		t.Fatalf("state = %v, controlled = %d; want a pass, still controlling 0", g.match.Disc.State, g.controls.player)
	}
	for range 2 * sim.TicksPerSecond {
		g.step(sim.Input{})
		if g.match.Disc.Holder == 1 {
			break
		}
	}
	if g.match.Disc.Holder != 1 || g.controls.player != 1 {
		t.Errorf("holder = %d, controlled = %d; want 1 and 1", g.match.Disc.Holder, g.controls.player)
	}
}

func TestOpponentDoesNotTakeControl(t *testing.T) {
	g := newGame(0, sim.TeamSize)
	g.give(sim.TeamSize)
	g.step(sim.Input{})
	if g.controls.player != 0 {
		t.Errorf("controlled = %d, want 0", g.controls.player)
	}
}

func TestPassButtonSwitchesPlayer(t *testing.T) {
	g := newGame(0, 1, 2, 3)
	g.match.Disc.Pos = sim.Vec{X: 200, Y: 330} // nearest to 2, then 3
	g.step(sim.Input{Pass: true})
	if g.controls.player != 2 {
		t.Fatalf("controlled = %d, want 2", g.controls.player)
	}

	g = newGame(0, 1, 3)
	g.match.Disc.Pos = sim.Vec{X: 200, Y: 330}
	g.step(sim.Input{Pass: true})
	if g.controls.player != 3 {
		t.Errorf("controlled = %d, want 3 while 2 is stunned", g.controls.player)
	}

	g = newGame(0)
	g.step(sim.Input{Pass: true})
	if g.controls.player != 0 {
		t.Errorf("controlled = %d, want 0 with nobody to switch to", g.controls.player)
	}
}

func TestShootButtonLungesOncePerPress(t *testing.T) {
	g := newGame(0)
	g.match.Disc.Pos = sim.Vec{X: 600, Y: 20}
	p := &g.match.Players[0]

	g.step(sim.Input{Shoot: true})
	if p.Lunge == 0 {
		t.Fatal("no lunge on the press")
	}
	for range 2 * sim.TicksPerSecond {
		g.step(sim.Input{Shoot: true})
	}
	if p.Lunge != 0 || !p.CanAct() {
		t.Error("holding the button lunged again")
	}
}

func TestLosingDiscWhileChargingDoesNotLunge(t *testing.T) {
	g := newGame(0)
	g.give(0)
	g.step(sim.Input{Shoot: true})
	g.match.Disc = sim.Disc{Pos: sim.Vec{X: 600, Y: 20}, Holder: sim.NoPlayer}
	g.step(sim.Input{Shoot: true})
	if g.match.Players[0].Lunge != 0 {
		t.Error("still holding shoot from the charge started a lunge")
	}
}
