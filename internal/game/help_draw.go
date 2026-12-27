package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Layout of the help.
const (
	helpX          = 7
	helpY          = 24
	helpLineHeight = 16
	helpHintY      = ScreenHeight - 20
)

const helpHint = "Left/Right: page   Esc/Back: close"

func (h *help) draw(screen *ebiten.Image) {
	vector.FillRect(screen, 2, helpY-2, ScreenWidth-4, helpHintY-helpY+2, barColor, false)

	page := helpPages[h.page]
	printCentred(screen, h.heading(), 4)
	for i, line := range page.lines {
		ebitenutil.DebugPrintAt(screen, line, helpX, helpY+helpLineHeight*i)
	}
	printCentred(screen, helpHint, helpHintY)
}

func (h *help) heading() string {
	return fmt.Sprintf("Help %d/%d: %s", h.page+1, len(helpPages), helpPages[h.page].title)
}
