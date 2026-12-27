package game

import (
	"testing"

	"deathrowdemake/internal/sim"
)

// newGame returns a game past its countdown in which only the listed players
// can act.
func newGame(active ...int) *Game {
	g := New(sim.Teams[0], sim.Teams[1], 1)
	g.match.Break = 0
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
	if g.match.Disc.State != sim.DiscPass || g.controls.people[0].player != 0 {
		t.Fatalf("state = %v, controlled = %d; want a pass, still controlling 0", g.match.Disc.State, g.controls.people[0].player)
	}
	for range 2 * sim.TicksPerSecond {
		g.step(sim.Input{})
		if g.match.Disc.Holder == 1 {
			break
		}
	}
	if g.match.Disc.Holder != 1 || g.controls.people[0].player != 1 {
		t.Errorf("holder = %d, controlled = %d; want 1 and 1", g.match.Disc.Holder, g.controls.people[0].player)
	}
}

func TestOpponentDoesNotTakeControl(t *testing.T) {
	g := newGame(0, sim.TeamSize)
	g.give(sim.TeamSize)
	g.step(sim.Input{})
	if g.controls.people[0].player != 0 {
		t.Errorf("controlled = %d, want 0", g.controls.people[0].player)
	}
}

func TestPassButtonSwitchesPlayer(t *testing.T) {
	g := newGame(0, 1, 2, 3)
	g.match.Disc.Pos = sim.Vec{X: 200, Y: 330} // nearest to 2, then 3
	g.step(sim.Input{Pass: true})
	if g.controls.people[0].player != 2 {
		t.Fatalf("controlled = %d, want 2", g.controls.people[0].player)
	}

	g = newGame(0, 1, 3)
	g.match.Disc.Pos = sim.Vec{X: 200, Y: 330}
	g.step(sim.Input{Pass: true})
	if g.controls.people[0].player != 3 {
		t.Errorf("controlled = %d, want 3 while 2 is stunned", g.controls.people[0].player)
	}

	g = newGame(0)
	g.step(sim.Input{Pass: true})
	if g.controls.people[0].player != 0 {
		t.Errorf("controlled = %d, want 0 with nobody to switch to", g.controls.people[0].player)
	}
}

func TestShootButtonAttacksOncePerPress(t *testing.T) {
	g := newGame(0)
	g.match.Disc.Pos = sim.Vec{X: 600, Y: 20}
	p := &g.match.Players[0]

	g.step(sim.Input{Shoot: true})
	if p.Attack != sim.Punch {
		t.Fatalf("attack = %v, want a punch on the press", p.Attack)
	}
	for range sim.TicksPerSecond {
		g.step(sim.Input{Shoot: true})
	}
	if p.Attack != sim.NoMove {
		t.Error("holding the button attacked again")
	}
}

func TestLungeButton(t *testing.T) {
	g := newGame(0)
	g.match.Disc.Pos = sim.Vec{X: 600, Y: 20}
	g.step(sim.Input{Lunge: true})
	if g.match.Players[0].Lunge == 0 {
		t.Error("no lunge")
	}
}

func TestKnockoutMovesControl(t *testing.T) {
	g := newGame(0, 2)
	g.match.Players[0].Out = true
	g.step(sim.Input{})
	if g.controls.people[0].player != 2 {
		t.Errorf("controlled = %d, want 2, who can act", g.controls.people[0].player)
	}

	g = newGame(0)
	g.match.Players[0].Out = true
	g.step(sim.Input{})
	if g.controls.people[0].player == 0 || g.controls.people[0].player >= sim.TeamSize {
		t.Errorf("controlled = %d, want a teammate even if stunned", g.controls.people[0].player)
	}
}

func TestRestart(t *testing.T) {
	g := newGame(0)
	g.match.Score = [2]int{3, 1}
	g.match.Over, g.match.Winner = true, 1
	if !g.over() {
		t.Fatal("finished match is not over")
	}
	teams := g.match.Teams
	g.restart()
	if g.over() || g.match.Round != 1 || g.match.Score != [2]int{} || g.match.Teams != teams || g.match.Players[0].Health != sim.MaxHealth {
		t.Error("restart did not begin a fresh match with the same teams")
	}
}

// Neither side may always go first between equally fast teams.
func TestCoinTossForTheDisc(t *testing.T) {
	g := New(sim.Teams[2], sim.Teams[2], 7)
	first := g.match.First
	if first == New(sim.Teams[2], sim.Teams[2], 8).match.First {
		t.Error("the seed does not decide who goes first")
	}
	g.restart()
	if g.match.First == first {
		t.Error("the same team goes first in the rematch")
	}
}

func TestLosingDiscWhileChargingDoesNotAttack(t *testing.T) {
	g := newGame(0)
	g.give(0)
	g.step(sim.Input{Shoot: true})
	g.match.Disc = sim.Disc{Pos: sim.Vec{X: 600, Y: 20}, Holder: sim.NoPlayer}
	g.step(sim.Input{Shoot: true})
	if g.match.Players[0].Attack != sim.NoMove {
		t.Error("still holding shoot from the charge started an attack")
	}
}

func TestExplosionStartsOneBlast(t *testing.T) {
	g := newGame()
	g.match.Explosions++
	for tick := range blastTicks {
		g.step(sim.Input{})
		if want := blastTicks - tick; g.blast.ticks != want {
			t.Fatalf("tick %d: %d ticks left, want %d", tick, g.blast.ticks, want)
		}
	}
	g.step(sim.Input{})
	if g.blast.ticks != 0 {
		t.Error("the blast did not end")
	}
}

func TestOverchargingStartsTheBlast(t *testing.T) {
	g := newGame(0)
	g.give(0)
	for range sim.Overcharge - 1 {
		g.step(sim.Input{Shoot: true})
	}
	if g.blast.ticks != 0 {
		t.Fatal("exploded before overcharging")
	}
	g.step(sim.Input{Shoot: true})
	if g.blast.ticks != blastTicks {
		t.Error("no blast after holding the shot too long")
	}
}

// TestHeldBlockDoesNotCarryOver holds block and a direction while control moves
// to another player, who must not roll until the button is pressed again.
func TestHeldBlockDoesNotCarryOver(t *testing.T) {
	held := sim.Input{Move: sim.Vec{Y: 1}, Block: true}
	pressed := held
	pressed.Pass = true
	for name, change := range map[string]func(g *Game){
		"switching":    func(g *Game) { g.step(pressed) },
		"gaining disc": func(g *Game) { g.give(1); g.step(held) },
		"knockout":     func(g *Game) { g.match.Players[0].Out = true; g.step(held) },
	} {
		g := newGame(0, 1)
		g.step(held)
		change(g)
		if g.controls.people[0].player != 1 {
			t.Fatalf("%s: control did not move", name)
		}
		p := &g.match.Players[1]
		for range 10 {
			g.step(held)
			if p.Roll > 0 || p.Blocking {
				t.Fatalf("%s: the new player used a button held from before", name)
			}
		}
		g.step(sim.Input{})
		g.step(held)
		if p.Roll == 0 {
			t.Errorf("%s: pressing again did not roll", name)
		}
	}
}
