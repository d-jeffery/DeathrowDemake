package game

import (
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"deathrowdemake/internal/sim"
)

const stickDeadZone = 0.2

// presses is which keys or buttons are down, and which of those went down this
// tick.
type presses[B comparable] struct{ held, new []B }

func (p presses[B]) anyHeld(bs ...B) bool { return containsAny(p.held, bs) }

func (p presses[B]) anyNew(bs ...B) bool { return containsAny(p.new, bs) }

func containsAny[B comparable](all, wanted []B) bool {
	return slices.ContainsFunc(wanted, func(b B) bool { return slices.Contains(all, b) })
}

// gamepadState is what is pressed on a gamepad, and where its left stick is.
type gamepadState struct {
	presses[ebiten.StandardGamepadButton]
	stick sim.Vec
}

// standardGamepads keeps the gamepads whose buttons Ebitengine knows.
func standardGamepads(ids []ebiten.GamepadID) []ebiten.GamepadID {
	return slices.DeleteFunc(ids, func(id ebiten.GamepadID) bool { return !ebiten.IsStandardGamepadLayoutAvailable(id) })
}

// readDevices asks Ebitengine what is pressed, which needs a window. What that
// means belongs in keyboardReading and gamepadReading, which tests can call.
func readDevices(pads []ebiten.GamepadID) []reading {
	readings := []reading{keyboardReading(presses[ebiten.Key]{
		held: inpututil.AppendPressedKeys(nil),
		new:  inpututil.AppendJustPressedKeys(nil),
	})}
	for _, id := range pads {
		readings = append(readings, gamepadReading(id, gamepadState{
			presses: presses[ebiten.StandardGamepadButton]{
				held: inpututil.AppendPressedStandardGamepadButtons(id, nil),
				new:  inpututil.AppendJustPressedStandardGamepadButtons(id, nil),
			},
			stick: sim.Vec{
				X: ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal),
				Y: ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical),
			},
		}))
	}
	return readings
}

// keyboardReading and gamepadReading turn the state of one device into a
// reading. controls.next works out what the buttons do in a match.
func keyboardReading(keys presses[ebiten.Key]) reading {
	return reading{
		device: keyboard,
		in: sim.Input{
			Move: direction(
				keys.anyHeld(ebiten.KeyA, ebiten.KeyArrowLeft),
				keys.anyHeld(ebiten.KeyD, ebiten.KeyArrowRight),
				keys.anyHeld(ebiten.KeyW, ebiten.KeyArrowUp),
				keys.anyHeld(ebiten.KeyS, ebiten.KeyArrowDown),
			),
			// Pass only on the press, so that holding the button does not pass
			// again as soon as control moves to the receiver.
			Pass:  keys.anyNew(passButton.keys[:]...),
			Shoot: keys.anyHeld(shootButton.keys[:]...),
			Lunge: keys.anyNew(lungeButton.keys[:]...),
			Block: keys.anyHeld(blockButton.keys[:]...),
		},
		start: keys.anyNew(ebiten.KeyEnter),
		back:  keys.anyNew(ebiten.KeyEscape, ebiten.KeyBackspace),
	}
}

func gamepadReading(id ebiten.GamepadID, pad gamepadState) reading {
	move := direction(
		pad.anyHeld(ebiten.StandardGamepadButtonLeftLeft),
		pad.anyHeld(ebiten.StandardGamepadButtonLeftRight),
		pad.anyHeld(ebiten.StandardGamepadButtonLeftTop),
		pad.anyHeld(ebiten.StandardGamepadButtonLeftBottom),
	)
	if math.Hypot(pad.stick.X, pad.stick.Y) > stickDeadZone {
		move = move.Add(pad.stick)
	}
	return reading{
		device: gamepad(id),
		in: sim.Input{
			Move:  move,
			Pass:  pad.anyNew(passButton.button),
			Shoot: pad.anyHeld(shootButton.button),
			Lunge: pad.anyNew(lungeButton.button),
			Block: pad.anyHeld(blockButton.button),
		},
		start: pad.anyNew(ebiten.StandardGamepadButtonCenterRight),
		back:  pad.anyNew(ebiten.StandardGamepadButtonCenterLeft),
	}
}

// direction adds up the directions held, so that opposite ones cancel out.
func direction(left, right, up, down bool) (d sim.Vec) {
	if left {
		d.X--
	}
	if right {
		d.X++
	}
	if up {
		d.Y--
	}
	if down {
		d.Y++
	}
	return d
}
