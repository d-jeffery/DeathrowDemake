package game

import (
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"deathrowdemake/internal/ai"
	"deathrowdemake/internal/sim"
)

const stickDeadZone = 0.2

// maxPeople is how many humans can play at once.
const maxPeople = 2

// controls decides which players the humans drive and builds each tick's
// inputs. The AI plays everyone else.
type controls struct {
	brain *ai.Brain
	// people holds each person at the index of the team they play for.
	people []person
	inputs []sim.Input
}

// nobody stands for no index in controls.people.
const nobody = -1

// person is a human playing on a team.
type person struct {
	// player is the index of the player they control. That one is only ever out
	// once the whole team is, which ends the match.
	player int
	// shootHeld is whether shoot was held on the previous tick.
	shootHeld bool
	// blockHeld is the same for block. blockStale means that it has been held
	// since before the person could use it, so that it does nothing until they
	// let go.
	blockHeld, blockStale bool
}

// take gives the person another player. A block button they are holding would
// make that one roll at once.
func (p *person) take(player int) {
	if player != p.player {
		p.player = player
		p.blockStale = p.blockHeld
	}
}

// newControls puts the first person on the home team, and the second, if there
// are two, on the away team.
func newControls(seed uint64, people int) controls {
	c := controls{brain: ai.New(seed)}
	for team := range people {
		c.people = append(c.people, person{player: team * sim.TeamSize})
	}
	return c
}

// personAt returns the index in people of whoever controls the player.
func (c *controls) personAt(player int) int {
	for k := range c.people {
		if c.people[k].player == player {
			return k
		}
	}
	return nobody
}

// next returns one input per player for the coming tick, given one per person.
// Without the disc, the pass button switches player and the shoot button
// attacks.
func (c *controls) next(m *sim.Match, people []sim.Input) []sim.Input {
	var driven []int
	for k := range c.people {
		p, in := &c.people[k], &people[k]
		p.blockHeld = in.Block
		if m.Disc.Holder != p.player {
			if in.Pass {
				p.take(c.switchTarget(m, k))
				in.Pass = false
			}
			in.Attack = in.Shoot && !p.shootHeld
		}
		p.shootHeld = in.Shoot
		p.blockStale = p.blockStale && in.Block
		in.Block = in.Block && !p.blockStale
		driven = append(driven, p.player)
	}

	if len(c.inputs) != len(m.Players) {
		c.inputs = make([]sim.Input, len(m.Players))
	}
	c.brain.Inputs(m, driven, c.inputs)
	for k, p := range c.people {
		c.inputs[p.player] = people[k]
	}
	return c.inputs
}

// wait stands in for next while the match is paused. It keeps a shoot or block
// button pressed meanwhile from doing anything once play resumes.
func (c *controls) wait(people []sim.Input) {
	for k := range c.people {
		p, in := &c.people[k], people[k]
		p.shootHeld = in.Shoot
		p.blockStale = in.Block && (p.blockStale || !p.blockHeld)
		p.blockHeld = in.Block
	}
}

// switchTarget picks the teammate nearest the disc for person k. It returns their
// current player if no teammate can act.
func (c *controls) switchTarget(m *sim.Match, k int) int {
	current := c.people[k].player
	best, bestDist := current, math.Inf(1)
	for i := range m.Players {
		p := &m.Players[i]
		if i == current || p.Team != k || !p.CanAct() {
			continue
		}
		if d := p.Pos.Sub(m.Disc.Pos).Len(); d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

// update moves people away from players who have been knocked out, and has them
// take over a teammate who has gained the disc.
func (c *controls) update(m *sim.Match) {
	for k := range c.people {
		p := &c.people[k]
		if !m.Players[p.player].Out {
			continue
		}
		p.take(c.switchTarget(m, k))
		if !m.Players[p.player].Out {
			continue
		}
		// Nobody can act right now, so take anyone still in.
		for i := range m.Players {
			if m.Players[i].Team == k && !m.Players[i].Out {
				p.take(i)
				break
			}
		}
	}
	if h := m.Disc.Holder; h != sim.NoPlayer && m.Players[h].Team < len(c.people) {
		c.people[m.Players[h].Team].take(h)
	}
}

// device is something a person plays on: the keyboard or a gamepad.
type device int

const (
	noDevice device = iota
	keyboard
	firstGamepad
)

func gamepad(id ebiten.GamepadID) device { return firstGamepad + device(id) }

// action is a button of the game: two keys and a gamepad button that all do the
// same. Screens take the names they show from it.
type action struct {
	keys   [2]ebiten.Key
	button ebiten.StandardGamepadButton
	// buttonName is what Xbox gamepads call the button.
	buttonName string
}

var (
	passButton  = action{[2]ebiten.Key{ebiten.KeyJ, ebiten.KeyZ}, ebiten.StandardGamepadButtonRightBottom, "A"}
	shootButton = action{[2]ebiten.Key{ebiten.KeyK, ebiten.KeyX}, ebiten.StandardGamepadButtonRightLeft, "X"}
	lungeButton = action{[2]ebiten.Key{ebiten.KeyL, ebiten.KeyC}, ebiten.StandardGamepadButtonRightTop, "Y"}
	blockButton = action{[2]ebiten.Key{ebiten.KeyI, ebiten.KeyV}, ebiten.StandardGamepadButtonRightRight, "B"}
)

// name is one key and the gamepad button, for short hints.
func (a action) name() string { return a.keys[0].String() + " or " + a.buttonName }

func (a action) keyNames() string { return a.keys[0].String() + " or " + a.keys[1].String() }

// reading is what is pressed on one device.
type reading struct {
	device      device
	in          sim.Input
	start, back bool
}

// buttons is what is being pressed: play for the match, one per person, and the
// rest for the menu, pausing and the end of a match. start, back and join last a
// single tick per press.
type buttons struct {
	play        [maxPeople]sim.Input
	start, back bool
	// join is the device whose lunge button was pressed, which joins in the menu.
	join device
	// gamepads is how many are connected.
	gamepads int
	// pad is the first person's gamepad, and usedPad says if they used it this tick.
	pad     device
	usedPad bool
	// lostGamepad is true only on the tick a gamepad in use disconnects.
	lostGamepad bool
	// missingPad is true for as long as someone has nothing to play on, because
	// their gamepad isn't connected.
	missingPad bool
	// focused is whether the game's window has the focus.
	focused bool
}

func readDevices(pads []ebiten.GamepadID) []reading {
	readings := []reading{{
		device: keyboard,
		in:     readKeyboard(),
		start:  inpututil.IsKeyJustPressed(ebiten.KeyEnter),
		back:   inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace),
	}}
	for _, id := range pads {
		readings = append(readings, reading{
			device: gamepad(id),
			in:     readGamepad(id),
			start:  inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonCenterRight),
			back:   inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonCenterLeft),
		})
	}
	return readings
}

// sample checks the old gamepad numbers for a loss before assigning this
// tick's input to the people now playing on each device.
func (g *Game) sample(readings []reading, added []ebiten.GamepadID, justDisconnected func(ebiten.GamepadID) bool) buttons {
	lost := func(d device) bool {
		return d >= firstGamepad && justDisconnected(ebiten.GamepadID(d-firstGamepad))
	}
	disconnected := lost(g.firstPad) || lost(g.second)
	g.second = replaceLost(g.second, readings, added)
	in := assign(readings, g.second)
	in.lostGamepad = disconnected
	return in
}

// anyone returns everybody's input as one, for screens that people share.
func (b buttons) anyone() sim.Input { return merge(b.play[0], b.play[1]) }

// confirm reports whether someone pressed a button that confirms a choice.
func (b buttons) confirm() bool { return b.start || b.anyone().Pass }

// assign gives the second person their device, and the first person the
// keyboard and the first gamepad, unless the second has it.
func assign(readings []reading, second device) buttons {
	var b buttons
	secondFound := false
	for _, r := range readings {
		b.start = b.start || r.start
		b.back = b.back || r.back
		if r.in.Lunge {
			b.join = r.device
		}
		if r.device != keyboard {
			b.gamepads++
		}
		switch {
		case r.device == second:
			b.play[1] = r.in
			secondFound = true
		case r.device == keyboard:
			b.play[0] = merge(b.play[0], r.in)
		case b.pad == noDevice:
			b.pad = r.device
			b.usedPad = r.start || r.back || r.in != (sim.Input{})
			b.play[0] = merge(b.play[0], r.in)
		}
	}
	b.missingPad = (second != noDevice && !secondFound) || (second == keyboard && b.pad == noDevice)
	return b
}

// merge combines two devices into one input.
func merge(a, b sim.Input) sim.Input {
	return sim.Input{
		Move:  a.Move.Add(b.Move),
		Pass:  a.Pass || b.Pass,
		Shoot: a.Shoot || b.Shoot,
		Lunge: a.Lunge || b.Lunge,
		Block: a.Block || b.Block,
	}
}

// replaceLost returns the gamepad that takes the place of d: the first one just
// connected if d is a gamepad that is gone, otherwise d itself. Without this, a
// second person whose gamepad reconnects would control the first one's player.
func replaceLost(d device, connected []reading, added []ebiten.GamepadID) device {
	if d < firstGamepad || len(added) == 0 {
		return d
	}
	for _, r := range connected {
		if r.device == d {
			return d
		}
	}
	return gamepad(added[0])
}

// standardGamepads keeps the gamepads whose buttons Ebitengine knows.
func standardGamepads(ids []ebiten.GamepadID) []ebiten.GamepadID {
	return slices.DeleteFunc(ids, func(id ebiten.GamepadID) bool { return !ebiten.IsStandardGamepadLayoutAvailable(id) })
}

// readKeyboard and readGamepad read one device. controls.next works out what
// the buttons mean.
func readKeyboard() sim.Input {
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
	in.Pass = slices.ContainsFunc(passButton.keys[:], inpututil.IsKeyJustPressed)
	in.Shoot = anyPressed(shootButton.keys[:]...)
	in.Lunge = slices.ContainsFunc(lungeButton.keys[:], inpututil.IsKeyJustPressed)
	in.Block = anyPressed(blockButton.keys[:]...)
	return in
}

func readGamepad(id ebiten.GamepadID) sim.Input {
	var in sim.Input
	x := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
	y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
	if math.Hypot(x, y) > stickDeadZone {
		in.Move = sim.Vec{X: x, Y: y}
	}
	if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftLeft) {
		in.Move.X--
	}
	if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftRight) {
		in.Move.X++
	}
	if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftTop) {
		in.Move.Y--
	}
	if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftBottom) {
		in.Move.Y++
	}
	in.Pass = inpututil.IsStandardGamepadButtonJustPressed(id, passButton.button)
	in.Shoot = ebiten.IsStandardGamepadButtonPressed(id, shootButton.button)
	in.Lunge = inpututil.IsStandardGamepadButtonJustPressed(id, lungeButton.button)
	in.Block = ebiten.IsStandardGamepadButtonPressed(id, blockButton.button)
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
