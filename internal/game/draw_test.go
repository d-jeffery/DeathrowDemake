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

func TestPulseRadius(t *testing.T) {
	if r := pulseRadius(-1); r != 0 {
		t.Errorf("radius %v before full charge", r)
	}
	const period = sim.TicksPerSecond / 4
	first, last := pulseRadius(0), pulseRadius(period-1)
	if first <= sim.DiscRadius || last != 2*sim.DiscRadius || pulseRadius(period) != first {
		t.Errorf("radius goes from %v to %v, then %v", first, last, pulseRadius(period))
	}
}

func TestFit(t *testing.T) {
	for _, tt := range []struct {
		width, height int
		scale, x, y   float64
	}{
		{320, 240, 1, 0, 0},
		{960, 720, 3, 0, 0},
		{1000, 725, 3, 20, 2},
		{959, 719, 2, 159, 119},
		{2000, 250, 1, 840, 5},
		{160, 120, 0.5, 0, 0},
		{200, 150, 0.625, 0, 0},
		{160, 1000, 0.5, 0, 440},
		{1000, 120, 0.5, 420, 0},
	} {
		scale, x, y := fit(tt.width, tt.height)
		if scale != tt.scale || x != tt.x || y != tt.y {
			t.Errorf("fit(%d, %d) = %v, %v, %v; want %v, %v, %v",
				tt.width, tt.height, scale, x, y, tt.scale, tt.x, tt.y)
		}
	}
}
