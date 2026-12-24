package sim

import (
	"math"
	"testing"
)

var (
	left  = Vec{-1, 0}
	right = Vec{1, 0}
	up    = Vec{0, -1}
)

// average has 5 for every attribute.
var average = Team{Name: "Average", Speed: 5, Strength: 5, Defence: 5, Teamwork: 5}

// setup returns a match with only the given players. If any are given, the
// first one holds the disc.
func setup(players ...Player) *Match {
	m := NewMatch(average, average)
	m.Players = players
	if len(players) > 0 {
		m.Disc = Disc{State: DiscHeld, Holder: 0, thrower: NoPlayer, Pos: carriedPos(&players[0])}
	}
	return m
}

func steps(m *Match, n int, in Input) {
	for range n {
		m.Step([]Input{in})
	}
}

// shoot charges player 0's shot for the given ticks and fires it.
func shoot(m *Match, charge int) {
	steps(m, charge, Input{Shoot: true})
	steps(m, 1, Input{})
}

func TestPickup(t *testing.T) {
	m := NewMatch(average, average)
	for range TicksPerSecond {
		m.Step([]Input{{Move: right}})
	}
	if m.Disc.Holder != 0 || m.Disc.State != DiscHeld {
		t.Fatalf("disc = %+v, want held by player 0", m.Disc)
	}
	if want := carriedPos(&m.Players[0]); m.Disc.Pos != want {
		t.Errorf("disc at %v, want %v", m.Disc.Pos, want)
	}
}

func TestStunnedPlayerCannotPickUpOrMove(t *testing.T) {
	m := setup()
	m.Players = []Player{{Pos: m.Disc.Pos, Facing: right, Stun: 5}}
	steps(m, 4, Input{Move: right})
	if m.Disc.Holder != NoPlayer || m.Players[0].Pos != m.Disc.Pos {
		t.Fatal("stunned player acted")
	}
	steps(m, 2, Input{})
	if m.Disc.Holder != 0 {
		t.Error("player did not pick up the disc after recovering")
	}
}

func TestPassTarget(t *testing.T) {
	m := setup(
		Player{Pos: Vec{300, 180}, Facing: up},
		Player{Pos: Vec{400, 180}, Facing: left},
		Player{Pos: Vec{310, 60}, Facing: left},
		Player{Team: 1, Pos: Vec{300, 100}, Facing: left},
	)
	if got := m.passTarget(0); got != 2 {
		t.Errorf("target = %d, want 2, the teammate faced", got)
	}
	m.Players[2].Stun = 10
	if got := m.passTarget(0); got != 1 {
		t.Errorf("target = %d, want 1 when 2 is stunned", got)
	}
	m.Players[1].Stun = 10
	steps(m, 1, Input{Pass: true})
	if m.Disc.Holder != 0 {
		t.Error("pass without an eligible teammate released the disc")
	}
}

func TestPass(t *testing.T) {
	passer := Player{Pos: Vec{200, 180}, Facing: right}
	mate := Player{Pos: Vec{400, 200}, Facing: left}

	m := setup(passer, mate)
	steps(m, 10, Input{Shoot: true})
	steps(m, 1, Input{Pass: true, Shoot: true})
	if m.Disc.State != DiscPass || m.Players[0].Charge != 0 {
		t.Fatalf("state = %v, charge = %d; want a pass and no charge", m.Disc.State, m.Players[0].Charge)
	}
	steps(m, 60, Input{})
	if m.Disc.Holder != 1 {
		t.Errorf("holder = %d, want teammate 1", m.Disc.Holder)
	}

	m = setup(passer, mate, Player{Team: 1, Pos: Vec{300, 190}, Facing: left})
	steps(m, 1, Input{Pass: true})
	steps(m, 60, Input{})
	if m.Disc.Holder != 2 {
		t.Errorf("holder = %d, want interceptor 2", m.Disc.Holder)
	}
}

func TestThrowerCannotRecatchAtOnce(t *testing.T) {
	m := setup(Player{Pos: Vec{300, 180}, Facing: right})
	m.release(0, DiscLoose, Vec{})
	steps(m, recatchDelay, Input{})
	if m.Disc.Holder != NoPlayer {
		t.Fatal("thrower caught the disc during the delay")
	}
	steps(m, 1, Input{})
	if m.Disc.Holder != 0 {
		t.Error("thrower could not catch the disc after the delay")
	}
}

func TestShotCharge(t *testing.T) {
	tests := []struct {
		name     string
		charge   int
		speed    float64
		deathrow bool
	}{
		{"tap", 1, minShotSpeed + (maxShotSpeed-minShotSpeed)/FullCharge, false},
		{"half", FullCharge / 2, (minShotSpeed + maxShotSpeed) / 2, false},
		{"almost full", FullCharge - 1, maxShotSpeed - (maxShotSpeed-minShotSpeed)/FullCharge, false},
		{"full", FullCharge, maxShotSpeed, true},
		{"just before overcharge", Overcharge - 1, maxShotSpeed, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := setup(Player{Pos: Vec{300, 100}, Facing: right})
			shoot(m, tt.charge)
			d := m.Disc
			if d.State != DiscShot || d.Deathrow != tt.deathrow {
				t.Fatalf("disc = %+v, want shot with deathrow %v", d, tt.deathrow)
			}
			if math.Abs(d.Vel.X-tt.speed) > 1e-9 || d.Vel.Y != 0 {
				t.Errorf("velocity = %v, want %v to the right", d.Vel, tt.speed)
			}
		})
	}
}

func TestChargingSlowsCarrier(t *testing.T) {
	m := setup(Player{Pos: Vec{300, 100}, Facing: right})
	steps(m, 10, Input{Move: right, Shoot: true})
	if got, want := m.Players[0].Pos.X, 300+10*average.RunSpeed()*chargingSpeed; math.Abs(got-want) > 1e-9 {
		t.Errorf("x = %v, want %v", got, want)
	}
}

func TestOverchargeStunsCarrier(t *testing.T) {
	m := setup(Player{Pos: Vec{300, 100}, Facing: right})
	steps(m, Overcharge, Input{Shoot: true})
	if m.Players[0].Stun != overchargeStun || m.Players[0].Charge != 0 {
		t.Errorf("player = %+v, want stunned with no charge", m.Players[0])
	}
	if m.Disc.State != DiscLoose || m.Disc.Holder != NoPlayer || m.Disc.Vel != (Vec{}) {
		t.Errorf("disc = %+v, want dropped", m.Disc)
	}
}

func TestOrdinaryShotIsCaught(t *testing.T) {
	m := setup(
		Player{Pos: Vec{200, 100}, Facing: right},
		Player{Team: 1, Pos: Vec{300, 100}, Facing: left},
	)
	shoot(m, 10)
	steps(m, 60, Input{})
	if m.Disc.Holder != 1 || m.Players[1].Stun != 0 {
		t.Errorf("holder = %d, stun = %d; want an unharmed catch by 1", m.Disc.Holder, m.Players[1].Stun)
	}
}

func TestDeathrowStunsEveryoneItHitsAndScores(t *testing.T) {
	m := setup(
		Player{Pos: Vec{400, 180}, Facing: right},
		Player{Team: 0, Pos: Vec{460, 180}, Facing: left},
		Player{Team: 1, Pos: Vec{520, 180}, Facing: left},
		Player{Team: 1, Pos: Vec{520, 100}, Facing: left},
	)
	shoot(m, FullCharge)
	steps(m, 40, Input{})
	if m.Players[1].Stun == 0 || m.Players[2].Stun == 0 {
		t.Error("a player in the path was not stunned")
	}
	if m.Players[0].Stun != 0 || m.Players[3].Stun != 0 {
		t.Error("a player outside the path was stunned")
	}
	if m.Score != [2]int{1, 0} {
		t.Errorf("score = %v, want 1-0", m.Score)
	}
}

func TestGoals(t *testing.T) {
	leftX, rightX := HoopInset, CourtWidth-HoopInset
	mid := CourtHeight / 2
	tests := []struct {
		name  string
		pos   Vec
		vel   Vec
		state DiscState
		want  [2]int
	}{
		{"right hoop", Vec{rightX - 40, mid}, Vec{7, 0}, DiscShot, [2]int{1, 0}},
		{"left hoop", Vec{leftX + 40, mid}, Vec{-7, 0}, DiscShot, [2]int{0, 1}},
		{"at an angle", Vec{rightX - 40, mid - 40}, Vec{5, 5}, DiscShot, [2]int{1, 0}},
		{"inside the edge", Vec{rightX - 40, mid + HoopRadius}, Vec{7, 0}, DiscShot, [2]int{1, 0}},
		{"outside the edge", Vec{rightX - 40, mid + HoopRadius + 1}, Vec{7, 0}, DiscShot, [2]int{}},
		// Angled so that it misses the left hoop at the far end.
		{"from behind", Vec{rightX + 10, mid}, Vec{-7, 1}, DiscShot, [2]int{}},
		{"pass", Vec{rightX - 40, mid}, Vec{7, 0}, DiscPass, [2]int{}},
		{"loose", Vec{rightX - 40, mid}, Vec{7, 0}, DiscLoose, [2]int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := setup()
			m.Disc = Disc{Pos: tt.pos, Vel: tt.vel, State: tt.state, Holder: NoPlayer, thrower: NoPlayer}
			steps(m, 5*TicksPerSecond, Input{})
			if m.Score != tt.want {
				t.Errorf("score = %v, want %v", m.Score, tt.want)
			}
			if m.Disc.State != DiscLoose || m.Disc.Vel != (Vec{}) {
				t.Errorf("disc = %+v, want at rest", m.Disc)
			}
		})
	}
}

func TestPlayerInFrontOfHoopStopsGoal(t *testing.T) {
	m := setup(
		Player{Pos: Vec{500, 180}, Facing: right},
		Player{Team: 1, Pos: Vec{CourtWidth - HoopInset, 180}, Facing: left},
	)
	shoot(m, 10)
	steps(m, 60, Input{})
	if m.Disc.Holder != 1 || m.Score != [2]int{} {
		t.Errorf("holder = %d, score = %v; want a save by 1", m.Disc.Holder, m.Score)
	}
}

func TestWallBounce(t *testing.T) {
	m := setup()
	m.Disc = Disc{Pos: Vec{300, 6}, Vel: Vec{3, -4}, State: DiscShot, Holder: NoPlayer, thrower: NoPlayer}
	steps(m, 1, Input{})
	d := m.Disc
	if d.State != DiscLoose || d.Vel != (Vec{1.5, 2}) || d.Pos.Y != DiscRadius {
		t.Errorf("disc = %+v, want loose, reflected at half speed", d)
	}
}
