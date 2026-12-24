// Package game is the Ebitengine front end: it reads input, steps the sim and
// draws the result. Match rules belong in package sim.
package game

import (
	"github.com/hajimehoshi/ebiten/v2"

	"deathrowdemake/internal/ai"
	"deathrowdemake/internal/sim"
)

// Internal resolution. DrawFinalScreen scales it up by whole multiples.
const (
	ScreenWidth  = 320
	ScreenHeight = 240
)

// Game implements ebiten.Game and ebiten.FinalScreenDrawer.
type Game struct {
	match    *sim.Match
	controls controls
	camera   camera
}

// New starts a match with the human on the home team. The seed drives the AI.
func New(home, away sim.Team, seed uint64) *Game {
	ebiten.SetTPS(sim.TicksPerSecond)
	g := &Game{
		match:    sim.NewMatch(home, away),
		controls: controls{brain: ai.New(seed)},
	}
	g.camera.lookAt(g.match.Disc.Pos)
	return g
}

func (g *Game) Update() error {
	g.step(readInput())
	return nil
}

// step advances the game by one tick with the given human input.
func (g *Game) step(human sim.Input) {
	g.match.Step(g.controls.next(g.match, human))
	g.controls.update(g.match)
	g.camera.follow(g.match.Disc.Pos)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// DrawFinalScreen draws the internal screen centred, at the largest whole
// multiple that fits the window. Ebitengine's default would use fractional
// scales, which make pixels uneven.
func (g *Game) DrawFinalScreen(screen ebiten.FinalScreen, offscreen *ebiten.Image, geoM ebiten.GeoM) {
	b := screen.Bounds()
	scale := max(1, min(b.Dx()/ScreenWidth, b.Dy()/ScreenHeight))

	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(float64(scale), float64(scale))
	op.GeoM.Translate(
		float64((b.Dx()-ScreenWidth*scale)/2),
		float64((b.Dy()-ScreenHeight*scale)/2),
	)
	screen.DrawImage(offscreen, op)
}
