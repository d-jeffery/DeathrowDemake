package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"deathrowdemake/internal/sim"
)

// effect is what a key or button should do when it goes down, and for as long as
// it stays down.
type effect struct{ press, hold reading }

var (
	left  = lasting(sim.Input{Move: sim.Vec{X: -1}})
	right = lasting(sim.Input{Move: sim.Vec{X: 1}})
	up    = lasting(sim.Input{Move: sim.Vec{Y: -1}})
	down  = lasting(sim.Input{Move: sim.Vec{Y: 1}})
	shoot = lasting(sim.Input{Shoot: true})
	block = lasting(sim.Input{Block: true})
	pass  = effect{press: reading{in: sim.Input{Pass: true}}}
	lunge = effect{press: reading{in: sim.Input{Lunge: true}}}
	start = effect{press: reading{start: true}}
	back  = effect{press: reading{back: true}}
)

func lasting(in sim.Input) effect { return effect{reading{in: in}, reading{in: in}} }

// The controls as the README lists them, on purpose not taken from passButton
// and the others. All other keys and buttons should do nothing.
var (
	keyEffects = map[ebiten.Key]effect{
		ebiten.KeyA: left, ebiten.KeyArrowLeft: left,
		ebiten.KeyD: right, ebiten.KeyArrowRight: right,
		ebiten.KeyW: up, ebiten.KeyArrowUp: up,
		ebiten.KeyS: down, ebiten.KeyArrowDown: down,
		ebiten.KeyJ: pass, ebiten.KeyZ: pass,
		ebiten.KeyK: shoot, ebiten.KeyX: shoot,
		ebiten.KeyL: lunge, ebiten.KeyC: lunge,
		ebiten.KeyI: block, ebiten.KeyV: block,
		ebiten.KeyEnter:  start,
		ebiten.KeyEscape: back, ebiten.KeyBackspace: back,
	}
	buttonEffects = map[ebiten.StandardGamepadButton]effect{
		ebiten.StandardGamepadButtonLeftLeft:    left,
		ebiten.StandardGamepadButtonLeftRight:   right,
		ebiten.StandardGamepadButtonLeftTop:     up,
		ebiten.StandardGamepadButtonLeftBottom:  down,
		ebiten.StandardGamepadButtonRightBottom: pass,  // A
		ebiten.StandardGamepadButtonRightLeft:   shoot, // X
		ebiten.StandardGamepadButtonRightTop:    lunge, // Y
		ebiten.StandardGamepadButtonRightRight:  block, // B
		ebiten.StandardGamepadButtonCenterRight: start,
		ebiten.StandardGamepadButtonCenterLeft:  back,
	}
)

// checkEffects tries every key or button up to last on its own.
func checkEffects[B ~int](t *testing.T, last B, effects map[B]effect, d device, read func(presses[B]) reading) {
	for b := B(0); b <= last; b++ {
		want := effects[b]
		want.press.device, want.hold.device = d, d
		if got := read(presses[B]{held: []B{b}, new: []B{b}}); got != want.press {
			t.Errorf("pressing %v: %+v, want %+v", b, got, want.press)
		}
		if got := read(presses[B]{held: []B{b}}); got != want.hold {
			t.Errorf("holding %v: %+v, want %+v", b, got, want.hold)
		}
	}
}

func TestKeys(t *testing.T) {
	checkEffects(t, ebiten.KeyMax, keyEffects, keyboard, keyboardReading)
}

func TestGamepadButtons(t *testing.T) {
	checkEffects(t, ebiten.StandardGamepadButtonMax, buttonEffects, gamepad(3),
		func(p presses[ebiten.StandardGamepadButton]) reading {
			return gamepadReading(3, gamepadState{presses: p})
		})
}

func TestSeveralKeys(t *testing.T) {
	for _, tt := range []struct {
		name string
		held []ebiten.Key
		want sim.Input
	}{
		{"left and right", []ebiten.Key{ebiten.KeyA, ebiten.KeyD}, sim.Input{}},
		{"up and down", []ebiten.Key{ebiten.KeyArrowUp, ebiten.KeyS}, sim.Input{}},
		{"both keys for right", []ebiten.Key{ebiten.KeyD, ebiten.KeyArrowRight}, sim.Input{Move: sim.Vec{X: 1}}},
		{"up and right while charging", []ebiten.Key{ebiten.KeyW, ebiten.KeyD, ebiten.KeyK},
			sim.Input{Move: sim.Vec{X: 1, Y: -1}, Shoot: true}},
	} {
		if got := keyboardReading(presses[ebiten.Key]{held: tt.held}).in; got != tt.want {
			t.Errorf("%s: %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

func TestStick(t *testing.T) {
	const padRight = ebiten.StandardGamepadButtonLeftRight
	for _, tt := range []struct {
		name  string
		stick sim.Vec
		held  []ebiten.StandardGamepadButton
		want  sim.Vec
	}{
		{"in the dead zone", sim.Vec{X: 0.19}, nil, sim.Vec{}},
		{"in the dead zone diagonally", sim.Vec{X: -0.14, Y: 0.14}, nil, sim.Vec{}},
		{"just outside", sim.Vec{Y: -0.21}, nil, sim.Vec{Y: -0.21}},
		{"just outside diagonally", sim.Vec{X: 0.15, Y: 0.15}, nil, sim.Vec{X: 0.15, Y: 0.15}},
		{"full", sim.Vec{X: -1, Y: 0.5}, nil, sim.Vec{X: -1, Y: 0.5}},
		{"D-pad with the stick at rest", sim.Vec{X: 0.1, Y: 0.1}, []ebiten.StandardGamepadButton{padRight}, sim.Vec{X: 1}},
		{"D-pad against the stick", sim.Vec{X: -1}, []ebiten.StandardGamepadButton{padRight}, sim.Vec{}},
	} {
		pad := gamepadState{presses[ebiten.StandardGamepadButton]{held: tt.held}, tt.stick}
		if got := gamepadReading(0, pad).in; got != (sim.Input{Move: tt.want}) {
			t.Errorf("%s: %+v, want only a move of %v", tt.name, got, tt.want)
		}
	}
}

// Screens name the buttons as the README does.
func TestButtonNames(t *testing.T) {
	for _, tt := range []struct {
		button        action
		keys, gamepad string
	}{
		{passButton, "J or Z", "A"},
		{shootButton, "K or X", "X"},
		{lungeButton, "L or C", "Y"},
		{blockButton, "I or V", "B"},
	} {
		if tt.button.keyNames() != tt.keys || tt.button.buttonName != tt.gamepad {
			t.Errorf("%s and %s, want %s and %s", tt.button.keyNames(), tt.button.buttonName, tt.keys, tt.gamepad)
		}
	}
}
