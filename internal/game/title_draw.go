package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"deathrowdemake/internal/sim"
)

// Letters of the name, as rows of pixels.
const (
	letterWidth  = 5
	letterHeight = 7
)

var letters = map[rune][letterHeight]string{
	'A': {" ### ", "#   #", "#   #", "#####", "#   #", "#   #", "#   #"},
	'D': {"#### ", "#   #", "#   #", "#   #", "#   #", "#   #", "#### "},
	'E': {"#####", "#    ", "#    ", "#### ", "#    ", "#    ", "#####"},
	'H': {"#   #", "#   #", "#   #", "#####", "#   #", "#   #", "#   #"},
	'K': {"#   #", "#  # ", "# #  ", "##   ", "# #  ", "#  # ", "#   #"},
	'M': {"#   #", "## ##", "# # #", "# # #", "#   #", "#   #", "#   #"},
	'O': {" ### ", "#   #", "#   #", "#   #", "#   #", "#   #", " ### "},
	'R': {"#### ", "#   #", "#   #", "#### ", "# #  ", "#  # ", "#   #"},
	'T': {"#####", "  #  ", "  #  ", "  #  ", "  #  ", "  #  ", "  #  "},
	'W': {"#   #", "#   #", "#   #", "# # #", "# # #", "## ##", "#   #"},
}

// Layout of the title.
const (
	nameY       = 44
	nameScale   = 6
	demakeY     = 98
	demakeScale = 3
	entriesY    = 150
	entryHeight = 18
)

func (t *title) draw(screen *ebiten.Image) {
	// Shapes come before any text, so that each stays in one batch.
	drawLetters(screen, "DEATHROW", nameY, nameScale, markerColor, teamColors[0])
	drawLetters(screen, "DEMAKE", demakeY, demakeScale, facingColor, lineColor)
	x := (ScreenWidth - glyphWidth*len(titleEntries[0].name)) / 2
	vector.FillCircle(screen, float32(x-14), float32(entriesY+entryHeight*t.entry+8), sim.DiscRadius, discColor, false)

	for i, e := range titleEntries {
		ebitenutil.DebugPrintAt(screen, e.name, x, entriesY+entryHeight*i)
	}
	printCentred(screen, titleHint, ScreenHeight-22)
}

const titleHint = "Up/Down: choose   Enter/Start: confirm"

// lettersWidth is how wide a word is in pixels of the given size.
func lettersWidth(word string, scale int) int {
	return scale * (len(word)*(letterWidth+1) - 1)
}

// drawLetters centres a word in large letters, which change from one colour at
// the top to another at the bottom and have a shadow.
func drawLetters(screen *ebiten.Image, word string, y, scale int, top, bottom color.RGBA) {
	left := (ScreenWidth - lettersWidth(word, scale)) / 2
	fill := func(offset int, colorOf func(row int) color.RGBA) {
		for i, letter := range word {
			for row, pixels := range letters[letter] {
				for col, pixel := range pixels {
					if pixel == '#' {
						px := left + scale*(i*(letterWidth+1)+col) + offset
						vector.FillRect(screen, float32(px), float32(y+scale*row+offset), float32(scale), float32(scale), colorOf(row), false)
					}
				}
			}
		}
	}
	fill(max(1, scale/3), func(int) color.RGBA { return barColor })
	fill(0, func(row int) color.RGBA { return mix(top, bottom, float64(row)/(letterHeight-1)) })
}
