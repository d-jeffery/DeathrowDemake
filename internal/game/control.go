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
// inputs. The AI plays everyone else. Two people never drive the same player.
type controls struct {
	brain  *ai.Brain
	people []person
	inputs []sim.Input
	// holder is who had the disc after the previous tick.
	holder int
	// passer is the index in people of whoever threw the pass in the air, or
	// nobody.
	passer int
}

// nobody stands for no index in controls.people.
const nobody = -1

// person is a human playing on a team.
type person struct {
	team int
	// player is the index of the player they control. It is sim.NoPlayer once
	// they have none left to take over.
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

// newControls puts one person on each of the given teams.
func newControls(seed uint64, teams ...int) controls {
	c := controls{brain: ai.New(seed), holder: sim.NoPlayer, passer: nobody}
	for _, team := range teams {
		player := team * sim.TeamSize
		for c.personAt(player) != nobody {
			player++
		}
		c.people = append(c.people, person{team: team, player: player})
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
		p := &c.people[k]
		if p.player == sim.NoPlayer {
			continue
		}
		in := &people[k]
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
		if p.player != sim.NoPlayer {
			c.inputs[p.player] = people[k]
		}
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

// switchTarget picks the teammate of person k nearest the disc whom nobody
// controls. It returns their current player if no such teammate can act.
func (c *controls) switchTarget(m *sim.Match, k int) int {
	best, bestDist := c.people[k].player, math.Inf(1)
	for i := range m.Players {
		p := &m.Players[i]
		if p.Team != c.people[k].team || !p.CanAct() || c.personAt(i) != nobody {
			continue
		}
		if d := p.Pos.Sub(m.Disc.Pos).Len(); d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

// update moves people away from players who have been knocked out, and has
// someone take over a teammate who has gained the disc.
func (c *controls) update(m *sim.Match) {
	for k := range c.people {
		p := &c.people[k]
		if p.player == sim.NoPlayer || !m.Players[p.player].Out {
			continue
		}
		p.take(c.switchTarget(m, k))
		if !m.Players[p.player].Out {
			continue
		}
		// Nobody can act right now, so take anyone still in.
		p.player = sim.NoPlayer
		for i := range m.Players {
			if m.Players[i].Team == p.team && !m.Players[i].Out && c.personAt(i) == nobody {
				p.take(i)
				break
			}
		}
	}

	h := m.Disc.Holder
	if c.holder != h && c.holder != sim.NoPlayer && (h != sim.NoPlayer || m.Disc.State == sim.DiscPass) {
		c.passer = c.personAt(c.holder) // h is set if the pass arrived at once
	} else if h == sim.NoPlayer && m.Disc.State != sim.DiscPass {
		c.passer = nobody
	}
	if h != sim.NoPlayer {
		if c.personAt(h) == nobody {
			if k := c.takesOver(m, h); k != nobody {
				c.people[k].take(h)
			}
		}
		c.passer = nobody
	}
	c.holder = h
}

// takesOver picks who gets to control player i, who has just gained the disc:
// whoever passed it to them, or else the teammate whose player is nearest.
func (c *controls) takesOver(m *sim.Match, i int) int {
	team := m.Players[i].Team
	if c.passer != nobody && c.people[c.passer].team == team {
		return c.passer
	}
	best, bestDist := nobody, math.Inf(1)
	for k, p := range c.people {
		if p.team != team || p.player == sim.NoPlayer {
			continue
		}
		if d := m.Players[p.player].Pos.Sub(m.Players[i].Pos).Len(); d < bestDist {
			best, bestDist = k, d
		}
	}
	return best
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
	disconnected := lost(g.firstPad) || lost(g.second.device)
	g.second.device = replaceLost(g.second.device, readings, added)
	in := assign(readings, g.second.device)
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
		case r.device == keyboard:
			b.play[0] = merge(b.play[0], r.in)
		case b.pad == noDevice:
			b.pad = r.device
			b.usedPad = r.start || r.back || r.in != (sim.Input{})
			b.play[0] = merge(b.play[0], r.in)
		}
	}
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
