package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"deathrowdemake/internal/sim"
)

const (
	humanTeam     = 0
	stickDeadZone = 0.2
	// standInHold is how long an opponent keeps the disc before shooting.
	standInHold = 1 * sim.TicksPerSecond
)

// controls decides which player the human drives and builds each tick's
// inputs.
type controls struct {
	// player is the index of the human-controlled player.
	player int
	inputs []sim.Input
	// opponentHeld counts the ticks an opponent has had the disc.
	opponentHeld int
}

// next returns one input per player for the coming tick.
func (c *controls) next(m *sim.Match, human sim.Input) []sim.Input {
	if len(c.inputs) != len(m.Players) {
		c.inputs = make([]sim.Input, len(m.Players))
	}
	clear(c.inputs)
	c.inputs[c.player] = human

	// Stand-in until there is AI: an opponent with the disc taps shoot after a
	// moment. Otherwise they would keep it forever.
	if h := m.Disc.Holder; h != sim.NoPlayer && m.Players[h].Team != humanTeam {
		c.opponentHeld++
		c.inputs[h].Shoot = c.opponentHeld == standInHold
	} else {
		c.opponentHeld = 0
	}
	return c.inputs
}

// update moves control to a teammate who has gained the disc.
func (c *controls) update(m *sim.Match) {
	if h := m.Disc.Holder; h != sim.NoPlayer && m.Players[h].Team == humanTeam {
		c.player = h
	}
}

// readInput merges the keyboard and the first gamepad with a standard layout.
func readInput() sim.Input {
	var in sim.Input
	if anyPressed(ebiten.KeyA, ebiten.KeyArrowLeft) {
		in.Move.X--
	}
	if anyPressed(ebiten.KeyD, ebiten.KeyArrowRight) {
		in.Move.X++
	}
	if anyPressed(ebiten.KeyW, ebiten.KeyArrowUp) {
		in.Move.Y--
	}
	if anyPressed(ebiten.KeyS, ebiten.KeyArrowDown) {
		in.Move.Y++
	}
	// Pass only on the press, so that holding the button does not pass again
	// as soon as control moves to the receiver.
	in.Pass = inpututil.IsKeyJustPressed(ebiten.KeyJ) || inpututil.IsKeyJustPressed(ebiten.KeyZ)
	in.Shoot = anyPressed(ebiten.KeyK, ebiten.KeyX)

	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		x := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		if math.Hypot(x, y) > stickDeadZone {
			in.Move.X += x
			in.Move.Y += y
		}
		in.Pass = in.Pass || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom)
		in.Shoot = in.Shoot || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonRightLeft)
		break
	}
	return in
}

func anyPressed(keys ...ebiten.Key) bool {
	for _, k := range keys {
		if ebiten.IsKeyPressed(k) {
			return true
		}
	}
	return false
}
