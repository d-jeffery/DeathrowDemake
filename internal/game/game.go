// Package game is the Ebitengine front end: it reads input, steps the sim and
// draws the result. Match rules belong in package sim.
package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"deathrowdemake/internal/sim"
)

// Internal resolution. DrawFinalScreen fits it to the window.
const (
	ScreenWidth  = 320
	ScreenHeight = 240
)

// Game implements ebiten.Game and ebiten.FinalScreenDrawer.
type Game struct {
	// Exactly one of title, menu and match is set.
	title *title
	menu  *menu
	match *sim.Match
	// help lies on top of the title or a paused match while it is open.
	help *help
	// paused stops the match until someone resumes it.
	paused bool
	// lostGamepad remembers a disconnection before or during this pause.
	lostGamepad bool
	// canSwap is whether each of two people has a connected gamepad, so that they
	// can swap them while paused. swapped is whether they have during this pause.
	canSwap, swapped bool
	// focused is whether the window had the focus on the previous tick.
	focused  bool
	controls controls
	// firstPad is the gamepad the first person is playing on, if any.
	firstPad device
	// second is what the second person plays on, or noDevice until they join in
	// the menu.
	second  device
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

// blast is the explosion where a Deathrow last went off.
type blast struct {
	seen  int // explosions seen so far
	ticks int // ticks left
}

const blastTicks = 20

// NewTitle starts at the title. The given teams are selected in the menu.
func NewTitle(home, away sim.Team, seed uint64) *Game {
	ebiten.SetTPS(sim.TicksPerSecond)
	g := &Game{}
	g.openTitle(home, away, seed)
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
	people := 1
	if g.second != noDevice {
		people = 2
	}
	*g = Game{
		match:    sim.NewMatch(home, away),
		controls: newControls(seed, people),
		second:   g.second,
		seed:     seed,
	}
	g.match.First = firstTeam(seed)
	g.camera.lookAt(g.match.Disc.Pos)
}

// firstTeam tosses a coin for sim.Match.First. A rematch, whose seed is one
// higher, starts the other way round.
func firstTeam(seed uint64) int { return int(seed % 2) }

func (g *Game) openTitle(home, away sim.Team, seed uint64) {
	*g = Game{title: &title{teams: [2]sim.Team{home, away}}, second: g.second, seed: seed}
}

func (g *Game) openMenu(home, away sim.Team, seed uint64) {
	*g = Game{menu: newMenu(home, away), second: g.second, seed: seed}
}

func (g *Game) over() bool { return g.match.Over }

// restart begins a new match between the same teams.
func (g *Game) restart() {
	g.start(g.match.Teams[0], g.match.Teams[1], g.seed+1)
}

func (g *Game) Update() error {
	pads := standardGamepads(ebiten.AppendGamepadIDs(nil))
	added := standardGamepads(inpututil.AppendJustConnectedGamepadIDs(nil))
	in := g.sample(readDevices(pads), added, inpututil.IsGamepadJustDisconnected)
	in.focused = ebiten.IsFocused()
	g.update(in)
	return nil
}

// update advances whatever is on the screen by one tick.
func (g *Game) update(in buttons) {
	lostFocus := g.focused && !in.focused
	g.focused = in.focused
	g.canSwap = g.second >= firstGamepad && in.pad != noDevice && !in.missingPad
	if g.paused {
		g.controls.wait(in.play[:])
		g.lostGamepad = g.lostGamepad || in.lostGamepad
		g.swapped = g.swapped && !in.lostGamepad
	}
	switch {
	case g.help != nil:
		if g.help.update(in) {
			g.help = nil
		}
	case g.title != nil:
		switch g.title.update(in) {
		case titlePlay:
			g.openMenu(g.title.teams[0], g.title.teams[1], g.seed)
		case titleHelp:
			g.help = &help{}
		}
	case g.menu != nil:
		g.second = join(g.second, in)
		switch g.menu.update(in) {
		case menuPlay:
			g.start(g.menu.team(0), g.menu.team(1), g.seed)
			g.paused, g.lostGamepad = in.missingPad, in.missingPad
		case menuLeave:
			g.openTitle(g.menu.team(0), g.menu.team(1), g.seed)
		}
	case g.paused:
		switch {
		case in.start:
			g.paused, g.lostGamepad, g.swapped = false, false, false
		case in.back:
			g.openMenu(g.match.Teams[0], g.match.Teams[1], g.seed+1)
		case in.anyone().Lunge:
			g.help = &help{}
		case in.anyone().Pass && g.canSwap:
			// Gamepads that reconnect can't be told apart, so people sort it out.
			g.second, in.pad = in.pad, g.second
			in.usedPad = true
			g.swapped = !g.swapped
		}
	case !g.over() && (in.start || in.back || lostFocus || in.lostGamepad):
		g.controls.wait(in.play[:])
		g.paused, g.lostGamepad = true, in.lostGamepad
	case !g.over():
		g.step(in.play[0], in.play[1])
	case in.start:
		g.restart()
		g.paused, g.lostGamepad = in.missingPad, in.missingPad
	case in.back:
		g.openMenu(g.match.Teams[0], g.match.Teams[1], g.seed+1)
	}

	// Remember use until the assigned gamepad changes. If the second person
	// has the keyboard, the first needs the gamepad from the start.
	if in.usedPad || g.second == keyboard {
		g.firstPad = in.pad
	} else if in.pad != g.firstPad {
		g.firstPad = noDevice
	}
}

// step advances the game by one tick with an input for each person.
func (g *Game) step(people ...sim.Input) {
	g.match.Step(g.controls.next(g.match, people))
	g.controls.update(g.match)
	g.camera.follow(g.match.Disc.Pos)
	g.blast.ticks = max(0, g.blast.ticks-1)
	if n := g.match.Explosions; n != g.blast.seen {
		g.blast = blast{seen: n, ticks: blastTicks}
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

// fit returns the scale at which the internal screen fits a window, and the
// position that centres it. The scale is the largest whole multiple, because
// others make pixels uneven, unless even the original size is too large.
func fit(width, height int) (scale, x, y float64) {
	w, h := float64(width), float64(height)
	scale = min(w/ScreenWidth, h/ScreenHeight)
	if scale > 1 {
		scale = math.Floor(scale)
	}
	return scale, math.Floor((w - ScreenWidth*scale) / 2), math.Floor((h - ScreenHeight*scale) / 2)
}

// DrawFinalScreen draws the internal screen as fit says.
func (g *Game) DrawFinalScreen(screen ebiten.FinalScreen, offscreen *ebiten.Image, geoM ebiten.GeoM) {
	b := screen.Bounds()
	scale, x, y := fit(b.Dx(), b.Dy())

	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	if scale < 1 {
		// Leaving out whole pixels would make text unreadable.
		op.Filter = ebiten.FilterLinear
	}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	screen.DrawImage(offscreen, op)
}
