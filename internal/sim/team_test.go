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
	m := started(fast, slow)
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

func TestLungeMisses(t *testing.T) {
	for name, victim := range map[string]Player{
		"knocked out":      {Out: true},
		"protected":        {guard: 100},
		"tackled just now": {tackled: 100},
	} {
		m := ring(attacker(), rival(20))
		victim.Team, victim.Pos, victim.HitBy = 1, m.Players[1].Pos, NoPlayer
		if !victim.Out {
			victim.Health = MaxHealth
		}
		m.Players[1] = victim
		m.Players = append(m.Players, Player{Team: 1, Pos: Vec{600, 300}, Health: MaxHealth, HitBy: NoPlayer})
		for range lungeTicks {
			m.Step([]Input{{Lunge: true, Move: right}})
		}
		if m.Players[1].Stun != 0 || m.Players[0].Recover == 0 {
			t.Errorf("%s: stun %d, recovery %d; want a miss", name, m.Players[1].Stun, m.Players[0].Recover)
		}
	}
}

func TestLungeSparesTeammates(t *testing.T) {
	m := setup(
		Player{Pos: Vec{230, 100}, Facing: right},
		Player{Team: 0, Pos: Vec{200, 100}, Facing: right},
	)
	lungeAt(m, lungeTicks)
	if m.Disc.Holder != 0 || m.Players[0].Stun != 0 {
		t.Error("lunge tackled a teammate")
	}
}

func TestLungeKnocksDownPlayersWithoutTheDisc(t *testing.T) {
	stun := func(strength int) int {
		m := ring(attacker(), rival(35))
		m.Teams[0].Strength = strength
		for range lungeTicks {
			m.Step([]Input{{Lunge: true, Move: right}})
			if p := m.Players[1]; p.Stun > 0 {
				if m.Players[0].Recover != 0 || p.Health != MaxHealth {
					t.Errorf("recovery %d, victim's health %v; want a hit without damage", m.Players[0].Recover, p.Health)
				}
				return p.Stun
			}
		}
		return 0
	}
	if weak, strong := stun(1), stun(10); weak == 0 || strong <= weak {
		t.Errorf("stun = %d for strength 1, %d for strength 10", weak, strong)
	}
}

func TestLungePrefersTheCarrier(t *testing.T) {
	for carrier := 1; carrier <= 2; carrier++ {
		// The carrier is the further one, but within reach at the same time.
		m := ring(attacker(), Player{Team: 1, Pos: Vec{318, 92}}, Player{Team: 1, Pos: Vec{318, 92}})
		m.Players[carrier].Pos = Vec{318, 109}
		m.Disc = Disc{State: DiscHeld, Holder: carrier, Pos: carriedPos(&m.Players[carrier])}
		m.Step([]Input{{Lunge: true, Move: right}})
		if m.Players[carrier].Stun == 0 || m.Players[3-carrier].Stun != 0 {
			t.Errorf("carrier %d: stun %d, the other %d; want only the carrier down", carrier, m.Players[carrier].Stun, m.Players[3-carrier].Stun)
		}
	}
}

func TestLungingAtEachOther(t *testing.T) {
	m := ring(attacker(), rival(40))
	in := []Input{{Lunge: true, Move: right}, {Lunge: true, Move: left}}
	for range lungeTicks {
		m.Step(in)
	}
	if a, b := m.Players[0].Stun, m.Players[1].Stun; a == 0 || a != b {
		t.Errorf("stun %d and %d, want both down for as long", a, b)
	}
}

// Whoever has been tackled must get up and have time to leave, even with
// someone next to them who keeps lunging.
func TestLungesDoNotHoldAnyoneDown(t *testing.T) {
	for _, carrying := range []bool{false, true} {
		m := ring(attacker(), rival(20))
		m.Teams[0].Strength = 10
		if carrying {
			m.Disc = Disc{State: DiscHeld, Holder: 1, Pos: carriedPos(&m.Players[1])}
		}
		down, free := 0, 0
		for range 300 {
			// Back to where they were, with the disc far away.
			m.Players[0].Pos, m.Players[1].Pos = Vec{300, 100}, Vec{320, 100}
			if down > 0 {
				m.Disc = Disc{Pos: Vec{600, 340}, Holder: NoPlayer, thrower: NoPlayer}
			}
			m.Step([]Input{{Lunge: true, Move: right}})
			if m.Players[1].Stun > 0 {
				if free > 0 {
					break
				}
				down++
			} else if down > 0 {
				free++
			}
		}
		if down != m.Teams[0].tackleStun() {
			t.Errorf("carrying %v: down for %d ticks, want %d", carrying, down, m.Teams[0].tackleStun())
		}
		if free < guardTicks || free > guardTicks+lungeTicks+lungeRecovery {
			t.Errorf("carrying %v: free for %d ticks after getting up", carrying, free)
		}
	}
}

// A tackled carrier can be hit while down, but nobody else can.
func TestPunchingATackledPlayer(t *testing.T) {
	for _, carrying := range []bool{false, true} {
		m := ring(attacker(), rival(20))
		if carrying {
			m.Disc = Disc{State: DiscHeld, Holder: 1, Pos: carriedPos(&m.Players[1])}
		}
		m.Step([]Input{{Lunge: true, Move: right}})
		if m.Players[1].Stun == 0 {
			t.Fatal("not tackled")
		}
		m.Disc = Disc{Pos: Vec{600, 340}, Holder: NoPlayer, thrower: NoPlayer}
		press(m, moves[Punch].total)
		if hit := m.Players[1].Health < MaxHealth; hit != carrying {
			t.Errorf("carrying %v: hit while down is %v", carrying, hit)
		}
	}
}

// Knocking down someone who is down for longer must not help them up.
func TestLungeNeverShortensAStun(t *testing.T) {
	m := ring(attacker(), rival(20))
	m.Players[1].Stun = deathrowStun
	m.Step([]Input{{Lunge: true, Move: right}})
	if got := m.Players[1].Stun; got < deathrowStun-1 {
		t.Errorf("stun = %d, want %d", got, deathrowStun-1)
	}
}

func TestCarrierCannotLunge(t *testing.T) {
	m := setup(Player{Pos: Vec{300, 100}, Facing: right})
	steps(m, 1, Input{Lunge: true})
	if m.Players[0].Lunge != 0 {
		t.Error("carrier lunged")
	}
}
