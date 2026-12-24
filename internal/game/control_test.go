package game

import (
	"testing"

	"deathrowdemake/internal/sim"
)

func TestControlFollowsPass(t *testing.T) {
	g := New()
	for range sim.TicksPerSecond {
		g.step(sim.Input{Move: sim.Vec{X: 1}})
	}
	if g.match.Disc.Holder != 0 {
		t.Fatalf("holder = %d, want 0", g.match.Disc.Holder)
	}
	// Turn up and left, toward teammate 1.
	g.step(sim.Input{Move: sim.Vec{X: -1, Y: -1}})
	g.step(sim.Input{Pass: true})
	if g.controls.player != 0 {
		t.Error("control moved before the pass was caught")
	}
	for range 2 * sim.TicksPerSecond {
		g.step(sim.Input{})
	}
	if g.match.Disc.Holder != 1 || g.controls.player != 1 {
		t.Errorf("holder = %d, controlled = %d; want 1 and 1", g.match.Disc.Holder, g.controls.player)
	}
}

func TestOpponentGivesUpDisc(t *testing.T) {
	g := New()
	const opponent = sim.TeamSize
	g.match.Disc.Pos = g.match.Players[opponent].Pos
	g.step(sim.Input{})
	if g.match.Disc.Holder != opponent {
		t.Fatalf("holder = %d, want %d", g.match.Disc.Holder, opponent)
	}
	if g.controls.player != 0 {
		t.Error("control moved to an opponent")
	}
	for range standInHold {
		g.step(sim.Input{})
	}
	if g.match.Disc.Holder != opponent {
		t.Fatal("opponent released the disc early")
	}
	g.step(sim.Input{})
	if g.match.Disc.State != sim.DiscShot {
		t.Errorf("state = %v, want a shot", g.match.Disc.State)
	}
}
