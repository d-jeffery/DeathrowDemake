package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"deathrowdemake/internal/ai"
	"deathrowdemake/internal/sim"
)

const (
	humanTeam     = 0
	stickDeadZone = 0.2
)

// controls decides which player the human drives and builds each tick's
// inputs. The AI plays everyone else.
type controls struct {
	brain *ai.Brain
	// player is the index of the human-controlled player.
	player int
	inputs []sim.Input
	// shootHeld is whether shoot was held on the previous tick.
	shootHeld bool
}

// next returns one input per player for the coming tick. Without the disc, the
// human's pass button switches player and the shoot button lunges.
func (c *controls) next(m *sim.Match, human sim.Input) []sim.Input {
	if m.Disc.Holder != c.player {
		if human.Pass {
			c.player = switchTarget(m, c.player)
			human.Pass = false
		}
		human.Lunge = human.Shoot && !c.shootHeld
	}
	c.shootHeld = human.Shoot

	if len(c.inputs) != len(m.Players) {
		c.inputs = make([]sim.Input, len(m.Players))
	}
	c.brain.Inputs(m, c.player, c.inputs)
	c.inputs[c.player] = human
	return c.inputs
}

// switchTarget picks the teammate nearest the disc, other than current. It
// returns current if no teammate can act.
func switchTarget(m *sim.Match, current int) int {
	best, bestDist := current, math.Inf(1)
	for i := range m.Players {
		p := &m.Players[i]
		if i == current || p.Team != humanTeam || !p.CanAct() {
			continue
		}
		if d := p.Pos.Sub(m.Disc.Pos).Len(); d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

// update moves control to a teammate who has gained the disc.
func (c *controls) update(m *sim.Match) {
	if h := m.Disc.Holder; h != sim.NoPlayer && m.Players[h].Team == humanTeam {
		c.player = h
	}
}

// readInput merges the keyboard and the first gamepad with a standard layout.
// controls.next works out what the buttons mean.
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
