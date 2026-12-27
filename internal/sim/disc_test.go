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

// setup returns a match with only the given players, in full health unless they
// have some already. If any are given, the first one holds the disc.
func setup(players ...Player) *Match {
	m := started(average, average)
	m.Players = players
	for i := range players {
		if p := &players[i]; p.Health == 0 && !p.Out {
			p.Health = MaxHealth
		}
	}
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
		{"tap", 1, minShotSpeed + (maxShotSpeed-minShotSpeed)/hardCharge, false},
		{"half", hardCharge / 2, (minShotSpeed + maxShotSpeed) / 2, false},
		{"almost as hard as possible", hardCharge - 1, maxShotSpeed - (maxShotSpeed-minShotSpeed)/hardCharge, false},
		{"almost a Deathrow", FullCharge - 1, maxShotSpeed, false},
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
			// It has flown for a tick already.
			if math.Abs(d.Vel.X-tt.speed*flightDrag) > 1e-9 || d.Vel.Y != 0 {
				t.Errorf("velocity = %v, want %v to the right", d.Vel, tt.speed*flightDrag)
			}
		})
	}
}

func TestChargingSlowsCarrier(t *testing.T) {
	m := setup(Player{Pos: Vec{300, 100}, Facing: right})
	p := &m.Players[0]
	for tick := range FullCharge {
		want := average.RunSpeed() * 0.5
		if tick >= 30 {
			want = average.RunSpeed() * 0.35
		}
		x := p.Pos.X
		steps(m, 1, Input{Move: right, Shoot: true})
		if got := p.Pos.X - x; math.Abs(got-want) > 1e-9 {
			t.Fatalf("moved %v in tick %d of the charge, want %v", got, tick, want)
		}
	}
	steps(m, 1, Input{Move: left, Shoot: true})
	if p.Facing != left {
		t.Error("could not turn to aim late in the charge")
	}
}

func TestOverchargeStunsCarrier(t *testing.T) {
	m := setup(Player{Pos: Vec{300, 100}, Facing: right})
	steps(m, Overcharge, Input{Shoot: true})
	if m.Players[0].Stun != overchargeStun || m.Players[0].Charge != 0 {
		t.Errorf("player = %+v, want stunned with no charge", m.Players[0])
	}
	if got := MaxHealth - m.Players[0].Health; got != overchargeDamage {
		t.Errorf("lost %d health, want %d", got, overchargeDamage)
	}
	if m.Disc.State != DiscLoose || m.Disc.Holder != NoPlayer || m.Disc.Vel != (Vec{}) {
		t.Errorf("disc = %+v, want dropped", m.Disc)
	}
	if m.Explosions != 1 || m.ExplosionPos != m.Disc.Pos {
		t.Errorf("%d explosions at %v, want 1 at %v", m.Explosions, m.ExplosionPos, m.Disc.Pos)
	}

	m = setup(Player{Pos: Vec{300, 100}, Facing: right})
	shoot(m, Overcharge-1)
	if m.Explosions != 0 {
		t.Error("a shot fired in time exploded")
	}
}

func TestOrdinaryShotIsCaught(t *testing.T) {
	m := setup(
		Player{Pos: Vec{200, 100}, Facing: right},
		Player{Team: 1, Pos: Vec{300, 100}, Facing: left},
	)
	shoot(m, 10)
	steps(m, 60, Input{})
	if p := m.Players[1]; m.Disc.Holder != 1 || p.Stun != 0 || p.Health != MaxHealth {
		t.Errorf("holder = %d, stun = %d, health = %d; want an unharmed catch by 1", m.Disc.Holder, p.Stun, p.Health)
	}
}

func TestDeathrowEndsAtFirstPlayer(t *testing.T) {
	for team := range 2 {
		// Varying the start changes where the disc is when a tick ends.
		for from := 400.0; from < 410; from++ {
			m := setup(
				Player{Pos: Vec{from, 180}, Facing: right},
				Player{Team: team, Pos: Vec{480, 180}, Facing: left},
				Player{Team: 1, Pos: Vec{540, 180}, Facing: left},
			)
			shoot(m, FullCharge)
			for range 20 {
				m.Step(nil)
				if m.Explosions > 0 {
					break
				}
			}
			d := m.Disc
			if m.Explosions != 1 || m.Players[1].Stun != deathrowStun || m.ExplosionPos != d.Pos {
				t.Fatalf("explosions %d at %v, stun %d", m.Explosions, m.ExplosionPos, m.Players[1].Stun)
			}
			if d.State != DiscLoose || d.Deathrow || d.Vel.Sub(Vec{X: d.Vel.X}).Len() > 1e-6 || d.Vel.X >= 0 || -d.Vel.X > maxShotSpeed*impactKeep {
				t.Errorf("disc = %+v, want loose, coming straight back slowly", d)
			}
			steps(m, 40, Input{})
			if m.Explosions != 1 || m.Players[2].Stun != 0 || m.Score != [2]int{} {
				t.Error("the disc did more after its first hit")
			}
		}
	}
}

func TestDeathrowDamage(t *testing.T) {
	for team := range 2 { // teammates are hurt too
		for _, tt := range []struct{ strength, want int }{{1, 8}, {5, 9}, {9, 10}} {
			m := setup(
				Player{Pos: Vec{400, 180}, Facing: right},
				Player{Team: team, Pos: Vec{480, 180}, Facing: left},
				// Beside the explosion.
				Player{Team: 1, Pos: Vec{480, 205}, Facing: left},
			)
			m.Teams[0].Strength, m.Teams[1].Strength = tt.strength, 10
			shoot(m, FullCharge)
			steps(m, 15, Input{})
			if m.Explosions != 1 {
				t.Fatalf("%d explosions, want 1", m.Explosions)
			}
			if got := MaxHealth - m.Players[1].Health; got != tt.want {
				t.Errorf("team %d lost %d health to strength %d, want %d", team, got, tt.strength, tt.want)
			}
			if m.Players[0].Health != MaxHealth || m.Players[2].Health != MaxHealth {
				t.Error("hurt someone the disc did not touch")
			}
		}
	}
}

func TestDiscKnockouts(t *testing.T) {
	t.Run("Deathrow", func(t *testing.T) {
		m := setup(
			Player{Pos: Vec{400, 180}, Facing: right},
			Player{Team: 1, Pos: Vec{480, 180}, Facing: left, Health: 1},
		)
		shoot(m, FullCharge)
		steps(m, 15, Input{})
		if p := m.Players[1]; !p.Out || p.Health != 0 || !m.Over || m.Winner != 0 {
			t.Errorf("player %+v, over %v, winner %d; want the last opponent out", p, m.Over, m.Winner)
		}
	})
	t.Run("overcharging", func(t *testing.T) {
		m := setup(
			Player{Pos: Vec{300, 100}, Facing: right, Health: overchargeDamage},
			Player{Pos: Vec{100, 300}, Facing: right},
			Player{Team: 1, Pos: Vec{600, 300}, Facing: left},
		)
		steps(m, Overcharge, Input{Shoot: true})
		if !m.Players[0].Out || m.Disc.Holder != NoPlayer || m.Over {
			t.Errorf("out %v, holder %d, over %v; want out without the disc, and the match to go on",
				m.Players[0].Out, m.Disc.Holder, m.Over)
		}
	})
}

// TestLastPlayersOutTogether has one Deathrow knock out the last player on both
// teams. The score must decide, whoever is listed first.
func TestLastPlayersOutTogether(t *testing.T) {
	for _, tt := range []struct {
		score  [2]int
		winner int
	}{{[2]int{2, 1}, 0}, {[2]int{1, 2}, 1}, {[2]int{1, 1}, NoTeam}} {
		for first := range 2 {
			m := setup(
				Player{Pos: Vec{400, 180}, Facing: right, Out: true},
				Player{Team: first, Pos: Vec{480, 172}, Facing: left, Health: 1},
				Player{Team: 1 - first, Pos: Vec{480, 188}, Facing: left, Health: 1},
			)
			m.Score = tt.score
			m.Disc = Disc{Pos: Vec{412, 180}, Vel: right.Scale(maxShotSpeed), State: DiscShot, Deathrow: true, Holder: NoPlayer}
			steps(m, 15, Input{})
			if !m.Over || m.Winner != tt.winner {
				t.Errorf("score %v, team %d listed first: over %v, winner %d; want winner %d", tt.score, first, m.Over, m.Winner, tt.winner)
			}
		}
	}
}

func TestGlancingDeathrowIsDeflected(t *testing.T) {
	m := setup(
		Player{Pos: Vec{400, 180}, Facing: right},
		Player{Team: 1, Pos: Vec{480, 190}, Facing: left},
	)
	shoot(m, FullCharge)
	steps(m, 15, Input{})
	if v := m.Disc.Vel; m.Players[1].Stun == 0 || v.X <= 0 || v.Y >= 0 {
		t.Errorf("stun %d, velocity %v; want the disc to carry on, turned away", m.Players[1].Stun, v)
	}
}

func TestDeathrowPassesOverStunnedPlayers(t *testing.T) {
	mid := CourtHeight / 2
	m := setup(
		Player{Pos: Vec{420, mid}, Facing: right},
		Player{Team: 1, Pos: Vec{CourtWidth - HoopInset - 30, mid}, Facing: left, Stun: 200},
	)
	shoot(m, FullCharge)
	steps(m, 40, Input{})
	if m.Explosions != 0 || m.Score != [2]int{1, 0} {
		t.Errorf("explosions %d, score %v; want a goal over the player on the floor", m.Explosions, m.Score)
	}
}

func TestDeathrowHitsTwoAtOnce(t *testing.T) {
	m := setup(
		Player{Pos: Vec{400, 180}, Facing: right},
		Player{Team: 1, Pos: Vec{480, 172}, Facing: left},
		Player{Team: 1, Pos: Vec{480, 188}, Facing: left},
	)
	shoot(m, FullCharge)
	steps(m, 15, Input{})
	if m.Players[1].Health != m.Players[2].Health {
		t.Errorf("health %d and %d, want the same damage", m.Players[1].Health, m.Players[2].Health)
	}
	if m.Players[1].Stun == 0 || m.Players[1].Stun != m.Players[2].Stun || m.Explosions != 1 {
		t.Errorf("stuns %d and %d, explosions %d; want both down from one impact", m.Players[1].Stun, m.Players[2].Stun, m.Explosions)
	}
	if v := m.Disc.Vel; v.X >= 0 || math.Abs(v.Y) > 1e-6 {
		t.Errorf("velocity %v, want straight back", v)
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
	if d.State != DiscLoose || d.Vel.Sub(Vec{1.5, 2}.Scale(flightDrag)).Len() > 1e-9 || d.Pos.Y != DiscRadius {
		t.Errorf("disc = %+v, want loose, reflected at half speed", d)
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
	if ShotReach(1, 0) <= ShotReach(30, 0) || ShotReach(30, 0) <= ShotReach(59, 0) {
		t.Error("reach should shrink with charge")
	}
	if ShotReach(30, 200) <= ShotReach(30, 0) {
		t.Error("reach should grow as the shot slows")
	}
}

// TestThrowsSlowToAStop throws the disc from the middle of a court long enough
// for it to stop before the wall.
func TestThrowsSlowToAStop(t *testing.T) {
	for _, tt := range []struct {
		name  string
		throw Disc
	}{
		{"pass", Disc{State: DiscPass, Vel: right.Scale(passSpeed)}},
		{"soft shot", Disc{State: DiscShot, Vel: right.Scale(minShotSpeed)}},
		// Started further along, or it would reach the wall first.
		{"Deathrow", Disc{State: DiscShot, Deathrow: true, Vel: right.Scale(maxShotSpeed / 2)}},
	} {
		d := tt.throw
		d.Pos, d.Holder = Vec{20, 180}, NoPlayer
		for tick := 0; d.Vel != (Vec{}); tick++ {
			before := d
			d.Advance()
			if d.Vel.X >= before.Vel.X || d.Vel.X < 0 {
				t.Fatalf("%s: speed went from %v to %v", tt.name, before.Vel.X, d.Vel.X)
			}
			if flying := d.Vel.Len() >= flightEnds; (d.State == DiscLoose) == flying || (d.Deathrow && !flying) {
				t.Fatalf("%s: %+v at speed %v", tt.name, d, d.Vel.Len())
			}
			if tick > 10*TicksPerSecond {
				t.Fatalf("%s: still moving", tt.name)
			}
		}
		if d.State != DiscLoose || d.Pos.X >= CourtWidth-DiscRadius {
			t.Errorf("%s: ended as %+v, want at rest before the wall", tt.name, d)
		}
	}
}

// TestShotRange checks ShotReach's idea of how far a shot gets against real
// shots at the hoop, and that a shot from beyond it doesn't score.
func TestShotRange(t *testing.T) {
	mid := CourtHeight / 2
	scores, far := 0, 0
	for from := 100.0; from <= 580; from += 20 {
		m := setup(Player{Pos: Vec{from, mid}, Facing: right})
		flown := m.Hoops[1].X - m.Disc.Pos.X
		// Aim is along the facing, so nobody moves.
		shoot(m, 1)
		steps(m, 4*TicksPerSecond, Input{})
		scored := m.Score[0] == 1
		// Within a tick's travel of the limit it can go either way.
		limit := (shotSpeed(1) - flightEnds) / (1 - flightDrag)
		if math.Abs(flown-limit) < 10 {
			continue
		}
		if reaches := !math.IsInf(ShotReach(1, flown), 1); scored != reaches {
			t.Errorf("from %v units: scored %v, but in range %v", flown, scored, reaches)
		}
		if scored {
			scores++
		} else {
			far++
		}
	}
	if scores == 0 || far == 0 {
		t.Errorf("%d scored and %d fell short, want some of both", scores, far)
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
	for first := range 2 {
		for round := 1; round <= Rounds; round++ {
			m := started(Teams[0], Teams[0])
			m.First, m.Round = first, round
			for range 120 {
				m.Step([]Input{0: {Move: right}, TeamSize: {Move: left}})
			}
			if h := m.Disc.Holder; h == NoPlayer || m.Players[h].Team != (first+round-1)%2 {
				t.Errorf("team %d first, round %d: player %d won the race", first, round, h)
			}
		}
	}
}

func TestDeathrowKnocksDownGoalkeeper(t *testing.T) {
	mid := CourtHeight / 2
	m := setup(
		Player{Pos: Vec{420, mid}, Facing: right},
		Player{Team: 1, Pos: Vec{CourtWidth - HoopInset - 26, mid}, Facing: left},
	)
	shoot(m, FullCharge)
	steps(m, 30, Input{})
	if m.Explosions != 1 || m.Players[1].Stun == 0 || m.Disc.Holder != NoPlayer || m.Score != [2]int{} {
		t.Errorf("explosions %d, stun %d, holder %d, score %v; want the goalkeeper down and no goal", m.Explosions, m.Players[1].Stun, m.Disc.Holder, m.Score)
	}
}
