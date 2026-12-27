package sim

import (
	"fmt"
	"strings"
)

// Team is a team's name and attributes. Attributes run from 1 to 10. Speed and
// Strength apply to every player; Defence and Teamwork only guide the AI.
type Team struct {
	Name     string
	Speed    int
	Strength int
	Defence  int
	Teamwork int
}

// Teams lists the playable teams.
var Teams = []Team{
	{Name: "Sea Cats", Speed: 9, Strength: 3, Defence: 5, Teamwork: 7},
	{Name: "Marines", Speed: 6, Strength: 6, Defence: 9, Teamwork: 7},
	{Name: "Demons", Speed: 5, Strength: 9, Defence: 8, Teamwork: 8},
	{Name: "Black Dragons", Speed: 8, Strength: 5, Defence: 6, Teamwork: 5},
}

// Key is the team's name as typed on the command line.
func (t Team) Key() string {
	return strings.ToLower(strings.ReplaceAll(t.Name, " ", ""))
}

// FindTeam looks a team up by its Key.
func FindTeam(key string) (Team, error) {
	var keys []string
	for _, t := range Teams {
		if t.Key() == key {
			return t, nil
		}
		keys = append(keys, t.Key())
	}
	return Team{}, fmt.Errorf("unknown team %q; choose from %s", key, strings.Join(keys, ", "))
}

// RunSpeed is how far the team's players run in a tick.
func (t Team) RunSpeed() float64 {
	return (110 + 2*float64(t.Speed)) / TicksPerSecond
}

// tackleStun is how many ticks the team's lunges knock someone down for.
func (t Team) tackleStun() int {
	return 20 + (t.Strength-1)*70/9
}

// knockSpeed is how fast the disc leaves a carrier who is tackled or hit.
func (t Team) knockSpeed() float64 {
	return (110 + 12*float64(t.Strength)) / TicksPerSecond
}

// damageScale multiplies the damage of the team's punches, kicks and
// Deathrows.
func (t Team) damageScale() float64 {
	return 1 + 0.04*float64(t.Strength-5)
}
