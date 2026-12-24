package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"deathrowdemake/internal/game"
)

const windowScale = 3

func main() {
	ebiten.SetWindowTitle("Deathrow Demake")
	ebiten.SetWindowSize(game.ScreenWidth*windowScale, game.ScreenHeight*windowScale)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(game.New()); err != nil {
		log.Fatal(err)
	}
}
