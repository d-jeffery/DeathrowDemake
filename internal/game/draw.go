package game

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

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
	barColor     = color.RGBA{0x10, 0x14, 0x20, 0xff}
	healthColor  = color.RGBA{0x68, 0xd0, 0x58, 0xff}
	facingColor  = color.RGBA{0xf8, 0xf8, 0xf8, 0xff}
	discColor    = color.RGBA{0xe8, 0xe8, 0xe0, 0xff}
	chargedColor = color.RGBA{0x20, 0xf8, 0x38, 0xff}

	sparkColors = [2]color.RGBA{chargedColor, facingColor}

	// personColors mark who controls which player.
	personColors = [maxPeople]color.RGBA{markerColor, {0xe8, 0x78, 0xf8, 0xff}}

	teamColors = [2]color.RGBA{{0xd8, 0x40, 0x48, 0xff}, {0x48, 0x80, 0xe8, 0xff}}
	dimColors  = [2]color.RGBA{{0x70, 0x30, 0x40, 0xff}, {0x30, 0x48, 0x80, 0xff}}
)

const (
	// aimSpacing is the distance between dots of the trajectory line.
	aimSpacing = 8
	// markerMargin keeps the controlled player's marker on the screen.
	markerMargin = 6
)

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(floorColor)
	switch {
	case g.help != nil:
		g.help.draw(screen)
		return
	case g.title != nil:
		g.title.draw(screen)
		return
	case g.menu != nil:
		g.drawMenu(screen)
		return
	}
	g.drawCourt(screen)
	g.drawAim(screen)
	for i := range g.match.Players {
		if g.controls.personAt(i) == nobody {
			g.drawPlayer(screen, i)
		}
	}
	for _, p := range g.controls.people { // on top of the others
		g.drawPlayer(screen, p.player)
	}
	for k, p := range g.controls.people {
		if !g.match.Players[p.player].Out {
			g.drawMarker(screen, p.player, personColors[k])
		}
	}
	g.drawBlast(screen)
	g.drawDisc(screen)

	g.drawText(screen)
}

const (
	glyphWidth = 6

	// The announcement's panel sits just above the centre spot, where the disc
	// lies during a countdown.
	panelMinWidth = 84
	panelHeight   = 34
	panelLine     = 14
	panelY        = ScreenHeight/2 - 46
)

// drawText shows the score, the clock and announcements.
func (g *Game) drawText(screen *ebiten.Image) {
	m := g.match
	title, detail := announcement(m)
	extra := ""
	if g.paused {
		title, detail = "Paused", pauseHelp
		if g.lostGamepad {
			title = "Paused (gamepad disconnected)"
		}
		extra = g.swapHint()
	}
	if title != "" {
		// Drawn before any text, so that shapes and text each stay in one batch.
		width := float32(max(panelMinWidth, glyphWidth*(max(len(title), len(detail))+3)))
		height := float32(panelHeight)
		if extra != "" {
			height += panelLine
		}
		vector.FillRect(screen, (ScreenWidth-width)/2, panelY, width, height, barColor, false)
	}
	home := fmt.Sprintf("%s %d", m.Teams[0].Name, m.Score[0])
	ebitenutil.DebugPrintAt(screen, home, ScreenWidth/2-glyphWidth*(len(home)+1), 4)
	ebitenutil.DebugPrintAt(screen, "-", ScreenWidth/2-glyphWidth/2, 4)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d %s", m.Score[1], m.Teams[1].Name), ScreenWidth/2+glyphWidth, 4)
	printCentred(screen, fmt.Sprintf("Round %d  %s", m.Round, clockText(m.Clock)), 18)
	printCentred(screen, title, panelY+2)
	printCentred(screen, detail, panelY+2+panelLine)
	printCentred(screen, extra, panelY+2+2*panelLine)
}

var pauseHelp = "Enter/Start: resume  Esc/Back: menu  " + lungeButton.name() + ": help"

// swapHint returns the pause screen's line about swapping gamepads. It is empty
// if there is nothing to swap.
func (g *Game) swapHint() string {
	switch {
	case !g.canSwap:
		return ""
	case g.swapped:
		return "Gamepads swapped. " + passButton.name() + ": swap back"
	}
	return passButton.name() + ": swap gamepads"
}

// announcement returns the two lines to show over the court between rounds and
// after the match. They are empty during play.
func announcement(m *sim.Match) (title, detail string) {
	switch {
	case m.Over:
		return resultText(m), "Enter/Start: rematch   Esc/Back: menu"
	case m.Break > 0:
		title = fmt.Sprintf("Round %d", m.Round)
		if m.Round == sim.Rounds {
			title = "Final round"
		}
		return title, strconv.Itoa(secondsLeft(m.Break))
	}
	return "", ""
}

func printCentred(screen *ebiten.Image, text string, y int) {
	ebitenutil.DebugPrintAt(screen, text, (ScreenWidth-glyphWidth*len(text))/2, y)
}

// secondsLeft rounds up, so that 0 only shows once time has run out.
func secondsLeft(ticks int) int {
	return (ticks + sim.TicksPerSecond - 1) / sim.TicksPerSecond
}

// clockText formats ticks as minutes and seconds.
func clockText(ticks int) string {
	seconds := secondsLeft(ticks)
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func resultText(m *sim.Match) string {
	if m.Winner == sim.NoTeam {
		return "Draw"
	}
	text := m.Teams[m.Winner].Name + " win"
	for i := range m.Players {
		if m.Players[i].Team != m.Winner && !m.Players[i].Out {
			return text
		}
	}
	return text + " by knockout"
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

// drawAim shows where a carrier's shot would go if a person controls them.
func (g *Game) drawAim(screen *ebiten.Image) {
	holder := g.match.Disc.Holder
	if holder == sim.NoPlayer {
		return
	}
	k := g.controls.personAt(holder)
	if k == nobody {
		return
	}
	step := g.match.Players[holder].Facing.Scale(aimSpacing)
	for p := g.match.Disc.Pos.Add(step); p.X > 0 && p.X < sim.CourtWidth && p.Y > 0 && p.Y < sim.CourtHeight; p = p.Add(step) {
		x, y := g.camera.toScreen(p)
		vector.FillRect(screen, x-1, y-1, 2, 2, personColors[k], false)
	}
}

func (g *Game) drawPlayer(screen *ebiten.Image, i int) {
	p := &g.match.Players[i]
	if p.Out {
		return
	}
	x, y := g.camera.toScreen(p.Pos)

	const barWidth = 14
	vector.FillRect(screen, x-barWidth/2, y-14, barWidth, 2, barColor, false)
	left := float32((p.Health*barWidth + sim.MaxHealth - 1) / sim.MaxHealth)
	vector.FillRect(screen, x-barWidth/2, y-14, left, 2, healthColor, false)

	if g.flashes[i].ticks > 0 {
		vector.FillCircle(screen, x, y, sim.PlayerRadius, facingColor, false)
		return
	}
	if !p.CanAct() {
		vector.FillCircle(screen, x, y, sim.PlayerRadius, dimColors[p.Team], false)
		return
	}
	radius := float32(sim.PlayerRadius)
	if p.Roll > 0 {
		radius -= 3 // curled up
	}
	if p.Lunge > 0 || p.Roll > 0 {
		// A trail that shrinks away behind the player.
		for i := 2; i >= 1; i-- {
			tx, ty := g.camera.toScreen(p.Pos.Sub(p.Facing.Scale(float64(i) * sim.PlayerRadius)))
			vector.FillCircle(screen, tx, ty, float32(sim.PlayerRadius-2*i), dimColors[p.Team], false)
		}
	}
	vector.FillCircle(screen, x, y, radius, teamColors[p.Team], false)
	if p.Blocking {
		// A shield across the front.
		across := sim.Vec{X: -p.Facing.Y, Y: p.Facing.X}
		front := p.Pos.Add(p.Facing.Scale(sim.PlayerRadius + 3))
		x1, y1 := g.camera.toScreen(front.Add(across.Scale(8)))
		x2, y2 := g.camera.toScreen(front.Sub(across.Scale(8)))
		vector.StrokeLine(screen, x1, y1, x2, y2, 3, facingColor, false)
	}
	if p.Striking() {
		// A fist close by, or a larger foot further out.
		out, size := 11.0, float32(4)
		if p.Attack == sim.Kick {
			out, size = 15, 6
		}
		sx, sy := g.camera.toScreen(p.Pos.Add(p.Facing.Scale(out)))
		vector.FillRect(screen, sx-size/2, sy-size/2, size, size, facingColor, false)
	}
	x, y = g.camera.toScreen(p.Pos.Add(p.Facing.Scale(sim.PlayerRadius / 2)))
	vector.FillRect(screen, x-1, y-1, 3, 3, facingColor, false)
}

// drawMarker rings a player whom a person controls. The ring stays at the screen's edge
// when the player is outside the view.
func (g *Game) drawMarker(screen *ebiten.Image, i int, c color.Color) {
	p := &g.match.Players[i]
	if p.Out {
		return
	}
	x, y := g.camera.toScreen(p.Pos)
	x = max(markerMargin, min(x, ScreenWidth-markerMargin))
	y = max(markerMargin, min(y, ScreenHeight-markerMargin))
	vector.StrokeCircle(screen, x, y, sim.PlayerRadius+2, 1, c, false)
}

// drawBlast shows a Deathrow going off: a flash, a growing ring and sparks.
func (g *Game) drawBlast(screen *ebiten.Image) {
	if g.blast.ticks == 0 {
		return
	}
	age := blastTicks - g.blast.ticks
	left := float32(g.blast.ticks) / blastTicks
	x, y := g.camera.toScreen(g.match.ExplosionPos)

	vector.StrokeCircle(screen, x, y, float32(8+2*age), 1+3*left, chargedColor, false)
	const sparks = 12
	for i := range sparks {
		// Every other spark is slower, so that they spread out.
		angle := 2 * math.Pi * (float64(i) + 0.5) / sparks
		out := float64(age) * (1.6 + 1.4*float64(i%2))
		sx, sy := g.camera.toScreen(g.match.ExplosionPos.Add(sim.Vec{X: math.Cos(angle), Y: math.Sin(angle)}.Scale(6 + out)))
		size := 1 + float32(math.Round(float64(3*left)))
		vector.FillRect(screen, sx-size/2, sy-size/2, size, size, sparkColors[i%2], false)
	}
	if age < 6 {
		vector.FillCircle(screen, x, y, float32(16-2*age), facingColor, false)
	}
}

func (g *Game) drawDisc(screen *ebiten.Image) {
	d := &g.match.Disc
	if d.Eject/4%2 == 1 {
		return // blink while nobody can touch it
	}
	charge, full := 0.0, -1 // full counts the ticks at full charge
	if d.Deathrow {
		charge, full = 1, sim.RoundTicks-g.match.Clock
	} else if d.Holder != sim.NoPlayer {
		held := g.match.Players[d.Holder].Charge
		charge, full = min(float64(held)/sim.FullCharge, 1), held-sim.FullCharge
	}
	x, y := g.camera.toScreen(d.Pos)
	if r := pulseRadius(full); r > 0 {
		vector.StrokeCircle(screen, x, y, r, 1, chargedColor, false)
	}
	vector.FillCircle(screen, x, y, sim.DiscRadius, mix(discColor, chargedColor, charge), false)
}

// pulseRadius is the size of the ring around a fully charged disc after the
// given ticks at full charge, or 0 without one.
func pulseRadius(ticks int) float32 {
	const period = sim.TicksPerSecond / 4
	if ticks < 0 {
		return 0
	}
	return sim.DiscRadius * (1 + float32(ticks%period+1)/period)
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	ch := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t) }
	return color.RGBA{ch(a.R, b.R), ch(a.G, b.G), ch(a.B, b.B), 0xff}
}
