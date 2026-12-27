package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"deathrowdemake/internal/sim"
)

// Layout of the menu: a column per side, with the teams above the stats of the
// chosen one.
const (
	menuColumnWidth = 136
	menuRowHeight   = 16
	menuTeamsY      = 62
	menuStatsY      = 142
	menuStatX       = 60 // of the bars, within a column
	menuPip         = 7  // from one point of a stat to the next
	maxStat         = 10
)

var menuColumns = [2]int{16, 168}

func (g *Game) drawMenu(screen *ebiten.Image) {
	m := g.menu
	// Shapes come before any text, so that each stays in one batch.
	for side, x := range menuColumns {
		selected := dimColors[side]
		if side == m.side {
			selected = teamColors[side]
			vector.StrokeRect(screen, float32(x-3), menuTeamsY-23, menuColumnWidth+6, 172, 2, markerColor, false)
		}
		vector.FillRect(screen, float32(x), float32(menuTeamsY+menuRowHeight*m.teams[side]), menuColumnWidth, menuRowHeight, selected, false)
		for row, s := range menuStats(m.team(side)) {
			for point := range maxStat {
				c := barColor
				if point < s.value {
					c = healthColor
				}
				vector.FillRect(screen, float32(x+menuStatX+menuPip*point), float32(menuStatsY+menuRowHeight*row+4), menuPip-1, 8, c, false)
			}
		}
	}

	printCentred(screen, "Choose the teams", 4)
	printCentred(screen, g.second.help(), 20)
	for side, x := range menuColumns {
		ebitenutil.DebugPrintAt(screen, g.second.titles()[side], x+4, menuTeamsY-20)
		for i, t := range sim.Teams {
			ebitenutil.DebugPrintAt(screen, t.Name, x+4, menuTeamsY+menuRowHeight*i)
		}
		for row, s := range menuStats(m.team(side)) {
			ebitenutil.DebugPrintAt(screen, s.name, x+4, menuStatsY+menuRowHeight*row)
		}
	}
	printCentred(screen, m.help(), ScreenHeight-22)
}

// help names the buttons that matter now.
func (m *menu) help() string {
	if m.side == 0 {
		return "Up/Down: team   Enter/Start: next   Esc: title"
	}
	return "Up/Down: team   Enter/Start: play   Esc: back"
}

// titles names the two sides.
func (s second) titles() [2]string {
	switch {
	case !s.joined():
		return [2]string{"Your team", "Opponent"}
	case s.team == 0:
		return [2]string{"Players 1 and 2", "Opponent"}
	}
	return [2]string{"Player 1", "Player 2"}
}

// help says how a second person joins, or what their next press does.
func (s second) help() string {
	switch {
	case !s.joined():
		return "Two players? Press " + lungeButton.name() + " on the second device"
	case s.team == 0:
		return "Playing together   Player 2, " + lungeButton.name() + ": leave"
	}
	return "Against each other   Player 2, " + lungeButton.name() + ": team up"
}

type menuStat struct {
	name  string
	value int
}

func menuStats(t sim.Team) [4]menuStat {
	return [4]menuStat{{"Speed", t.Speed}, {"Strength", t.Strength}, {"Defence", t.Defence}, {"Teamwork", t.Teamwork}}
}
