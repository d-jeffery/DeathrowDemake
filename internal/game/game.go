// Package game is the Ebitengine front end: it reads input, steps the sim and
// draws the result. Match rules belong in package sim.
package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"deathrowdemake/internal/sim"
)

// Internal resolution. DrawFinalScreen scales it up by whole multiples.
const (
	ScreenWidth  = 320
	ScreenHeight = 240
)

// Game implements ebiten.Game and ebiten.FinalScreenDrawer.
type Game struct {
	// menu is open before a match, and nil during one. There is no match while
	// it is open.
	menu  *menu
	match *sim.Match
	// paused stops the match until someone resumes it.
	paused bool
	// focused is whether the window had the focus on the previous tick.
	focused  bool
	controls controls
	// second is the second person, who joins in the menu.
	second  second
	camera  camera
	flashes [2 * sim.TeamSize]flash
	blast   blast
	// seed is the AI seed of the current match, or of the next in the menu.
	seed uint64
}

// flash tracks how long a player lights up after being hit.
type flash struct {
	hits  int // hits seen so far
	ticks int
}

const flashTicks = 5

// blast is the explosion where a Deathrow last hit a player.
type blast struct {
	impacts int // impacts seen so far
	ticks   int // ticks left
}

const blastTicks = 20

// NewMenu starts in the menu, with the given teams selected.
func NewMenu(home, away sim.Team, seed uint64) *Game {
	ebiten.SetTPS(sim.TicksPerSecond)
	g := &Game{}
	g.openMenu(home, away, seed)
	return g
}

// New starts a match with one person, on the home team. The seed drives the AI.
func New(home, away sim.Team, seed uint64) *Game {
	ebiten.SetTPS(sim.TicksPerSecond)
	g := &Game{}
	g.start(home, away, seed)
	return g
}

func (g *Game) start(home, away sim.Team, seed uint64) {
	teams := []int{0} // the first person always plays at home
	if g.second.joined() {
		teams = append(teams, g.second.team)
	}
	*g = Game{
		match:    sim.NewMatch(home, away),
		controls: newControls(seed, teams...),
		second:   g.second,
		seed:     seed,
	}
	g.match.First = firstTeam(seed)
	g.camera.lookAt(g.match.Disc.Pos)
}

// firstTeam tosses a coin for sim.Match.First. A rematch, whose seed is one
// higher, starts the other way round.
func firstTeam(seed uint64) int { return int(seed % 2) }

func (g *Game) openMenu(home, away sim.Team, seed uint64) {
	*g = Game{menu: newMenu(home, away), second: g.second, seed: seed}
}

func (g *Game) over() bool { return g.match.Over }

// restart begins a new match between the same teams.
func (g *Game) restart() {
	g.start(g.match.Teams[0], g.match.Teams[1], g.seed+1)
}

func (g *Game) Update() error {
	g.second.device = replaceLost(g.second.device,
		standardGamepads(ebiten.AppendGamepadIDs(nil)), standardGamepads(inpututil.AppendJustConnectedGamepadIDs(nil)))
	g.update(readButtons(g.second.device))
	return nil
}

// update advances whatever is on the screen by one tick.
func (g *Game) update(in buttons) {
	lostFocus := g.focused && !in.focused
	g.focused = in.focused
	switch {
	case g.menu != nil:
		g.second = g.second.join(in)
		if g.menu.update(in) {
			g.start(g.menu.team(0), g.menu.team(1), g.seed)
		}
	case g.paused:
		g.controls.wait(in.play[:])
		if in.start {
			g.paused = false
		} else if in.back {
			g.openMenu(g.match.Teams[0], g.match.Teams[1], g.seed+1)
		}
	case !g.over() && (in.start || in.back || lostFocus):
		g.controls.wait(in.play[:])
		g.paused = true
	case !g.over():
		g.step(in.play[0], in.play[1])
	case in.start:
		g.restart()
	case in.back:
		g.openMenu(g.match.Teams[0], g.match.Teams[1], g.seed+1)
	}
}

// step advances the game by one tick with an input for each person.
func (g *Game) step(people ...sim.Input) {
	g.match.Step(g.controls.next(g.match, people))
	g.controls.update(g.match)
	g.camera.follow(g.match.Disc.Pos)
	g.blast.ticks = max(0, g.blast.ticks-1)
	if n := g.match.Impacts; n != g.blast.impacts {
		g.blast = blast{impacts: n, ticks: blastTicks}
	}
	for i := range g.match.Players {
		f := &g.flashes[i]
		f.ticks = max(0, f.ticks-1)
		if hits := g.match.Players[i].Hits; hits != f.hits {
			f.hits, f.ticks = hits, flashTicks
		}
	}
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
