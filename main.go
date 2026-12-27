package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"deathrowdemake/internal/game"
	"deathrowdemake/internal/sim"
)

const windowScale = 3

func main() {
	home := teamFlag("home", "seacats", "your team")
	away := teamFlag("away", "blackdragons", "the opposing team")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(flag.CommandLine.Output(), "unexpected argument %q\n", flag.Arg(0))
		flag.Usage()
		os.Exit(2) // as flag.Parse does for a mistake
	}

	ebiten.SetWindowTitle("Deathrow Demake")
	ebiten.SetWindowSize(game.ScreenWidth*windowScale, game.ScreenHeight*windowScale)
	ebiten.SetWindowSizeLimits(game.ScreenWidth, game.ScreenHeight, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	open := game.NewTitle
	if flag.NFlag() > 0 {
		open = game.New // the teams are already chosen
	}
	newGame := func() ebiten.Game { return open(*home, *away, rand.Uint64()) }
	if err := runGame(newGame); err != nil {
		log.Fatal(err)
	}
}

// teamFlag defines a flag that takes a team's key.
func teamFlag(name, key, usage string) *sim.Team {
	team, err := sim.FindTeam(key)
	if err != nil {
		log.Fatal(err)
	}
	flag.Func(name, fmt.Sprintf("%s, skipping the title and menu (default %s)", usage, key), func(s string) (err error) {
		team, err = sim.FindTeam(s)
		return err
	})
	return &team
}
