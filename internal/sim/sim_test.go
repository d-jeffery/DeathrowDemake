package sim

import (
	"math"
	"testing"
)

func TestPlayerMovement(t *testing.T) {
	start := Vec{CourtWidth / 2, CourtHeight / 2}
	playerSpeed := average.RunSpeed()
	diagonal := playerSpeed / math.Sqrt2
	const untilWall = 10 * TicksPerSecond

	tests := []struct {
		name  string
		move  Vec
		ticks int
		want  Vec
	}{
		{"no input", Vec{}, 1, start},
		{"right", Vec{1, 0}, 1, Vec{start.X + playerSpeed, start.Y}},
		{"half tilt", Vec{0.5, 0}, 1, Vec{start.X + playerSpeed/2, start.Y}},
		{"diagonal is not faster", Vec{1, 1}, 1, Vec{start.X + diagonal, start.Y + diagonal}},
		{"left wall", Vec{-1, 0}, untilWall, Vec{PlayerRadius, start.Y}},
		{"right wall", Vec{1, 0}, untilWall, Vec{CourtWidth - PlayerRadius, start.Y}},
		{"top wall", Vec{0, -1}, untilWall, Vec{start.X, PlayerRadius}},
		{"bottom wall", Vec{0, 1}, untilWall, Vec{start.X, CourtHeight - PlayerRadius}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMatch(average, average)
			m.Players = m.Players[:1] // nobody in the way
			m.Players[0].Pos = start
			for range tt.ticks {
				m.Step([]Input{{Move: tt.move}})
			}
			got := m.Players[0].Pos
			if math.Hypot(got.X-tt.want.X, got.Y-tt.want.Y) > 1e-6 {
				t.Errorf("position = %v, want %v", got, tt.want)
			}
		})
	}
}
