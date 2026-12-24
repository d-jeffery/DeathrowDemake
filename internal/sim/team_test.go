package sim

import (
	"math"
	"testing"
)

func TestFindTeam(t *testing.T) {
	for _, want := range Teams {
		if got, err := FindTeam(want.Key()); err != nil || got != want {
			t.Errorf("FindTeam(%q) = %v, %v", want.Key(), got, err)
		}
	}
	if _, err := FindTeam("nobody"); err == nil {
		t.Error("unknown team was accepted")
	}
}

func TestSpeedAttribute(t *testing.T) {
	fast, slow := average, average
	fast.Speed, slow.Speed = 10, 1
	m := NewMatch(fast, slow)
	home, away := m.Players[1].Pos.X, m.Players[5].Pos.X
	in := make([]Input, 2*TeamSize)
	in[1].Move, in[5].Move = right, right
	m.Step(in)
	if got := (m.Players[1].Pos.X - home) * TicksPerSecond; math.Abs(got-130) > 1e-6 {
		t.Errorf("fast team runs at %v, want 130", got)
	}
	if got := (m.Players[5].Pos.X - away) * TicksPerSecond; math.Abs(got-112) > 1e-6 {
		t.Errorf("slow team runs at %v, want 112", got)
	}
}

// lungeAt has player 1 lunge right, with player 0 carrying the disc.
func lungeAt(m *Match, ticks int) {
	m.Step([]Input{{}, {Lunge: true, Move: right}})
	for range ticks - 1 {
		m.Step([]Input{{}, {Move: up}})
	}
}

func TestLungeKnocksDiscLoose(t *testing.T) {
	stun := func(strength int) int {
		m := setup(
			Player{Pos: Vec{300, 100}, Facing: right, Charge: 20},
			Player{Team: 1, Pos: Vec{265, 100}, Facing: up},
		)
		m.Teams[1].Strength = strength
		longest := 0
		m.Step([]Input{{Shoot: true}, {Lunge: true, Move: right}})
		for range lungeTicks - 1 {
			m.Step([]Input{{Shoot: true}})
			longest = max(longest, m.Players[0].Stun)
		}
		if m.Disc.Holder != NoPlayer || m.Disc.State != DiscLoose || m.Disc.Vel.X <= 0 {
			t.Errorf("disc = %+v, want loose and moving right", m.Disc)
		}
		if m.Players[0].Charge != 0 {
			t.Error("victim kept their charge")
		}
		if m.Players[1].Recover != 0 {
			t.Error("a successful lunge needed recovery")
		}
		return longest
	}
	weak, strong := stun(1), stun(10)
	if weak <= recatchDelay || strong <= weak {
		t.Errorf("stun = %d for strength 1, %d for strength 10", weak, strong)
	}
}

func TestMissedLunge(t *testing.T) {
	m := setup(
		Player{Pos: Vec{500, 300}, Facing: right},
		Player{Team: 1, Pos: Vec{200, 100}, Facing: up},
	)
	lungeAt(m, lungeTicks)
	p := &m.Players[1]
	want := 200 + lungeTicks*lungeSpeed*average.RunSpeed()
	if math.Abs(p.Pos.X-want) > 1e-6 || p.Pos.Y != 100 {
		t.Errorf("position = %v, want {%v 100}: a straight dash", p.Pos, want)
	}
	if p.CanAct() {
		t.Fatal("no recovery after a miss")
	}
	for range lungeRecovery {
		m.Step([]Input{{}, {Move: up}})
	}
	if p.Pos.Y != 100 || !p.CanAct() {
		t.Errorf("player = %+v, want recovered without having moved", *p)
	}
}

func TestLungeIgnoresOthers(t *testing.T) {
	m := setup(
		Player{Pos: Vec{230, 100}, Facing: right},
		Player{Team: 0, Pos: Vec{200, 100}, Facing: right},
	)
	lungeAt(m, lungeTicks)
	if m.Disc.Holder != 0 || m.Players[0].Stun != 0 {
		t.Error("lunge tackled a teammate")
	}

	m = setup(
		Player{Pos: Vec{500, 300}, Facing: right},
		Player{Team: 1, Pos: Vec{200, 100}, Facing: right},
		Player{Team: 0, Pos: Vec{230, 100}, Facing: right},
	)
	lungeAt(m, lungeTicks)
	if m.Players[2].Stun != 0 {
		t.Error("lunge stunned a player without the disc")
	}
}

func TestCarrierCannotLunge(t *testing.T) {
	m := setup(Player{Pos: Vec{300, 100}, Facing: right})
	steps(m, 1, Input{Lunge: true})
	if m.Players[0].Lunge != 0 {
		t.Error("carrier lunged")
	}
}
