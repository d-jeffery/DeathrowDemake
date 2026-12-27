package sim

import (
	"slices"
	"testing"
)

// ring returns a match with the given players and the disc out of the way.
func ring(players ...Player) *Match {
	m := setup()
	for i := range players {
		players[i].Health = MaxHealth
		players[i].HitBy = NoPlayer
	}
	m.Players = players
	m.Disc.Pos = Vec{600, 340}
	return m
}

func attacker() Player   { return Player{Pos: Vec{300, 100}, Facing: right} }
func rival(x int) Player { return Player{Team: 1, Pos: Vec{300 + float64(x), 100}, Facing: left} }

// press attacks with player 0 once and lets n ticks pass in all.
func press(m *Match, n int) {
	steps(m, 1, Input{Attack: true})
	steps(m, n-1, Input{})
}

func TestComboOrder(t *testing.T) {
	m := ring(attacker())
	p := &m.Players[0]
	var got []Move
	last := NoMove
	for tick := range 200 {
		m.Step([]Input{{Attack: tick%6 == 0}})
		if p.Attack != NoMove && (p.Attack != last || p.attackTicks == 0) {
			got = append(got, p.Attack)
		}
		last = p.Attack
	}
	if want := []Move{Punch, Punch, Kick, Punch, Punch, Kick}; len(got) < 6 || !slices.Equal(got[:6], want) {
		t.Errorf("moves = %v, want %v first", got, want)
	}
}

func TestComboStartsOverAfterPause(t *testing.T) {
	m := ring(attacker())
	p := &m.Players[0]
	total := moves[Punch].total
	press(m, total+comboPause/2)
	press(m, total+comboPause/2)
	if p.NextMove() != Kick {
		t.Fatalf("next = %v, want a kick after two punches", p.NextMove())
	}
	steps(m, comboPause, Input{})
	if p.NextMove() != Punch {
		t.Errorf("next = %v, want a punch after a pause", p.NextMove())
	}
}

func TestPunch(t *testing.T) {
	tests := []struct {
		name   string
		victim Player
		hit    bool
	}{
		{"in reach", rival(20), true},
		{"out of reach", rival(24), false},
		{"behind", rival(-20), false},
		{"to the side", Player{Team: 1, Pos: Vec{300, 118}}, false},
		{"slightly aside", Player{Team: 1, Pos: Vec{315, 112}}, true},
		{"teammate", Player{Team: 0, Pos: Vec{320, 100}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := ring(attacker(), tt.victim)
			press(m, moves[Punch].windUp)
			v := &m.Players[1]
			if got := v.Health < MaxHealth; got != tt.hit {
				t.Fatalf("health = %d, want hit %v", v.Health, tt.hit)
			}
			if tt.hit && (v.Stun != moves[Punch].stun || v.HitBy != 0 || v.Hits != 1) {
				t.Errorf("victim = %+v, want stunned by player 0", *v)
			}
			health := v.Health
			steps(m, 40, Input{})
			if v.Health != health {
				t.Error("one punch hit more than once")
			}
		})
	}
}

func TestAttackHitsNearestOnly(t *testing.T) {
	m := ring(attacker(), rival(20), rival(16))
	press(m, moves[Punch].windUp)
	if m.Players[1].Hits != 0 || m.Players[2].Hits != 1 {
		t.Errorf("hits = %d and %d, want only the nearer player hit", m.Players[1].Hits, m.Players[2].Hits)
	}
}

func TestKickShovesAndGuards(t *testing.T) {
	m := ring(attacker(), rival(20))
	m.Players[0].combo, m.Players[0].comboPause = 2, comboPause
	press(m, moves[Kick].windUp)
	v := &m.Players[1]
	if v.Health != MaxHealth-int(moves[Kick].damage) || v.Stun != moves[Kick].stun {
		t.Fatalf("victim = %+v, want a full kick", *v)
	}
	x := v.Pos.X
	steps(m, moves[Kick].stun, Input{})
	if v.Pos.X < x+10 {
		t.Errorf("victim slid %v, want a clear shove", v.Pos.X-x)
	}
	v.Pos = rival(20).Pos
	press(m, moves[Punch].windUp)
	if v.Hits != 1 {
		t.Error("victim was hit while getting up")
	}
	steps(m, guardTicks+comboPause, Input{})
	press(m, moves[Punch].windUp)
	if v.Hits != 2 {
		t.Error("protection never ended")
	}
}

func TestOnlyKicksAndKnockoutsDropTheDisc(t *testing.T) {
	tests := []struct {
		name   string
		move   Move
		health int
		drops  bool
	}{
		{"punch", Punch, MaxHealth, false},
		{"kick", Kick, MaxHealth, true},
		{"knockout punch", Punch, 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := ring(attacker(), rival(20))
			if tt.move == Kick {
				m.Players[0].combo, m.Players[0].comboPause = 2, comboPause
			}
			v := &m.Players[1]
			v.Charge, v.Health = 30, tt.health
			m.Disc = Disc{State: DiscHeld, Holder: 1, Pos: carriedPos(v)}
			for range moves[tt.move].windUp {
				m.Step([]Input{{Attack: true}, {Shoot: true}})
			}
			if v.Hits != 1 || (v.Charge == 0) != tt.drops {
				t.Fatalf("hits %d, charge %d; want one hit, and the charge lost only with the disc", v.Hits, v.Charge)
			}
			if dropped := m.Disc.Holder != 1; dropped != tt.drops {
				t.Errorf("dropped = %v, want %v", dropped, tt.drops)
			}
		})
	}
}

func TestCarrierCannotAttack(t *testing.T) {
	m := ring(attacker(), rival(20))
	m.Disc = Disc{State: DiscHeld, Holder: 0}
	press(m, 20)
	if m.Players[1].Hits != 0 {
		t.Error("the carrier landed a punch")
	}
}

func TestBeingHitInterrupts(t *testing.T) {
	m := ring(attacker(), rival(20))
	m.Step([]Input{{Attack: true}})
	for range 10 {
		m.Step([]Input{{}, {Attack: true}})
	}
	if m.Players[1].Attack != NoMove || m.Players[0].Hits != 0 {
		t.Error("the slower puncher was not interrupted")
	}
}

func TestSimultaneousPunchesBothLand(t *testing.T) {
	m := ring(attacker(), rival(20))
	for range moves[Punch].windUp {
		m.Step([]Input{{Attack: true}, {Attack: true}})
	}
	if m.Players[0].Hits != 1 || m.Players[1].Hits != 1 {
		t.Errorf("hits = %d and %d, want 1 each", m.Players[0].Hits, m.Players[1].Hits)
	}
}

func TestStrengthScalesDamage(t *testing.T) {
	damage := func(strength int) int {
		m := ring(attacker(), rival(20))
		m.Teams[0].Strength = strength
		m.Players[0].combo, m.Players[0].comboPause = 2, comboPause
		press(m, moves[Kick].windUp)
		return MaxHealth - m.Players[1].Health
	}
	if weak, normal, strong := damage(1), damage(5), damage(10); weak != 12 || normal != 14 || strong != 17 {
		t.Errorf("damage = %d, %d, %d; want 12, 14, 17", weak, normal, strong)
	}
}

func TestTeammatesTakeLessDamage(t *testing.T) {
	for combo, want := range []int{1, 1, 4} { // punch, punch, kick
		mate := rival(20)
		mate.Team = 0
		m := ring(attacker(), mate)
		m.Players[0].combo, m.Players[0].comboPause = combo, comboPause
		move := m.Players[0].NextMove()
		press(m, moves[move].windUp)
		if v := m.Players[1]; v.Health != MaxHealth-want || v.Stun != moves[move].stun {
			t.Errorf("move %d: lost %d health, stunned for %d; want %d and the usual stun %d",
				move, MaxHealth-v.Health, v.Stun, want, moves[move].stun)
		}
	}
}

func TestKnockout(t *testing.T) {
	m := ring(attacker(), rival(20), Player{Team: 1, Pos: Vec{100, 300}, Facing: left})
	v := &m.Players[1]
	v.Health = 2
	m.Disc = Disc{State: DiscHeld, Holder: 1, Pos: carriedPos(v)}
	press(m, moves[Punch].windUp)
	if !v.Out || v.Health != 0 || v.CanAct() {
		t.Fatalf("victim = %+v, want knocked out", *v)
	}
	if m.Disc.Holder == 1 {
		t.Error("a knocked-out player kept the disc")
	}
	if m.Winner != NoTeam {
		t.Errorf("winner = %d with a player left", m.Winner)
	}
	m.Disc = Disc{Pos: v.Pos, Holder: NoPlayer, thrower: 0, recatch: 100}
	steps(m, 10, Input{})
	if m.Disc.Holder != NoPlayer {
		t.Error("a knocked-out player caught the disc")
	}

	m.Players[2].Pos, m.Players[2].Health = rival(18).Pos, 1
	press(m, 30)
	if !m.Over || m.Winner != 0 {
		t.Fatalf("winner = %d, want 0 once a team is out", m.Winner)
	}
	pos := m.Players[0].Pos
	steps(m, 10, Input{Move: up})
	if m.Players[0].Pos != pos {
		t.Error("play went on after the match ended")
	}
}

// TestOrderOfPlayersDoesNotMatter has someone attack or lunge at a player who
// is running away, with and without the disc, at every distance. Which of them moves first within a tick
// must make no difference.
func TestOrderOfPlayersDoesNotMatter(t *testing.T) {
	for _, tt := range []struct{ in, flight Input }{
		{Input{Attack: true}, Input{Move: right}},
		{Input{Lunge: true}, Input{Move: right}},
		{Input{Attack: true}, Input{Move: right, Block: true}},
		{Input{Lunge: true}, Input{Move: right, Block: true}},
		{Input{Attack: true}, Input{Block: true}},
		{Input{Lunge: true}, Input{Block: true}},
	} {
		for gap := 10; gap < 110; gap++ {
			carrying, gap := gap < 60, 10+(gap-10)%50
			var hit [2]bool
			for first := range 2 {
				m := ring(attacker(), attacker())
				chaser, runner := first, 1-first
				m.Players[chaser].Team = 1
				m.Players[runner].Pos.X += float64(gap)
				if carrying {
					m.Disc = Disc{State: DiscHeld, Holder: runner, Pos: carriedPos(&m.Players[runner])}
				}
				inputs := make([]Input, 2)
				inputs[chaser], inputs[runner] = tt.in, tt.flight
				for range lungeTicks {
					m.Step(inputs)
					hit[first] = hit[first] || m.Players[runner].Stun > 0
				}
			}
			if hit[0] != hit[1] {
				t.Errorf("%+v from %d away, carrying %v: hit = %v, depending on the order", tt, gap, carrying, hit)
			}
		}
	}
}

// TestPushingIgnoresOrder crowds players together and lists them both ways
// round.
func TestPushingIgnoresOrder(t *testing.T) {
	crowd := []Vec{{300, 100}, {306, 103}, {297, 108}, {310, 96}}
	n := len(crowd)
	var ends [2][]Vec
	for order := range 2 {
		players := make([]Player, n)
		for i, pos := range crowd {
			at := i
			if order == 1 {
				at = n - 1 - i
			}
			players[at] = Player{Pos: pos, Facing: right}
		}
		m := ring(players...)
		m.Disc = Disc{Pos: Vec{600, 300}, Holder: NoPlayer, thrower: NoPlayer}
		steps(m, 10, Input{})
		for i := range crowd {
			at := i
			if order == 1 {
				at = n - 1 - i
			}
			ends[order] = append(ends[order], m.Players[at].Pos)
		}
	}
	for i := range crowd {
		if ends[0][i].Sub(ends[1][i]).Len() > 1e-6 {
			t.Errorf("player %d ended at %v or %v, depending on the order", i, ends[0][i], ends[1][i])
		}
	}
}

func TestPunchPausesCharge(t *testing.T) {
	for _, hold := range []bool{true, false} {
		m := ring(attacker(), rival(20))
		v := &m.Players[1]
		m.Disc = Disc{State: DiscHeld, Holder: 1, Pos: carriedPos(v)}
		for v.Hits == 0 {
			m.Step([]Input{{Attack: true}, {Shoot: true}})
		}
		charge := v.Charge
		if charge == 0 {
			t.Fatal("the punch ended the charge")
		}
		m.Players[0].Pos = Vec{100, 300} // no more punches
		for v.Stun > 0 {
			m.Step([]Input{{}, {Shoot: hold}})
			if v.Charge != charge || m.Disc.Holder != 1 {
				t.Fatalf("charge %d, holder %d; want both unchanged during the stun", v.Charge, m.Disc.Holder)
			}
		}
		m.Step([]Input{{}, {Shoot: hold}})
		if hold && v.Charge != charge+1 {
			t.Errorf("charge %d after the stun, want it to go on from %d", v.Charge, charge)
		}
		if !hold && m.Disc.State != DiscShot {
			t.Errorf("disc = %+v, want the shot fired after the stun", m.Disc)
		}
	}
}
