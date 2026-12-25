package game

import (
	"testing"

	"deathrowdemake/internal/sim"
)

func TestClockText(t *testing.T) {
	for ticks, want := range map[int]string{
		sim.RoundTicks:          "1:00",
		sim.TicksPerSecond + 1:  "0:02",
		sim.TicksPerSecond:      "0:01",
		1:                       "0:01",
		0:                       "0:00",
		75 * sim.TicksPerSecond: "1:15",
	} {
		if got := clockText(ticks); got != want {
			t.Errorf("clockText(%d) = %q, want %q", ticks, got, want)
		}
	}
}

// TestCountdown counts the whole break before round 1 by its displayed number.
func TestCountdown(t *testing.T) {
	m := sim.NewMatch(sim.Teams[0], sim.Teams[1])
	last := 4
	for tick := 0; m.Break > 0; tick++ {
		if tick%sim.TicksPerSecond == 0 {
			last--
		}
		if got := secondsLeft(m.Break); got != last {
			t.Fatalf("tick %d shows %d, want %d", tick, got, last)
		}
		m.Step(nil)
	}
	if last != 1 {
		t.Errorf("the countdown ended on %d, want 1", last)
	}
}

func TestResultText(t *testing.T) {
	m := sim.NewMatch(sim.Teams[0], sim.Teams[1])
	m.Over = true
	if got := resultText(m); got != "Draw" {
		t.Errorf("got %q for a draw", got)
	}
	m.Winner = 1
	if got := resultText(m); got != "Marines win" {
		t.Errorf("got %q for a win on points", got)
	}
	for i := range sim.TeamSize {
		m.Players[i].Out = true
	}
	if got := resultText(m); got != "Marines win by knockout" {
		t.Errorf("got %q for a knockout", got)
	}
}
