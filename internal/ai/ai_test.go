package ai

import (
	"fmt"
	"math"
	"sync"
	"testing"

	"deathrowdemake/internal/sim"
)

var average = sim.Team{Name: "Average", Speed: 5, Strength: 5, Defence: 5, Teamwork: 5}

// newMatch returns a match whose countdown is over.
func newMatch() *sim.Match {
	m := sim.NewMatch(average, average)
	m.Break = 0
	return m
}

// give hands player i the disc.
func give(m *sim.Match, i int) {
	m.Disc = sim.Disc{Pos: m.Players[i].Pos, State: sim.DiscHeld, Holder: i}
}

// bench takes players out of play for the whole test.
func bench(m *sim.Match, players ...int) {
	for _, i := range players {
		m.Players[i].Stun = 1 << 30
	}
}

// play steps the match with AI for everyone until done returns true, and
// reports whether it did within the given ticks.
func play(m *sim.Match, b *Brain, ticks int, done func() bool) bool {
	in := make([]sim.Input, len(m.Players))
	for range ticks {
		b.Inputs(m, nil, in)
		m.Step(in)
		if done() {
			return true
		}
	}
	return false
}

func TestHumanPlayerIsLeftAlone(t *testing.T) {
	m := newMatch()
	b := New(1)
	in := make([]sim.Input, len(m.Players))
	for range 60 {
		b.Inputs(m, []int{0}, in)
		if in[0] != (sim.Input{}) {
			t.Fatalf("input for the human player: %+v", in[0])
		}
		m.Step(in)
	}
}

func TestNearestPlayerFetchesDisc(t *testing.T) {
	m := newMatch()
	bench(m, 4, 5, 6, 7)
	m.Disc.Pos = sim.Vec{X: 230, Y: 60} // closest to player 1
	if !play(m, New(1), 120, func() bool { return m.Disc.Holder != sim.NoPlayer }) {
		t.Fatal("nobody fetched the disc")
	}
	if m.Disc.Holder != 1 {
		t.Errorf("holder = %d, want 1", m.Disc.Holder)
	}
}

func TestSomeoneChasesWhenHumanIsNearest(t *testing.T) {
	m := newMatch()
	bench(m, 4, 5, 6, 7)
	b := New(1)
	in := make([]sim.Input, len(m.Players))
	for range 180 {
		b.Inputs(m, []int{0}, in) // player 0, the nearest, stands still
		m.Step(in)
		if m.Disc.Holder != sim.NoPlayer {
			return
		}
	}
	t.Error("the AI left the disc to an idle human")
}

func TestKeeperStaysHome(t *testing.T) {
	m := newMatch()
	keeper := sim.TeamSize - 1
	play(m, New(1), 20*sim.TicksPerSecond, func() bool {
		if m.Disc.Holder == keeper {
			return true // from here on the keeper is a carrier
		}
		if d := dist(m.Players[keeper].Pos, ownHoop(m, 0)); d > keeperReach+60 {
			t.Fatalf("keeper is %v from the hoop", d)
		}
		return false
	})
}

// TestKeeperStopsRunToHoop has a carrier run straight at the hoop, which once
// took them past the goalkeeper nearly every time.
func TestKeeperStopsRunToHoop(t *testing.T) {
	const runs = 100
	stopped := 0
	for seed := range uint64(runs) {
		m := newMatch()
		bench(m, 1, 2, 3, 4, 5, 6)
		hoop := targetHoop(m, 0)
		m.Players[0].Pos = hoop.Add(sim.Vec{X: -120, Y: float64(seed%5)*30 - 60})
		give(m, 0)
		b := New(seed)
		in := make([]sim.Input, len(m.Players))
		for range 3 * sim.TicksPerSecond {
			b.Inputs(m, []int{0}, in)
			in[0] = sim.Input{Move: unit(hoop.Sub(m.Players[0].Pos))}
			m.Step(in)
			if m.Disc.Holder != 0 {
				stopped++
				break
			}
			if dist(m.Players[0].Pos, hoop) < 12 {
				break
			}
		}
	}
	t.Logf("stopped %d of %d runs", stopped, runs)
	if stopped < runs/2 {
		t.Errorf("the goalkeeper stopped %d of %d runs to the hoop, want at least half", stopped, runs)
	}
}

func TestCarrierScoresWhenUnopposed(t *testing.T) {
	m := newMatch()
	bench(m, 1, 2, 3, 4, 5, 6, 7)
	give(m, 0)
	if !play(m, New(1), 20*sim.TicksPerSecond, func() bool { return m.Score[0] > 0 }) {
		t.Error("no goal by an unopposed carrier")
	}
}

func TestPressedCarrierPasses(t *testing.T) {
	m := newMatch()
	bench(m, 3, 5, 6, 7)
	m.Players[4].Pos = m.Players[0].Pos.Add(sim.Vec{X: 30})
	give(m, 0)
	in := make([]sim.Input, len(m.Players))
	b := New(1)
	for range 2 * sim.TicksPerSecond {
		b.Inputs(m, nil, in)
		in[4] = sim.Input{} // stands in the way without tackling
		m.Step(in)
		if m.Disc.State == sim.DiscPass {
			return
		}
	}
	t.Error("a pressed carrier with open teammates did not pass")
}

func TestPresserHitsCarrier(t *testing.T) {
	m := newMatch()
	bench(m, 1, 2, 3, 5, 6, 7)
	m.Players[4].Stun = 5 * sim.TicksPerSecond
	m.Players[4].Pos = m.Players[0].Pos.Add(sim.Vec{X: 18})
	give(m, 4)
	if !play(m, New(1), 5*sim.TicksPerSecond, func() bool { return m.Players[4].Hits > 0 }) {
		t.Error("nobody hit a helpless carrier")
	}
}

// brawl has player 1 hit by hitter while player 0 looks after the disc, and
// reports whether player 1 lands a hit on them.
func brawl(hitter int) bool {
	m := sim.NewMatch(sim.Team{Name: "Strong", Speed: 5, Strength: 10, Defence: 5, Teamwork: 5}, average)
	m.Break = 0
	for i := range m.Players {
		if i > 1 {
			m.Players[i].Stun = 1 << 30
		}
	}
	m.Players[hitter].Pos = m.Players[1].Pos.Add(sim.Vec{X: 40})
	give(m, 0)
	b := New(1)
	in := make([]sim.Input, len(m.Players))
	for range 10 {
		m.Players[1].Hits++ // stands in for a series of punches
		m.Players[1].HitBy = hitter
		for range sim.TicksPerSecond {
			b.Inputs(m, []int{0}, in)
			m.Step(in)
			if m.Players[hitter].HitBy == 1 {
				return true
			}
		}
	}
	return false
}

func TestHitsBackAtOpponentsOnly(t *testing.T) {
	if !brawl(5) {
		t.Error("player did not hit back at an opponent")
	}
	if brawl(2) {
		t.Error("player hit back at a teammate")
	}
}

// Above maxTemper, strength makes nobody angrier for longer or likelier to hit
// back, and they back off at the same health.
func TestTemperIsLimited(t *testing.T) {
	const hits = 2000
	reaction := func(strength int) (ticks, fled int) {
		team := average
		team.Strength = strength
		m, b := sim.NewMatch(team, average), New(1)
		for range hits {
			m.Players[0].Hits++
			m.Players[0].HitBy = 4
			b.feel(m, 0)
			if g := b.grudges[0]; g.flee {
				fled++
			} else {
				ticks = g.ticks
			}
		}
		return ticks, fled
	}
	weakTicks, weakFled := reaction(maxTemper - 3)
	ticks, fled := reaction(maxTemper)
	strongTicks, strongFled := reaction(maxTemper + 3)
	if weakTicks >= ticks || weakFled <= fled+hits/20 {
		t.Errorf("weak: angry for %d ticks, fled %d times; at the limit %d and %d", weakTicks, weakFled, ticks, fled)
	}
	if strongTicks != ticks || strongFled != fled {
		t.Errorf("strong: angry for %d ticks, fled %d times; want %d and %d as at the limit", strongTicks, strongFled, ticks, fled)
	}

	strong := average
	strong.Strength = maxTemper + 3
	for seed := range uint64(20) {
		m, b := sim.NewMatch(strong, average), New(seed)
		m.Players[0].Health, m.Players[0].Hits, m.Players[0].HitBy = 45-3*maxTemper-1, 1, 4
		if b.feel(m, 0); !b.grudges[0].flee {
			t.Fatal("a strong player low on health did not back off")
		}
	}
}

func TestWeakPlayerBacksOff(t *testing.T) {
	m := newMatch()
	bench(m, 0, 2, 3, 4, 6, 7)
	b := New(1)
	p, foe := &m.Players[1], &m.Players[5]
	p.Health = 10
	foe.Pos = p.Pos.Add(sim.Vec{X: 20})
	p.Hits, p.HitBy = 1, 5
	in := make([]sim.Input, len(m.Players))
	for range 40 {
		b.Inputs(m, []int{5}, in)
		if in[1].Attack {
			t.Fatal("a player on their last legs hit back")
		}
		m.Step(in)
	}
	if d := dist(p.Pos, foe.Pos); d < 60 {
		t.Errorf("only got %v away", d)
	}
}

func TestGoalIsCoveredForHuman(t *testing.T) {
	m := newMatch()
	m.Players[0].Out, m.Players[1].Out = true, true
	m.Players[3].Pos = sim.Vec{X: 500, Y: 300}
	if !isKeeper(m, people{3: true}, 2) {
		t.Error("the last AI teammate should cover the goal for the human")
	}

	m = newMatch()
	give(m, 3)
	if !isKeeper(m, people{}, 2) {
		t.Error("nobody covers for a goalkeeper carrying the disc")
	}

	// The cover actually gets there.
	m = newMatch()
	bench(m, 4, 5, 6, 7)
	b := New(1)
	in := make([]sim.Input, len(m.Players))
	m.Players[3].Pos = sim.Vec{X: 500, Y: 300}
	m.Disc.Pos = sim.Vec{X: 600, Y: 340}
	for range 3 * sim.TicksPerSecond {
		b.Inputs(m, []int{3}, in)
		m.Step(in)
	}
	if d := dist(m.Players[2].Pos, ownHoop(m, 0)); d > 50 {
		t.Errorf("the covering player is %v from the hoop", d)
	}
}

func TestDownedKeeperIsCovered(t *testing.T) {
	m := newMatch()
	m.Players[3].Stun = coverStun
	if !isKeeper(m, people{}, 3) {
		t.Error("a goalkeeper about to get up should stay the goalkeeper")
	}
	m.Players[3].Stun++
	if !isKeeper(m, people{}, 2) || isKeeper(m, people{}, 3) {
		t.Error("nobody covers for a goalkeeper on the floor")
	}
	bench(m, 0, 1)
	if isKeeper(m, people{}, 2) {
		t.Error("the only one standing left the disc to cover the goal")
	}
}

// TestLateChargeIsAttacked counts how often a defender lunges at a carrier,
// early and late in a charge. Late in one, they do so even within reach of a
// punch, which wouldn't stop the charge.
func TestLateChargeIsAttacked(t *testing.T) {
	lunges := func(charge int, away float64) (n int) {
		b := New(1)
		in := make([]sim.Input, 8)
		for range 2000 {
			m := newMatch()
			bench(m, 1, 2, 5, 6)
			m.Players[0].Pos = sim.Vec{X: 320, Y: 180}
			m.Players[4].Pos = sim.Vec{X: 320 + away, Y: 180}
			m.Players[4].Facing = sim.Vec{X: -1}
			give(m, 0)
			m.Players[0].Charge = charge
			b.minds[4].role = rolePress
			b.Inputs(m, []int{0}, in)
			if in[4].Lunge {
				n++
			}
		}
		return n
	}
	for _, away := range []float64{20, 35} {
		early, late := lunges(nearlyCharged-1, away), lunges(nearlyCharged, away)
		if late < 4*max(early, 1) {
			t.Errorf("%v away: %d lunges early in the charge and %d late, want many more late", away, early, late)
		}
	}
}

func TestHumanAtTheHoopRelievesTheKeeper(t *testing.T) {
	const human, keeper = 0, 3
	for name, tt := range map[string]struct {
		away  float64 // of the human from their hoop
		setup func(m *sim.Match)
		want  bool
	}{
		"close":    {away: reliefRange - 5},
		"too far":  {away: reliefRange + 5, want: true},
		"stunned":  {away: 40, setup: func(m *sim.Match) { m.Players[human].Stun = 10 }, want: true},
		"carrying": {away: 40, setup: func(m *sim.Match) { give(m, human) }, want: true},
	} {
		m := newMatch()
		m.Players[human].Pos = ownHoop(m, 0).Add(sim.Vec{X: tt.away})
		if tt.setup != nil {
			tt.setup(m)
		}
		if got := isKeeper(m, people{human: true}, keeper); got != tt.want {
			t.Errorf("%s: goalkeeper %v, want %v", name, got, tt.want)
		}
	}
	m := newMatch()
	m.Players[4].Pos = ownHoop(m, 0)
	if !isKeeper(m, people{4: true}, keeper) {
		t.Error("an opponent at the hoop sent the goalkeeper away")
	}
}

func TestCrowding(t *testing.T) {
	hoop := targetHoop(newMatch(), 0)
	for name, tt := range map[string]struct {
		carrier float64         // distance from the hoop
		others  map[int]float64 // the same for some opponents
		out     int             // an opponent who can't act
		want    int
	}{
		"goalkeeper alone": {150, map[int]float64{7: 26}, 0, sim.NoPlayer},
		"two":              {150, map[int]float64{7: 26, 4: 45}, 0, 4},
		"three":            {150, map[int]float64{7: 26, 4: 45, 5: 80}, 0, 5},
		"second far out":   {150, map[int]float64{7: 26, 4: crowdRange + 5}, 0, sim.NoPlayer},
		"second stunned":   {150, map[int]float64{7: 26, 4: 45}, 4, sim.NoPlayer},
		"carrier far away": {clearFrom + 5, map[int]float64{7: 26, 4: 45}, 0, sim.NoPlayer},
	} {
		m := newMatch()
		for i := 4; i < 8; i++ {
			m.Players[i].Pos = sim.Vec{X: 100, Y: 100}
		}
		for i, d := range tt.others {
			m.Players[i].Pos = hoop.Sub(sim.Vec{X: d})
		}
		if tt.out != 0 {
			m.Players[tt.out].Stun = 10
		}
		m.Players[0].Pos = hoop.Sub(sim.Vec{X: tt.carrier})
		give(m, 0)
		if got := crowding(m, 0); got != tt.want {
			t.Errorf("%s: %d, want %d", name, got, tt.want)
		}
	}
}

// TestTeammatesMakeRoom has a carrier wait while two opponents crowd the hoop.
// Teammates may take a while, since they sometimes neglect to help.
func TestTeammatesMakeRoom(t *testing.T) {
	for seed := range uint64(10) {
		m := newMatch()
		bench(m, 3, 5, 6)
		hoop := targetHoop(m, 0)
		m.Players[0].Pos = hoop.Sub(sim.Vec{X: 150})
		m.Players[1].Pos = hoop.Sub(sim.Vec{X: 150, Y: 80})
		m.Players[4].Pos = hoop.Sub(sim.Vec{X: 45})
		m.Players[7].Pos = hoop.Sub(sim.Vec{X: 15})
		give(m, 0)
		b := New(seed)
		in := make([]sim.Input, len(m.Players))
		for range 6 * sim.TicksPerSecond {
			b.Inputs(m, []int{0, 4, 7}, in)
			m.Step(in)
			if m.Players[4].Stun > 0 {
				break
			}
		}
		if m.Players[4].Stun == 0 {
			t.Errorf("seed %d: nobody knocked over the opponent in front", seed)
		}
	}
}

// TestThreat has player 0 charge a shot. By default opponent 4 is next to them
// and players 1 and 2 are near.
func TestThreat(t *testing.T) {
	carrier := sim.Vec{X: 400, Y: 180}
	for name, tt := range map[string]struct {
		change func(m *sim.Match, b *Brain, human *people)
		escort int // who goes, or sim.NoPlayer
	}{
		"nearest goes":      {func(*sim.Match, *Brain, *people) {}, 1},
		"short charge":      {func(m *sim.Match, _ *Brain, _ *people) { m.Players[0].Charge = protectFrom - 1 }, sim.NoPlayer},
		"opponent far away": {func(m *sim.Match, _ *Brain, _ *people) { m.Players[4].Pos.X += threatRange }, sim.NoPlayer},
		"opponent down":     {func(m *sim.Match, _ *Brain, _ *people) { m.Players[4].Stun = 10 }, sim.NoPlayer},
		"nearest down":      {func(m *sim.Match, _ *Brain, _ *people) { m.Players[1].Stun = 10 }, 2},
		"nearest is human":  {func(_ *sim.Match, _ *Brain, h *people) { h[1] = true }, 2},
		"nearest neglects":  {func(_ *sim.Match, b *Brain, _ *people) { b.minds[1].helping = false }, 2},
		"farther opponent":  {func(m *sim.Match, _ *Brain, _ *people) { m.Players[5].Pos = carrier.Add(sim.Vec{X: 50}) }, 1},
		"only goalkeeper": {func(m *sim.Match, _ *Brain, _ *people) {
			m.Players[1].Out, m.Players[2].Out = true, true
			m.Players[3].Pos = carrier.Add(sim.Vec{Y: 30})
		}, sim.NoPlayer},
		"teammates far away": {func(m *sim.Match, _ *Brain, _ *people) {
			m.Players[1].Pos, m.Players[2].Pos = sim.Vec{X: 100, Y: 180}, sim.Vec{X: 100, Y: 100}
		}, sim.NoPlayer},
	} {
		m, b, human := newMatch(), New(1), people{0: true}
		for i := 4; i < 8; i++ {
			m.Players[i].Pos = sim.Vec{X: 700, Y: 40 * float64(i)}
		}
		m.Players[0].Pos = carrier
		m.Players[1].Pos = carrier.Add(sim.Vec{Y: 40})
		m.Players[2].Pos = carrier.Add(sim.Vec{Y: -60})
		m.Players[4].Pos = carrier.Add(sim.Vec{X: 20})
		give(m, 0)
		m.Players[0].Charge = protectFrom
		for i := range b.minds {
			b.minds[i].helping = true
		}
		tt.change(m, b, &human)
		for i := 1; i < sim.TeamSize; i++ {
			want := sim.NoPlayer
			if i == tt.escort {
				want = 4
			}
			if got := b.threat(m, human, i); got != want {
				t.Errorf("%s: player %d goes for %d, want %d", name, i, got, want)
			}
		}
	}
}

// TestTeammatesProtectCharge has a person charge with an opponent beside them
// who does nothing. Usually a teammate nearby knocks the opponent over in time.
func TestTeammatesProtectCharge(t *testing.T) {
	const seeds = 40
	protected := func(charging bool) (n int) {
		for seed := range uint64(seeds) {
			m := newMatch()
			bench(m, 5, 6, 7)
			m.Players[0].Pos = sim.Vec{X: 400, Y: 180}
			m.Players[1].Pos = sim.Vec{X: 380, Y: 230}
			m.Players[4].Pos = sim.Vec{X: 430, Y: 180}
			give(m, 0)
			if charging {
				m.Players[0].Charge = protectFrom
			}
			b := New(seed)
			in := make([]sim.Input, len(m.Players))
			for range 40 {
				b.Inputs(m, []int{0, 4}, in)
				in[0].Shoot = charging
				m.Step(in)
				if m.Players[4].Stun > 0 {
					n++
					break
				}
			}
		}
		return n
	}
	with, without := protected(true), protected(false)
	t.Logf("opponent knocked over in %d of %d charges, and %d times without charging", with, seeds, without)
	if with < seeds/2 {
		t.Errorf("only %d of %d charges were protected", with, seeds)
	}
	if without > seeds/10 {
		t.Errorf("knocked the opponent over %d of %d times although nobody was charging", without, seeds)
	}
}

func TestKeeperIsReplacedAfterKnockout(t *testing.T) {
	m := newMatch()
	if !isKeeper(m, people{}, 3) || isKeeper(m, people{}, 2) {
		t.Fatal("the last player should be the goalkeeper")
	}
	m.Players[3].Out = true
	if !isKeeper(m, people{}, 2) || isKeeper(m, people{}, 3) {
		t.Error("the next player should take over the goal")
	}
	m.Players[1].Out, m.Players[2].Out = true, true
	if isKeeper(m, people{}, 0) {
		t.Error("a lone survivor should play outfield")
	}
}

func TestSameSeedSameMatch(t *testing.T) {
	final := func(seed uint64) string {
		m := newMatch()
		play(m, New(seed), 60*sim.TicksPerSecond, func() bool { return false })
		return fmt.Sprint(m.Score, m.Players, m.Disc)
	}
	if final(1) != final(1) {
		t.Error("the same seed gave different matches")
	}
	if final(1) == final(2) {
		t.Error("different seeds gave the same match")
	}
}

// TestMatches plays every pairing several times, to the end. It guards
// against changes that make matches stall or one team unbeatable.
func TestMatches(t *testing.T) {
	const seeds = 24
	for a, home := range sim.Teams {
		for _, away := range sim.Teams[a+1:] {
			t.Run(home.Key()+"-"+away.Key(), func(t *testing.T) {
				t.Parallel()
				var mu sync.Mutex
				var wins, goals [2]int
				var knockouts int
				var wg sync.WaitGroup
				for seed := range uint64(seeds) {
					wg.Go(func() {
						m := sim.NewMatch(home, away)
						m.First = int(seed % 2)
						held, last := 0, sim.NoPlayer
						// Breaks add a few seconds to the rounds.
						limit := 2 * sim.Rounds * sim.RoundTicks
						over := play(m, New(seed), limit, func() bool {
							if m.Break > 0 {
								held = 0
							}
							if m.Over {
								return true
							}
							h := m.Disc.Holder
							if h != last {
								held, last = 0, h
							}
							// With NoPlayer this counts how long the disc is free.
							held++
							if held > 8*sim.TicksPerSecond {
								t.Errorf("seed %d: holder has been %d for too long", seed, h)
								return true
							}
							for i := range m.Players {
								if m.Players[i].Charge > sim.Overcharge-20 {
									t.Errorf("seed %d: player %d nearly overcharged", seed, i)
									return true
								}
							}
							return false
						})
						if !over {
							t.Errorf("seed %d: the match never ended", seed)
						}
						mu.Lock()
						defer mu.Unlock()
						goals[0] += m.Score[0]
						goals[1] += m.Score[1]
						for i := range m.Players {
							if m.Players[i].Out {
								knockouts++
							}
						}
						if m.Winner != sim.NoTeam {
							wins[m.Winner]++
						}
					})
				}
				wg.Wait()
				t.Logf("wins %v, goals %v, %d knockouts in %d matches", wins, goals, knockouts, seeds)
				if goals[0] < seeds || goals[1] < seeds {
					t.Errorf("goals = %v over %d matches; a side hardly scores", goals, seeds)
				}
				if wins[0] == seeds || wins[1] == seeds {
					t.Errorf("wins = %v; one team always wins", wins)
				}
			})
		}
	}
}

func TestPunchedCarrierStillAims(t *testing.T) {
	m := newMatch()
	bench(m, 1, 2, 3, 4, 5, 6, 7)
	p := &m.Players[0]
	p.Pos = sim.Vec{X: 430, Y: 120}
	give(m, 0)
	b := New(1)
	in := make([]sim.Input, len(m.Players))
	punched := false
	for range 10 * sim.TicksPerSecond {
		b.Inputs(m, nil, in)
		m.Step(in)
		if !punched && p.Charge == 10 {
			// What a punch leaves behind, facing away from the hoop.
			punched = true
			p.Stun, p.Facing = 8, sim.Vec{X: -1}
		}
		if m.Disc.State == sim.DiscShot {
			break
		}
	}
	hoop, d := targetHoop(m, 0), m.Disc
	if !punched || d.State != sim.DiscShot || d.Vel.X <= 0 {
		t.Fatalf("punched %v, disc = %+v; want a shot forward", punched, d)
	}
	if y := d.Pos.Y + d.Vel.Y*(hoop.X-d.Pos.X)/d.Vel.X; math.Abs(y-hoop.Y) > sim.HoopRadius {
		t.Errorf("the shot passes the hoop at %v, want near %v", y, hoop.Y)
	}
}

func TestPlayersDefendThemselves(t *testing.T) {
	const matches = 20
	blocks, rolls := 0, 0
	for seed := range uint64(matches) {
		m := sim.NewMatch(sim.Teams[1], sim.Teams[2])
		before := make([]sim.Player, len(m.Players))
		copy(before, m.Players)
		play(m, New(seed), 2*sim.Rounds*sim.RoundTicks, func() bool {
			for i, p := range m.Players {
				if p.Blocking && !before[i].Blocking {
					blocks++
				}
				if p.Roll > before[i].Roll {
					rolls++
				}
			}
			copy(before, m.Players)
			return m.Over
		})
	}
	t.Logf("%d blocks and %d rolls in %d matches", blocks, rolls, matches)
	if blocks < matches || rolls < matches {
		t.Errorf("%d blocks and %d rolls in %d matches, want at least one of each a match", blocks, rolls, matches)
	}
}

// TestDodgesDeathrow has a Deathrow fly at a player. The goalkeeper must stay
// put, or it would go in.
func TestDodgesDeathrow(t *testing.T) {
	dodged := func(keeper bool) (n int) {
		for seed := range uint64(300) {
			m := newMatch()
			target := 4
			bench(m, 1, 2, 3, 6)
			if keeper {
				target = 7
				bench(m, 4)
			} else {
				bench(m, 5)
			}
			m.Players[target].Pos = sim.Vec{X: 500, Y: 180}
			m.Disc = sim.Disc{Pos: sim.Vec{X: 400, Y: 180}, Vel: sim.Vec{X: 8}, State: sim.DiscShot, Deathrow: true, Holder: sim.NoPlayer}
			if play(m, New(seed), 12, func() bool { return m.Players[target].Roll > 0 }) {
				n++
			}
		}
		return n
	}
	outfield, keeper := dodged(false), dodged(true)
	t.Logf("dodged %d of 300 outfield, %d as the goalkeeper", outfield, keeper)
	if outfield == 0 || outfield > 200 || keeper != 0 {
		t.Errorf("dodged %d of 300 Deathrows, and %d as the goalkeeper; want some, and none", outfield, keeper)
	}
}

// TestBlockDoesNotLast has a person hold block with the disc. The AI must get it
// from them in the end.
func TestBlockDoesNotLast(t *testing.T) {
	m := newMatch()
	bench(m, 1, 2, 3, 7)
	give(m, 0)
	b, in := New(1), make([]sim.Input, len(m.Players))
	for range 20 * sim.TicksPerSecond {
		b.Inputs(m, []int{0}, in)
		in[0] = sim.Input{Block: true}
		m.Step(in)
		if m.Disc.Holder != 0 {
			return
		}
	}
	t.Error("nobody got the disc from a player who holds block")
}
