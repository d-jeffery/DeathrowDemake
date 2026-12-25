package sim

import "testing"

// idle steps a match without input. Its players are out of the way of the disc.
func idle(m *Match, ticks int) {
	for range ticks {
		m.Step(nil)
	}
}

func TestRoundEnds(t *testing.T) {
	m := NewMatch(average, average)
	if m.Round != 1 || m.Clock != RoundTicks || m.Break != breakTicks {
		t.Fatalf("round %d, clock %d, break %d; want a break before round 1", m.Round, m.Clock, m.Break)
	}
	m.Break = 0
	p := &m.Players[1]
	p.Pos, p.Health, p.Hits, p.HitBy, p.Stun = Vec{400, 50}, 40, 3, 5, 2*RoundTicks
	m.Players[2].Out = true
	m.Score = [2]int{2, 1}
	m.Disc = Disc{State: DiscHeld, Holder: 0}

	idle(m, RoundTicks-1)
	if m.Round != 1 || m.Clock != 1 {
		t.Fatalf("round %d, clock %d one tick before the end", m.Round, m.Clock)
	}
	idle(m, 1)
	if m.Round != 2 || m.Clock != RoundTicks || m.Break != breakTicks {
		t.Fatalf("round %d, clock %d, break %d; want a break before round 2", m.Round, m.Clock, m.Break)
	}
	if p.Pos != StartPos(1) || p.Stun != 0 || m.Disc.State != DiscLoose || m.Disc.Pos != (Vec{CourtWidth / 2, CourtHeight / 2}) {
		t.Errorf("player = %+v, disc = %+v; want everything back in place", *p, m.Disc)
	}
	if p.Health != 40+roundHeal || p.Hits != 3 || p.HitBy != 5 || !m.Players[2].Out || m.Score != [2]int{2, 1} {
		t.Error("health, knockouts or score did not carry over")
	}
}

func TestHealthBetweenRounds(t *testing.T) {
	tests := []struct {
		name         string
		health, want int
		out          bool
	}{
		{"hurt", 1, 1 + roundHeal, false},
		{"slightly hurt", MaxHealth - 1, MaxHealth, false},
		{"unhurt", MaxHealth, MaxHealth, false},
		{"knocked out", 0, 0, true},
	}
	m := NewMatch(average, average)
	m.Break, m.Clock = 0, 1
	for i, tt := range tests {
		m.Players[i].Health, m.Players[i].Out = tt.health, tt.out
	}
	m.Step(nil)
	if m.Round != 2 {
		t.Fatalf("round %d, want 2", m.Round)
	}
	for i, tt := range tests {
		if p := m.Players[i]; p.Health != tt.want || p.Out != tt.out {
			t.Errorf("%s: health %d and out %v, want %d and %v", tt.name, p.Health, p.Out, tt.want, tt.out)
		}
	}
}

func TestNoRecoveryAfterLastRound(t *testing.T) {
	m := NewMatch(average, average)
	m.Break, m.Round, m.Clock = 0, Rounds, 1
	m.Players[0].Health = 40
	m.Step(nil)
	if !m.Over || m.Players[0].Health != 40 {
		t.Errorf("over %v with health %d, want 40", m.Over, m.Players[0].Health)
	}
}

func TestBreakStopsPlay(t *testing.T) {
	m := NewMatch(average, average)
	for range breakTicks {
		m.Step([]Input{{Move: up}})
	}
	if m.Players[0].Pos != StartPos(0) || m.Clock != RoundTicks {
		t.Error("play or the clock ran during the break")
	}
	m.Step([]Input{{Move: up}})
	if m.Players[0].Pos == StartPos(0) || m.Clock != RoundTicks-1 {
		t.Error("play did not resume after the break")
	}
}

func TestFullTime(t *testing.T) {
	tests := []struct {
		score  [2]int
		winner int
	}{
		{[2]int{3, 1}, 0},
		{[2]int{1, 2}, 1},
		{[2]int{2, 2}, NoTeam},
	}
	for _, tt := range tests {
		m := NewMatch(average, average)
		m.Score = tt.score
		idle(m, Rounds*(RoundTicks+breakTicks)-1)
		if m.Over {
			t.Fatal("match ended early")
		}
		idle(m, 1)
		if !m.Over || m.Winner != tt.winner || m.Round != Rounds {
			t.Errorf("score %v: over %v, winner %d; want winner %d", tt.score, m.Over, m.Winner, tt.winner)
		}
	}
}

func TestGoalOnLastTickCounts(t *testing.T) {
	m := setup()
	m.Round, m.Clock = Rounds, 1
	m.Disc = Disc{Pos: Vec{CourtWidth - HoopInset - 1, CourtHeight / 2}, Vel: Vec{5, 0}, State: DiscShot, Holder: NoPlayer, thrower: NoPlayer}
	m.Step(nil)
	if !m.Over || m.Winner != 0 {
		t.Errorf("over %v, winner %d; want team 0 to win on the buzzer", m.Over, m.Winner)
	}
}
