package sim

import (
	"math"
	"testing"
)

var block = Input{Block: true}

// strikeAt has player 0 land the given move on player 1, who gives the input.
// The disc is with player 1 if carrying is set.
func strikeAt(victim Player, move Move, in Input, carrying bool) *Match {
	m := ring(attacker(), victim)
	if carrying {
		m.Disc = Disc{State: DiscHeld, Holder: 1, Pos: carriedPos(&m.Players[1])}
	}
	if move == Kick {
		m.Players[0].combo, m.Players[0].comboPause = 2, comboPause
	}
	for range moves[move].windUp {
		m.Step([]Input{{Attack: true}, in})
	}
	return m
}

func TestBlock(t *testing.T) {
	front := rival(20)
	behind := front
	behind.Facing = right
	tests := []struct {
		name     string
		move     Move
		carrying bool
		damage   int
		stun     int
	}{
		{"punch", Punch, false, 0, 0},
		{"punch on a carrier", Punch, true, 0, 0},
		{"kick", Kick, false, 4, breakStun},
		{"kick on a carrier", Kick, true, 4, breakStun},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, v := range []Player{front, behind} { // a new block turns
				m := strikeAt(v, tt.move, block, tt.carrying)
				p := m.Players[1]
				if p.Facing != left {
					t.Errorf("facing %v, want toward the attacker", p.Facing)
				}
				if got := MaxHealth - p.Health; got != tt.damage || p.Stun != tt.stun {
					t.Errorf("damage %d, stun %d; want %d and %d", got, p.Stun, tt.damage, tt.stun)
				}
				if want := tt.carrying && tt.move != Kick; (m.Disc.Holder == 1) != want {
					t.Errorf("still carrying: %v, want %v", !want, want)
				}
			}
		})
	}
}

func TestBlockCoversOnlyTheFront(t *testing.T) {
	// The block turns to player 0, and player 2 then comes up from behind.
	m := ring(attacker(), rival(30), Player{Pos: Vec{500, 100}, Facing: left})
	m.Step([]Input{{}, block})
	m.Players[2].Pos.X = 350
	for range moves[Punch].windUp {
		m.Step([]Input{{}, block, {Attack: true}})
	}
	if p := m.Players[1]; p.Health == MaxHealth || p.Stun == 0 || p.Facing != left {
		t.Errorf("health %d, stun %d, facing %v; want a hit from behind, without turning again", p.Health, p.Stun, p.Facing)
	}
}

func TestBlockedPunchLeavesAttackerOpen(t *testing.T) {
	m := strikeAt(rival(20), Punch, block, false)
	a := &m.Players[0]
	if a.Recover != blockedRecovery || a.Attack != NoMove {
		t.Fatalf("attacker = %+v, want recovering", *a)
	}
	for a.Recover > 0 {
		m.Step([]Input{{Attack: true}, block})
	}
	if m.Players[1].Health != MaxHealth {
		t.Error("attacked while recovering")
	}
	// Someone who keeps attacking still gets to the kick.
	for range 2 * (blockedRecovery + 32) {
		m.Step([]Input{{Attack: true}, block})
	}
	if m.Players[1].Health == MaxHealth {
		t.Error("holding a block stopped a whole combo")
	}
}

func TestBlockStopsLunge(t *testing.T) {
	for _, holder := range []int{1, NoPlayer} {
		m := ring(attacker(), rival(40))
		if holder == 1 {
			m.Disc = Disc{State: DiscHeld, Holder: 1, Pos: carriedPos(&m.Players[1])}
		}
		for range lungeTicks {
			m.Step([]Input{{Lunge: true, Move: right}, block})
		}
		if m.Disc.Holder != holder || m.Players[1].Stun != 0 || m.Players[0].Recover == 0 {
			t.Errorf("holder %d, stun %d, recovery %d; want the lunge stopped", m.Disc.Holder, m.Players[1].Stun, m.Players[0].Recover)
		}
	}
}

func TestDeathrowGoesThroughBlockAndPastRoll(t *testing.T) {
	for _, rolling := range []bool{false, true} {
		m := setup(
			Player{Pos: Vec{400, 180}, Facing: right},
			Player{Team: 1, Pos: Vec{480, 180}, Facing: left},
		)
		shoot(m, FullCharge)
		if rolling {
			m.Players[1].Roll = rollTicks
			m.Players[1].Facing = left
		}
		for range rollTicks - 1 {
			m.Step([]Input{{}, block})
		}
		p := m.Players[1]
		if hit := p.Stun > 0 && p.Health < MaxHealth; hit == rolling || (m.Explosions == 1) == rolling {
			t.Errorf("rolling %v: hit %v, %d explosions", rolling, hit, m.Explosions)
		}
	}
}

func TestRoll(t *testing.T) {
	m := ring(attacker())
	in := Input{Move: up, Block: true}
	p := &m.Players[0]
	start := p.Pos
	steps(m, 1, in)
	if p.Roll == 0 || p.Facing != up {
		t.Fatalf("player = %+v, want rolling up", *p)
	}
	steps(m, 3, Input{Move: right}) // can't be steered or stopped
	steps(m, rollTicks-4, in)
	moved := p.Pos.Sub(start)
	if want := rollTicks * rollSpeed * average.RunSpeed(); moved.X != 0 || math.Abs(moved.Y+want) > 1e-6 {
		t.Errorf("moved %v, want %v up", moved, want)
	}
	if p.CanAct() || p.Recover != rollRecovery {
		t.Errorf("recovery %d, want %d", p.Recover, rollRecovery)
	}
	steps(m, rollRecovery, in)
	run := (rollTicks + rollRecovery) * average.RunSpeed()
	if got := start.Y - p.Pos.Y; got > run+1e-6 {
		t.Errorf("a roll covers %v, more than running (%v)", got, run)
	}
}

func TestOneRollPerPress(t *testing.T) {
	m := ring(attacker())
	p := &m.Players[0]
	both := Input{Move: right, Block: true}
	rolls := func(n int, in Input) (count int) {
		for range n {
			before := p.Roll
			steps(m, 1, in)
			if p.Roll > before {
				count++
			}
		}
		return count
	}
	if got := rolls(100, both); got != 1 {
		t.Errorf("%d rolls while holding the button, want 1", got)
	}
	if rolls(1, block); !p.Blocking {
		t.Error("letting go of the direction did not block")
	}
	if got := rolls(50, both); got != 1 {
		t.Errorf("%d rolls out of a block, want 1", got)
	}
	rolls(1, Input{Move: right})
	if got := rolls(50, both); got != 1 {
		t.Errorf("%d rolls after pressing again, want 1", got)
	}
	m.Clock = 1
	steps(m, 1, both)
	if got := rolls(breakTicks+50, both); got != 0 {
		t.Errorf("%d rolls from a button held through the break, want 0", got)
	}
}

func TestNothingHitsARollingPlayer(t *testing.T) {
	for i, attack := range []Input{{Attack: true}, {Lunge: true, Move: right}, {Lunge: true, Move: right}} {
		m := ring(attacker(), rival(18))
		holder := NoPlayer
		if i < 2 {
			holder = 1
			m.Disc = Disc{State: DiscHeld, Holder: 1, Pos: carriedPos(&m.Players[1])}
		}
		m.Players[1].Roll = 1000
		m.Players[1].Facing = Vec{} // on the spot
		for range 100 {
			m.Step([]Input{attack})
		}
		if p := m.Players[1]; p.Health != MaxHealth || p.Stun != 0 || m.Disc.Holder != holder {
			t.Errorf("%+v: health %d, stun %d, holder %d; want no effect", attack, p.Health, p.Stun, m.Disc.Holder)
		}
	}
}

func TestRollingPlayerCannotCatch(t *testing.T) {
	m := setup()
	m.Players = []Player{{Pos: Vec{300, 100}, Health: MaxHealth, Roll: 5}}
	m.Disc = Disc{Pos: Vec{300, 100}, Holder: NoPlayer, thrower: NoPlayer}
	steps(m, 4, Input{})
	if m.Disc.Holder != NoPlayer {
		t.Error("caught the disc while rolling")
	}
}

func TestDefendingCancelsCharge(t *testing.T) {
	for _, move := range []Vec{{}, right} {
		m := setup(Player{Pos: Vec{300, 100}, Facing: right})
		steps(m, 30, Input{Shoot: true})
		steps(m, 1, Input{Shoot: true, Block: true, Move: move})
		if m.Players[0].Charge != 0 || m.Disc.Holder != 0 {
			t.Errorf("charge %d, holder %d; want the disc without a charge", m.Players[0].Charge, m.Disc.Holder)
		}
		steps(m, 50, Input{Block: true})
		if m.Disc.State != DiscHeld {
			t.Error("the cancelled shot still fired")
		}
	}
}

func TestPassFromBlock(t *testing.T) {
	m := setup(Player{Pos: Vec{300, 100}, Facing: right}, Player{Pos: Vec{400, 100}, Facing: left})
	steps(m, 5, block)
	steps(m, 1, Input{Pass: true, Block: true})
	if m.Disc.State != DiscPass {
		t.Errorf("disc = %+v, want a pass", m.Disc)
	}
}

// TestBlockedAttackerIsHitToo has two players hit the same attacker's place in
// a tick: the attacker's punch is blocked while someone else punches them.
func TestBlockedAttackerIsHitToo(t *testing.T) {
	var got [2]Player
	for order := range 2 {
		a, other := attacker(), Player{Team: 1, Pos: Vec{282, 100}, Facing: right}
		m := ring(a, rival(20), other)
		if order == 1 {
			m = ring(other, rival(20), a)
		}
		for range moves[Punch].windUp {
			m.Step([]Input{{Attack: true}, block, {Attack: true}})
		}
		got[order] = m.Players[2*order]
	}
	if got[0].Stun == 0 || got[0].Stun != got[1].Stun || got[0].Recover != got[1].Recover {
		t.Errorf("stun %d and %d, recovery %d and %d, depending on the order", got[0].Stun, got[1].Stun, got[0].Recover, got[1].Recover)
	}
}
