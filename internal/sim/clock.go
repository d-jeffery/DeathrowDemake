package sim

const (
	// Rounds is the number of rounds in a match.
	Rounds = 4
	// RoundTicks is the length of a round.
	RoundTicks = 60 * TicksPerSecond
	// breakTicks is the pause before every round, for a countdown.
	breakTicks = 3 * TicksPerSecond
	// roundHeal is the health that players still in get back between rounds.
	// Much more than this all but removes knockouts.
	roundHeal = 10
)

// tickClock runs the round's clock down by one tick. Call it after everything
// else in the tick, so that a goal on the last tick counts.
func (m *Match) tickClock() {
	if m.Over {
		return // a knockout has just ended the match
	}
	m.Clock--
	if m.Clock > 0 {
		return
	}
	if m.Round < Rounds {
		m.Round++
		m.Clock = RoundTicks
		m.Break = breakTicks
		m.lineUp()
		return
	}
	m.endOnScore()
}

// endOnScore finishes the match in favour of the team with more points.
func (m *Match) endOnScore() {
	switch {
	case m.Score[0] > m.Score[1]:
		m.end(0)
	case m.Score[1] > m.Score[0]:
		m.end(1)
	default:
		m.end(NoTeam)
	}
}

// end finishes the match. The winner is NoTeam after a draw.
func (m *Match) end(winner int) {
	m.Over = true
	m.Winner = winner
}

// lineUp puts the players in their starting positions and the disc in the
// centre. Knockouts carry over, and so does health, apart from some recovery.
func (m *Match) lineUp() {
	m.Disc = Disc{Pos: Vec{CourtWidth / 2, CourtHeight / 2}, Holder: NoPlayer, thrower: NoPlayer}
	for i := range m.Players {
		p := &m.Players[i]
		if !p.Out {
			p.Health = min(p.Health+roundHeal, MaxHealth)
		}
		*p = Player{
			Team:   p.Team,
			Pos:    StartPos(i),
			Facing: Vec{float64(1 - 2*p.Team), 0},
			Health: p.Health,
			Out:    p.Out,
			Hits:   p.Hits,
			HitBy:  p.HitBy,
			// A button held through the break must not start a roll.
			rolled: true,
		}
	}
}
