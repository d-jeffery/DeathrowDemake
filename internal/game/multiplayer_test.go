package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"deathrowdemake/internal/sim"
)

// newGameForTwo is newGame with a second person on the given team.
func newGameForTwo(team int, active ...int) *Game {
	g := newGame(active...)
	g.second = second{device: keyboard, team: team}
	g.controls = newControls(1, 0, team)
	return g
}

func (g *Game) controlled() [2]int {
	return [2]int{g.controls.people[0].player, g.controls.people[1].player}
}

func TestTwoPeopleStartOnDifferentPlayers(t *testing.T) {
	for team, want := range [][2]int{{0, 1}, {0, sim.TeamSize}} {
		if got := newGameForTwo(team).controlled(); got != want {
			t.Errorf("second person on team %d: controlling %v, want %v", team, got, want)
		}
	}
}

func TestEachPersonHasTheirOwnButtons(t *testing.T) {
	g := newGameForTwo(1, 0, 4)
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

func TestSwitchingSkipsTheOtherPersonsPlayer(t *testing.T) {
	g := newGameForTwo(0, 0, 1, 2, 3)
	g.controls.people[1].player = 2
	g.match.Disc.Pos = sim.Vec{X: 200, Y: 330} // nearest to 2, then 3
	g.step(sim.Input{Pass: true}, sim.Input{})
	if got := g.controlled(); got != [2]int{3, 2} {
		t.Errorf("controlling %v, want 3 and 2", got)
	}
}

func TestOpponentsSwitchWithinTheirTeam(t *testing.T) {
	g := newGameForTwo(1, 0, 1, 2, 3, 4, 5, 6, 7)
	g.step(sim.Input{}, sim.Input{Pass: true})
	if got := g.controlled(); got[0] != 0 || got[1] <= sim.TeamSize {
		t.Errorf("controlling %v, want 0 and another player of the away team", got)
	}
}

func TestWhoTakesOverTheCarrier(t *testing.T) {
	setup := func() *Game {
		g := newGameForTwo(0, 0, 1, 2, 3)
		for i, x := range []float64{100, 500, 450, 300} {
			g.match.Players[i].Pos = sim.Vec{X: x, Y: 180}
		}
		g.match.Disc = sim.Disc{Pos: sim.Vec{X: 320, Y: 20}, Holder: sim.NoPlayer}
		return g
	}

	g := setup()
	g.give(2)
	g.controls.update(g.match)
	if got := g.controlled(); got != [2]int{0, 2} {
		t.Errorf("a loose disc: controlling %v, want the nearest person on 2", got)
	}

	g = setup()
	g.give(1)
	g.controls.update(g.match)
	if got := g.controlled(); got != [2]int{0, 1} {
		t.Errorf("a person's own player got the disc: controlling %v, want no change", got)
	}

	// The first person passes to player 2, who is nearer to the second.
	for name, inTheAir := range map[string]bool{"a pass": true, "a pass that arrives at once": false} {
		g = setup()
		g.give(0)
		g.controls.update(g.match)
		if inTheAir {
			g.match.Disc.State, g.match.Disc.Holder = sim.DiscPass, sim.NoPlayer
			g.controls.update(g.match)
		}
		g.give(2)
		g.controls.update(g.match)
		if got := g.controlled(); got != [2]int{2, 1} {
			t.Errorf("%s: controlling %v, want the passer on 2", name, got)
		}
	}

	// A pass that ends as a loose disc no longer belongs to the passer.
	g = setup()
	g.give(0)
	g.controls.update(g.match)
	for _, state := range []sim.DiscState{sim.DiscPass, sim.DiscLoose} {
		g.match.Disc.State, g.match.Disc.Holder = state, sim.NoPlayer
		g.controls.update(g.match)
	}
	g.give(2)
	g.controls.update(g.match)
	if got := g.controlled(); got != [2]int{0, 2} {
		t.Errorf("a dropped pass: controlling %v, want the nearest person on 2", got)
	}

	// Intercepting an opponent's pass is not receiving it.
	g = newGameForTwo(1, 0, 1, 4)
	g.give(4)
	g.controls.update(g.match)
	g.give(1)
	g.controls.update(g.match)
	if got := g.controlled(); got != [2]int{1, 4} {
		t.Errorf("an interception: controlling %v, want 1 and 4", got)
	}
}

func TestKnockoutWithTwoPeople(t *testing.T) {
	g := newGameForTwo(0, 1, 2)
	g.match.Players[0].Out = true
	g.step(sim.Input{}, sim.Input{})
	if got := g.controlled(); got != [2]int{2, 1} {
		t.Fatalf("controlling %v, want 2 and 1", got)
	}

	// With only the other person's player left, there is nobody to take over.
	g.match.Players[2].Out, g.match.Players[3].Out = true, true
	for range 3 {
		g.step(sim.Input{Pass: true, Shoot: true}, sim.Input{})
	}
	if got := g.controlled(); got != [2]int{sim.NoPlayer, 1} {
		t.Errorf("controlling %v, want nobody and 1", got)
	}
}

func joinWith(d device, gamepads int) buttons { return buttons{join: d, gamepads: gamepads} }

func TestJoiningInTheMenu(t *testing.T) {
	const pad, other = firstGamepad, firstGamepad + 1
	for _, tt := range []struct {
		name    string
		presses []buttons
		want    second
	}{
		{"once", []buttons{joinWith(pad, 1)}, second{pad, 1}},
		{"twice", []buttons{joinWith(pad, 1), joinWith(pad, 1)}, second{pad, 0}},
		{"three times", []buttons{joinWith(pad, 1), joinWith(pad, 1), joinWith(pad, 1)}, second{}},
		{"on another device", []buttons{joinWith(pad, 2), joinWith(other, 2)}, second{pad, 1}},
		{"keyboard", []buttons{joinWith(keyboard, 1)}, second{keyboard, 1}},
		{"keyboard alone", []buttons{joinWith(keyboard, 0)}, second{}},
		{"other buttons", []buttons{pressDown, pressUp}, second{}},
	} {
		g := openTestMenu()
		tap(g, tt.presses...)
		if g.second != tt.want {
			t.Errorf("%s: %+v, want %+v", tt.name, g.second, tt.want)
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
	if len(g.controls.people) != 2 || !g.second.joined() {
		t.Error("lunging in a match changed who plays")
	}

	g.match.Over = true
	tap(g, pressStart)
	if g.over() || len(g.controls.people) != 2 {
		t.Error("the second person was gone in the rematch")
	}
	g.match.Over = true
	tap(g, pressBack)
	if g.menu == nil || !g.second.joined() {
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
	g := newGameForTwo(1, 0, 4)
	g.second.device = gamepad(2)
	replacement := reading{device: gamepad(5), in: sim.Input{Shoot: true}}
	lost := func(id ebiten.GamepadID) bool { return id == 2 }
	in := g.sample([]reading{{device: keyboard}, replacement}, []ebiten.GamepadID{5}, lost)
	g.update(in)
	if !g.paused || !g.lostGamepad {
		t.Error("the replacement hid the loss of the second person's gamepad")
	}
	if g.second.device != replacement.device || !in.play[1].Shoot || in.play[0].Shoot {
		t.Error("the replacement should control only the second person")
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
	for team, name := range []string{"together", "against each other"} {
		t.Run(name, func(t *testing.T) {
			watching := 0 // matches in which someone had no player left
			for seed := range uint64(24) {
				g := newGameForTwo(team, 0, 1, 2, 3, 4, 5, 6, 7)
				rng := rand.New(rand.NewPCG(seed, 0))
				var in [maxPeople]sim.Input
				alone := false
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
					people := g.controlled()
					alone = alone || slices.Contains(people[:], sim.NoPlayer)
					if people[0] == people[1] && !g.over() {
						t.Fatalf("seed %d: both people control player %d", seed, people[0])
					}
					for k, i := range people {
						if i == sim.NoPlayer {
							continue
						}
						if p := g.match.Players[i]; p.Team != k*team || p.Out {
							t.Fatalf("seed %d: person %d controls player %d of team %d, out: %v", seed, k, i, p.Team, p.Out)
						}
					}
					if h := g.match.Disc.Holder; h != sim.NoPlayer && g.controls.personAt(h) == nobody && (team == 1 || g.match.Players[h].Team == 0) {
						t.Fatalf("seed %d: nobody took over player %d", seed, h)
					}
				}
				if alone {
					watching++
				}
			}
			t.Logf("someone had no player left in %d of 24 matches", watching)
			if team == 0 && watching == 0 {
				t.Error("no match tested a person without a player")
			}
		})
	}
}

func TestSecondPersonTextFits(t *testing.T) {
	for _, s := range []second{{}, {keyboard, 0}, {keyboard, 1}} {
		if w := glyphWidth * (len(s.help()) + 3); w > ScreenWidth {
			t.Errorf("%q is %d pixels wide", s.help(), w)
		}
		if titles := s.titles(); slices.ContainsFunc(titles[:], func(s string) bool { return glyphWidth*len(s) > menuColumnWidth-4 }) {
			t.Errorf("%q does not fit the columns", titles)
		}
	}
}
