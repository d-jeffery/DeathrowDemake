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

// started returns a new match whose countdown is over.
func started(home, away Team) *Match {
	m := NewMatch(home, away)
	m.Break = 0
	return m
}

// setup returns a match with only the given players. If any are given, the
// first one holds the disc.
func setup(players ...Player) *Match {
	m := started(average, average)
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
	m := started(average, average)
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

func TestDeathrowIsBlockedInFrontOfOwnHoop(t *testing.T) {
	mid := CourtHeight / 2
	tests := []struct {
		name    string
		team    int
		x       float64
		blocked bool
	}{
		{"defender near own hoop", 1, CourtWidth - HoopInset - 30, true},
		{"defender further out", 1, CourtWidth - HoopInset - blockRange - 20, false},
		{"shooter's teammate", 0, CourtWidth - HoopInset - 30, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := setup(
				Player{Pos: Vec{420, mid}, Facing: right},
				Player{Team: tt.team, Pos: Vec{tt.x, mid}, Facing: left},
			)
			shoot(m, FullCharge)
			steps(m, 40, Input{})
			if m.Players[1].Stun == 0 {
				t.Error("the player hit was not knocked down")
			}
			if blocked := m.Score == [2]int{}; blocked != tt.blocked {
				t.Errorf("score = %v, want blocked %v", m.Score, tt.blocked)
			}
			if tt.blocked && (m.Disc.State != DiscLoose || m.Disc.Deathrow || m.Disc.Pos.X >= tt.x) {
				t.Errorf("disc = %+v, want a loose rebound", m.Disc)
			}
		})
	}
}

// TestSquareBlockAlwaysWorks varies where the disc is when a tick ends, which
// must not decide whether a goalkeeper stops it.
func TestSquareBlockAlwaysWorks(t *testing.T) {
	mid := CourtHeight / 2
	for from := 400.0; from < 420; from++ {
		for _, off := range []float64{0, blockReach - 0.5, blockReach + 0.5} {
			m := setup(
				Player{Pos: Vec{from, mid}, Facing: right},
				Player{Team: 1, Pos: Vec{CourtWidth - HoopInset - 30, mid + off}, Facing: left},
			)
			shoot(m, FullCharge)
			steps(m, 40, Input{})
			if blocked := m.Score == [2]int{}; blocked != (off <= blockReach) {
				t.Errorf("from %v, %v off the line: blocked = %v", from, off, blocked)
			}
		}
	}
}

func TestHardShotsAreHarderToCatch(t *testing.T) {
	// The defender stands 9 units beside the disc's path.
	caught := func(charge int) bool {
		m := setup(
			Player{Pos: Vec{200, 100}, Facing: right},
			Player{Team: 1, Pos: Vec{300, 109}, Facing: left},
		)
		shoot(m, charge)
		steps(m, 30, Input{})
		return m.Disc.Holder == 1
	}
	if !caught(1) {
		t.Error("a soft shot was not caught")
	}
	if caught(FullCharge - 1) {
		t.Error("a hard shot was caught at arm's length")
	}
	if ShotReach(1) <= ShotReach(30) || ShotReach(30) <= ShotReach(59) {
		t.Error("reach should shrink with charge")
	}
}

func TestDiscIsEjectedTowardCentre(t *testing.T) {
	centre := Vec{CourtWidth / 2, CourtHeight / 2}
	for i, dir := range []Vec{left, right} {
		m := setup()
		hoop := m.Hoops[i]
		// Someone waiting right in front of the hoop must not get the disc.
		m.Players = []Player{{Pos: hoop.Sub(dir.Scale(40)).Add(Vec{0, 20}), Facing: dir}}
		m.Disc = Disc{Pos: hoop.Sub(dir.Scale(3)), Vel: dir.Scale(6), State: DiscShot, Holder: NoPlayer, thrower: NoPlayer}
		steps(m, 1, Input{})
		if m.Score == [2]int{} || m.Disc.State != DiscLoose {
			t.Fatalf("hoop %d: score %v, disc %+v; want a goal", i, m.Score, m.Disc)
		}
		m.Players[0].Pos = hoop.Sub(dir.Scale(40))
		steps(m, ejectTicks, Input{})
		if m.Disc.Holder != NoPlayer {
			t.Errorf("hoop %d: the disc was caught while being ejected", i)
		}
		steps(m, 5*TicksPerSecond, Input{})
		if d := m.Disc.Pos.Sub(centre).Len(); d > 5 || m.Disc.Holder != NoPlayer {
			t.Errorf("hoop %d: disc = %+v, want at rest in the centre", i, m.Disc)
		}
		m.Players[0].Pos = centre
		steps(m, 1, Input{})
		if m.Disc.Holder != 0 {
			t.Errorf("hoop %d: the disc cannot be picked up afterwards", i)
		}
	}
}

func TestPlayersDoNotOverlap(t *testing.T) {
	m := setup()
	m.Disc.Pos = Vec{600, 340}
	m.Players = []Player{
		{Pos: Vec{300, 100}, Facing: right},
		{Pos: Vec{306, 100}, Facing: right},
		{Team: 1, Pos: Vec{200, 200}, Facing: left},
		{Team: 1, Pos: Vec{200, 200}, Facing: left},
		{Team: 1, Pos: Vec{300, 104}, Facing: left, Out: true},
	}
	steps(m, 1, Input{})
	for _, pair := range [][2]int{{0, 1}, {2, 3}} {
		p, q := m.Players[pair[0]].Pos, m.Players[pair[1]].Pos
		if d := p.Sub(q).Len(); d < 2*PlayerRadius-1e-6 {
			t.Errorf("players %v are %v apart", pair, d)
		}
	}
	if a, b := m.Players[0].Pos.X, m.Players[1].Pos.X; math.Abs(a+b-606) > 1e-6 {
		t.Errorf("x = %v and %v, want both pushed equally", a, b)
	}
	if m.Players[4].Pos != (Vec{300, 104}) {
		t.Error("a knocked-out player was pushed")
	}
}

func TestDeadHeatsAlternate(t *testing.T) {
	for round := 1; round <= 4; round++ {
		m := started(Teams[0], Teams[0])
		m.Round = round
		for range 120 {
			m.Step([]Input{0: {Move: right}, TeamSize: {Move: left}})
		}
		if h := m.Disc.Holder; h == NoPlayer || m.Players[h].Team != (round-1)%2 {
			t.Errorf("round %d: player %d won the race", round, h)
		}
	}
}
