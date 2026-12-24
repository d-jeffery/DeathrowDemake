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
