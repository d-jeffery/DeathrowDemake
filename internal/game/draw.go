package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"deathrowdemake/internal/sim"
)

var (
	floorColor   = color.RGBA{0x28, 0x30, 0x48, 0xff}
	lineColor    = color.RGBA{0x60, 0x70, 0x98, 0xff}
	hoopColor    = color.RGBA{0xf0, 0x88, 0x28, 0xff}
	markerColor  = color.RGBA{0xf8, 0xf0, 0x80, 0xff}
	facingColor  = color.RGBA{0xf8, 0xf8, 0xf8, 0xff}
	discColor    = color.RGBA{0xe8, 0xe8, 0xe0, 0xff}
	chargedColor = color.RGBA{0x20, 0xf8, 0x38, 0xff}

	teamColors    = [2]color.RGBA{{0xd8, 0x40, 0x48, 0xff}, {0x48, 0x80, 0xe8, 0xff}}
	stunnedColors = [2]color.RGBA{{0x70, 0x30, 0x40, 0xff}, {0x30, 0x48, 0x80, 0xff}}
)

const (
	// aimSpacing is the distance between dots of the trajectory line.
	aimSpacing = 8
	// markerMargin keeps the controlled player's marker on the screen.
	markerMargin = 6
)

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(floorColor)
	g.drawCourt(screen)
	g.drawAim(screen)
	for i := range g.match.Players {
		g.drawPlayer(screen, &g.match.Players[i])
	}
	g.drawMarker(screen)
	g.drawDisc(screen)

	score := fmt.Sprintf("%d - %d", g.match.Score[0], g.match.Score[1])
	const glyphWidth = 6
	ebitenutil.DebugPrintAt(screen, score, (ScreenWidth-glyphWidth*len(score))/2, 4)
}

func (g *Game) drawCourt(screen *ebiten.Image) {
	x, y := g.camera.toScreen(sim.Vec{})
	vector.StrokeRect(screen, x+1, y+1, sim.CourtWidth-2, sim.CourtHeight-2, 2, lineColor, false)
	x, y = g.camera.toScreen(sim.Vec{X: sim.CourtWidth / 2})
	vector.StrokeLine(screen, x, y, x, y+sim.CourtHeight, 2, lineColor, false)

	// From above, a hoop is a thin opening between two posts.
	const post = 4
	for _, h := range g.match.Hoops {
		x, y = g.camera.toScreen(h)
		vector.FillRect(screen, x-1, y-sim.HoopRadius, 2, 2*sim.HoopRadius, hoopColor, false)
		vector.FillRect(screen, x-post/2, y-sim.HoopRadius-post, post, post, hoopColor, false)
		vector.FillRect(screen, x-post/2, y+sim.HoopRadius, post, post, hoopColor, false)
	}
}

// drawAim shows where the human carrier's shot would go.
func (g *Game) drawAim(screen *ebiten.Image) {
	if g.match.Disc.Holder != g.controls.player {
		return
	}
	step := g.match.Players[g.controls.player].Facing.Scale(aimSpacing)
	for p := g.match.Disc.Pos.Add(step); p.X > 0 && p.X < sim.CourtWidth && p.Y > 0 && p.Y < sim.CourtHeight; p = p.Add(step) {
		x, y := g.camera.toScreen(p)
		vector.FillRect(screen, x-1, y-1, 2, 2, markerColor, false)
	}
}

func (g *Game) drawPlayer(screen *ebiten.Image, p *sim.Player) {
	x, y := g.camera.toScreen(p.Pos)
	if p.Stun > 0 {
		vector.FillCircle(screen, x, y, sim.PlayerRadius, stunnedColors[p.Team], false)
		return
	}
	vector.FillCircle(screen, x, y, sim.PlayerRadius, teamColors[p.Team], false)
	x, y = g.camera.toScreen(p.Pos.Add(p.Facing.Scale(sim.PlayerRadius / 2)))
	vector.FillRect(screen, x-1, y-1, 3, 3, facingColor, false)
}

// drawMarker rings the controlled player. The ring stays at the screen's edge
// when the player is outside the view.
func (g *Game) drawMarker(screen *ebiten.Image) {
	x, y := g.camera.toScreen(g.match.Players[g.controls.player].Pos)
	x = max(markerMargin, min(x, ScreenWidth-markerMargin))
	y = max(markerMargin, min(y, ScreenHeight-markerMargin))
	vector.StrokeCircle(screen, x, y, sim.PlayerRadius+2, 1, markerColor, false)
}

func (g *Game) drawDisc(screen *ebiten.Image) {
	d := &g.match.Disc
	charge := 0.0
	if d.Deathrow {
		charge = 1
	} else if d.Holder != sim.NoPlayer {
		charge = min(float64(g.match.Players[d.Holder].Charge)/sim.FullCharge, 1)
	}
	x, y := g.camera.toScreen(d.Pos)
	vector.FillCircle(screen, x, y, sim.DiscRadius, mix(discColor, chargedColor, charge), false)
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	ch := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t) }
	return color.RGBA{ch(a.R, b.R), ch(a.G, b.G), ch(a.B, b.B), 0xff}
}
