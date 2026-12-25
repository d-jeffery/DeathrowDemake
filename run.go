//go:build !mcp

package main

import "github.com/hajimehoshi/ebiten/v2"

func runGame(newGame func() ebiten.Game) error {
	return ebiten.RunGame(newGame())
}
