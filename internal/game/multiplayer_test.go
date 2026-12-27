package game

import (
	"math/rand/v2"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"deathrowdemake/internal/sim"
)

// newGameForTwo is newGame with a second person, on the away team.
func newGameForTwo(active ...int) *Game {
	g := newGame(active...)
	g.second = keyboard
	g.controls = newControls(1, 2)
	return g
}

func (g *Game) controlled() [2]int {
	return [2]int{g.controls.people[0].player, g.controls.people[1].player}
}

func TestTwoPeopleLeadOpposingTeams(t *testing.T) {
	if got := newGameForTwo().controlled(); got != [2]int{0, sim.TeamSize} {
		t.Errorf("controlling %v, want 0 and %d", got, sim.TeamSize)
	}
}

func TestEachPersonHasTheirOwnButtons(t *testing.T) {
	g := newGameForTwo(0, 4)
	g.match.Disc.Pos = sim.Vec{X: 320, Y: 20}
	g.step(sim.Input{Shoot: true}, sim.Input{})
	a, b := &g.match.Players[0], &g.match.Players[4]
	if a.Attack != sim.Punch || b.Attack != sim.NoMove {
		t.Fatalf("attacks = %v, %v; want only the first person's", a.Attack, b.Attack)
	}
	// The first person still holding the button must not block the second.
	g.step(sim.Input{Shoot: true}, sim.Input{Shoot: true})
	if b.Attack != sim.Punch {
		t.Error("the second person's press did nothing")
	}
}

func TestOpponentsSwitchWithinTheirTeam(t *testing.T) {
	g := newGameForTwo(0, 1, 2, 3, 4, 5, 6, 7)
	g.step(sim.Input{}, sim.Input{Pass: true})
	if got := g.controlled(); got[0] != 0 || got[1] <= sim.TeamSize {
		t.Errorf("controlling %v, want 0 and another player of the away team", got)
	}
}

func TestGainingTheDiscMovesOnlyThatTeamsPerson(t *testing.T) {
	g := newGameForTwo()
	for _, tt := range []struct {
		holder int
		want   [2]int
	}{
		{2, [2]int{2, 4}},
		{6, [2]int{2, 6}}, // such as an interception
		{7, [2]int{2, 7}},
		{2, [2]int{2, 7}},
	} {
		g.give(tt.holder)
		g.controls.update(g.match)
		if got := g.controlled(); got != tt.want {
			t.Errorf("player %d has the disc: controlling %v, want %v", tt.holder, got, tt.want)
		}
	}
}

func TestKnockoutsWithTwoPeople(t *testing.T) {
	g := newGameForTwo()
	for _, tt := range []struct {
		out  int
		want [2]int
	}{
		{4, [2]int{0, 5}},
		{0, [2]int{1, 5}},
		{5, [2]int{1, 6}},
		{6, [2]int{1, 7}},
	} {
		g.match.Players[tt.out].Out = true
		g.step(sim.Input{}, sim.Input{})
		if got := g.controlled(); got != tt.want {
			t.Errorf("player %d is out: controlling %v, want %v", tt.out, got, tt.want)
		}
	}
	// The second person's last player goes, which ends the match.
	g.match.Players[7].Out = true
	g.step(sim.Input{}, sim.Input{})
	if got := g.controlled(); !g.over() || got != [2]int{1, 7} {
		t.Errorf("over: %v, controlling %v; want the end, with nobody else's player taken", g.over(), got)
	}
}

func joinWith(d device, gamepads int) buttons { return buttons{join: d, gamepads: gamepads} }

func TestJoiningInTheMenu(t *testing.T) {
	const pad, other = firstGamepad, firstGamepad + 1
	for _, tt := range []struct {
		name    string
		presses []buttons
		want    device
	}{
		{"once", []buttons{joinWith(pad, 1)}, pad},
		{"twice", []buttons{joinWith(pad, 1), joinWith(pad, 1)}, noDevice},
		{"three times", []buttons{joinWith(pad, 1), joinWith(pad, 1), joinWith(pad, 1)}, pad},
		{"on another device", []buttons{joinWith(pad, 2), joinWith(other, 2)}, pad},
		{"keyboard", []buttons{joinWith(keyboard, 1)}, keyboard},
		{"keyboard alone", []buttons{joinWith(keyboard, 0)}, noDevice},
		{"other buttons", []buttons{pressDown, pressUp}, noDevice},
	} {
		g := openTestMenu()
		tap(g, tt.presses...)
		if g.second != tt.want {
			t.Errorf("%s: device %d, want %d", tt.name, g.second, tt.want)
		}
	}
}

func TestSecondPersonStaysJoined(t *testing.T) {
	g := openTestMenu()
	// The second person can also choose teams.
	tap(g, joinWith(firstGamepad, 1), buttons{play: [maxPeople]sim.Input{{}, {Move: sim.Vec{Y: 1}}}}, pressStart, pressStart)
	if g.menu != nil || g.match.Teams[0] != sim.Teams[1] {
		t.Fatal("the match did not start with the chosen team")
	}
	if got := g.controlled(); got != [2]int{0, sim.TeamSize} {
		t.Fatalf("controlling %v, want 0 and %d", got, sim.TeamSize)
	}

	tap(g, joinWith(firstGamepad, 1))
	if len(g.controls.people) != 2 || g.second == noDevice {
		t.Error("lunging in a match changed who plays")
	}

	g.match.Over = true
	tap(g, pressStart)
	if g.over() || len(g.controls.people) != 2 {
		t.Error("the second person was gone in the rematch")
	}
	g.match.Over = true
	tap(g, pressBack)
	if g.menu == nil || g.second == noDevice {
		t.Error("the second person was gone in the menu")
	}
}

func TestAssignDevices(t *testing.T) {
	const pad, other = firstGamepad, firstGamepad + 1
	readings := []reading{
		{device: keyboard, in: sim.Input{Move: sim.Vec{X: 1}}},
		{device: pad, in: sim.Input{Shoot: true, Block: true}},
		{device: other, in: sim.Input{Pass: true, Lunge: true}},
	}
	for _, tt := range []struct {
		second device
		want   [2]sim.Input
	}{
		{noDevice, [2]sim.Input{{Move: sim.Vec{X: 1}, Shoot: true, Block: true}}}, // only the first gamepad counts
		{other, [2]sim.Input{{Move: sim.Vec{X: 1}, Shoot: true, Block: true}, {Pass: true, Lunge: true}}},
		{pad, [2]sim.Input{{Move: sim.Vec{X: 1}, Pass: true, Lunge: true}, {Shoot: true, Block: true}}},
		{keyboard, [2]sim.Input{{Shoot: true, Block: true}, {Move: sim.Vec{X: 1}}}},
		{other + 1, [2]sim.Input{{Move: sim.Vec{X: 1}, Shoot: true, Block: true}}}, // unplugged
	} {
		b := assign(readings, tt.second)
		if b.play != tt.want {
			t.Errorf("second on %d: %+v, want %+v", tt.second, b.play, tt.want)
		}
		if b.join != other || b.gamepads != 2 {
			t.Errorf("join = %d with %d gamepads, want %d with 2", b.join, b.gamepads, other)
		}
	}
}

func TestReplaceLostGamepad(t *testing.T) {
	ids := func(ids ...ebiten.GamepadID) []ebiten.GamepadID { return ids }
	for _, tt := range []struct {
		name             string
		d                device
		connected, added []ebiten.GamepadID
		want             device
	}{
		{"still there", gamepad(1), ids(0, 1, 2), ids(2), gamepad(1)},
		{"gone", gamepad(1), ids(0), nil, gamepad(1)},
		{"back with another number", gamepad(1), ids(0, 2), ids(2), gamepad(2)},
		{"keyboard", keyboard, ids(0), ids(0), keyboard},
		{"nobody joined", noDevice, ids(0), ids(0), noDevice},
	} {
		var readings []reading
		for _, id := range tt.connected {
			readings = append(readings, reading{device: gamepad(id)})
		}
		if got := replaceLost(tt.d, readings, tt.added); got != tt.want {
			t.Errorf("%s: device %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestGamepadLostBeforeReassignment(t *testing.T) {
	g := newGameForTwo(0, 4)
	g.second = gamepad(2)
	replacement := reading{device: gamepad(5), in: sim.Input{Shoot: true}}
	lost := func(id ebiten.GamepadID) bool { return id == 2 }
	in := g.sample([]reading{{device: keyboard}, replacement}, []ebiten.GamepadID{5}, lost)
	g.update(in)
	if !g.paused || !g.lostGamepad {
		t.Error("the replacement hid the loss of the second person's gamepad")
	}
	if g.second != replacement.device || !in.play[1].Shoot || in.play[0].Shoot {
		t.Error("the replacement should control only the second person")
	}
}

// TestSwapGamepads has both gamepads come back in the wrong order.
func TestSwapGamepads(t *testing.T) {
	g := newGameForTwo(0, 4)
	g.second = gamepad(1)
	none := func(ebiten.GamepadID) bool { return false }
	readings := func(ids ...ebiten.GamepadID) []reading {
		r := []reading{{device: keyboard}}
		for _, id := range ids {
			r = append(r, reading{device: gamepad(id)})
		}
		return r
	}
	first := readings(0, 1)
	first[1].in.Move.X = 1
	g.update(g.sample(first, nil, none))
	g.update(g.sample(readings(), nil, func(id ebiten.GamepadID) bool { return id <= 1 }))
	// The first person's gamepad returns first, as number 2.
	g.update(g.sample(readings(2), []ebiten.GamepadID{2}, none))
	if g.swapHint() != "" {
		t.Error("offered to swap while a gamepad is missing")
	}
	g.update(g.sample(readings(2, 3), []ebiten.GamepadID{3}, none))
	if !g.paused || g.second != gamepad(2) || g.swapHint() == "" {
		t.Fatal("want a pause that offers to swap the reconnected gamepads")
	}

	for i, want := range []device{gamepad(3), gamepad(2), gamepad(3)} {
		press := readings(2, 3)
		press[1+i%2].in.Pass = true
		g.update(g.sample(press, nil, none))
		if g.second != want || g.swapped != (i%2 == 0) {
			t.Fatalf("press %d: second person on device %d, swapped %v", i+1, g.second, g.swapped)
		}
	}

	moving := readings(2, 3)
	moving[1].in.Move.X, moving[2].in.Move.X = 1, -1
	if in := g.sample(moving, nil, none); in.play[0].Move.X != 1 || in.play[1].Move.X != -1 {
		t.Error("the gamepads still control the wrong players")
	}
	// The second person resumes, so only the swap counts as the first one's use.
	resume := readings(2, 3)
	resume[2].start = true
	for _, id := range []ebiten.GamepadID{2, 3} {
		after := *g
		after.update(after.sample(readings(2, 3), nil, none))
		after.update(after.sample(resume, nil, none))
		if after.paused || after.swapped {
			t.Fatal("did not resume")
		}
		after.update(after.sample(readings(), nil, func(d ebiten.GamepadID) bool { return d == id }))
		if !after.paused || !after.lostGamepad {
			t.Errorf("no pause after losing gamepad %d", id)
		}
	}

	g.update(g.sample(readings(), nil, func(id ebiten.GamepadID) bool { return id == 2 }))
	if g.swapped {
		t.Error("still says the gamepads are swapped after losing them again")
	}
}

func TestNothingToSwap(t *testing.T) {
	press := sim.Input{Pass: true}
	for _, tt := range []struct {
		name   string
		second device
		pads   []device
	}{
		{"one person", noDevice, []device{gamepad(0), gamepad(1)}},
		{"second on the keyboard", keyboard, []device{gamepad(0)}},
		{"first on the keyboard", gamepad(0), []device{gamepad(0)}},
		{"second's gamepad missing", gamepad(1), []device{gamepad(0)}},
	} {
		g := newGameForTwo(0, 4)
		g.second, g.paused = tt.second, true
		readings := []reading{{device: keyboard, in: press}}
		for _, d := range tt.pads {
			readings = append(readings, reading{device: d, in: press})
		}
		g.update(assign(readings, tt.second))
		if g.second != tt.second || g.swapped || g.swapHint() != "" {
			t.Errorf("%s: swapped gamepads", tt.name)
		}
	}
}

func TestStartAndBackCountAsGamepadUse(t *testing.T) {
	devices := [...]reading{{device: keyboard}, {device: gamepad(3)}, {device: gamepad(4)}}
	lost := func(id ebiten.GamepadID) bool { return id == 3 }
	for i, r := range devices {
		for _, press := range []buttons{pressStart, pressBack} {
			g := playing()
			readings := devices
			readings[i].start, readings[i].back = press.start, press.back
			in := assign(readings[:], noDevice)
			g.update(in)
			if !g.paused || in.start != press.start || in.back != press.back {
				t.Fatalf("missed press on device %d", r.device)
			}
			g.update(g.sample(nil, nil, lost))
			if g.lostGamepad != (r.device == gamepad(3)) {
				t.Errorf("wrong pause reason after pressing device %d and losing gamepad 3", r.device)
			}
		}
	}
}

// teamSize counts who is still in on player i's team.
func teamSize(m *sim.Match, i int) (n int) {
	for _, p := range m.Players {
		if p.Team == m.Players[i].Team && !p.Out {
			n++
		}
	}
	return n
}

// TestMatchesForTwo has two people press buttons at random for whole matches.
// Now and then a player is knocked out, until each team has one left.
func TestMatchesForTwo(t *testing.T) {
	for seed := range uint64(24) {
		g := newGameForTwo(0, 1, 2, 3, 4, 5, 6, 7)
		rng := rand.New(rand.NewPCG(seed, 0))
		var in [maxPeople]sim.Input
		for tick := 0; !g.over(); tick++ {
			if tick > 2*sim.Rounds*sim.RoundTicks {
				t.Fatalf("seed %d: the match never ended", seed)
			}
			if i := rng.IntN(len(g.match.Players)); tick%600 == 0 && i != g.match.Disc.Holder && teamSize(g.match, i) > 1 {
				g.match.Players[i].Out = true
			}
			for k := range in {
				if tick%20 == 0 {
					in[k].Move = sim.Vec{X: float64(rng.IntN(3) - 1), Y: float64(rng.IntN(3) - 1)}
					in[k].Shoot = rng.IntN(2) == 0
				}
				in[k].Pass, in[k].Lunge = rng.IntN(40) == 0, rng.IntN(80) == 0
			}
			g.step(in[:]...)
			for k, i := range g.controlled() {
				if p := g.match.Players[i]; p.Team != k || (p.Out && !g.over()) {
					t.Fatalf("seed %d: person %d controls player %d of team %d, out: %v", seed, k, i, p.Team, p.Out)
				}
			}
			if h := g.match.Disc.Holder; h != sim.NoPlayer && g.controls.personAt(h) == nobody {
				t.Fatalf("seed %d: nobody took over player %d", seed, h)
			}
		}
	}
}

func TestSecondPersonTextFits(t *testing.T) {
	for _, two := range []bool{false, true} {
		if help := joinHelp(two); glyphWidth*(len(help)+3) > ScreenWidth {
			t.Errorf("%q is too wide", help)
		}
		for _, title := range sideTitles(two) {
			if glyphWidth*len(title) > menuColumnWidth-4 {
				t.Errorf("%q does not fit its column", title)
			}
		}
	}
}
