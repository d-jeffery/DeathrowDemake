//go:build mcp

package main

import (
	ebitenmcp "github.com/bstkhq/go-ebiten-mcp"
	"github.com/hajimehoshi/ebiten/v2"
)

// runGame also serves MCP when EBITEN_MCP_ADDR is set. It is behind a build tag
// because the server would nearly double the size of the web version.
func runGame(newGame func() ebiten.Game) error {
	return ebitenmcp.RunGame(newGame(), ebitenmcp.WithFactory(newGame))
}
