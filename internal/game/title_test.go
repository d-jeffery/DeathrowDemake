package game

import (
	"testing"

	"deathrowdemake/internal/sim"
)

func openTestTitle() *Game { return NewTitle(sim.Teams[1], sim.Teams[3], 7) }

func TestTitleLeadsToTheOthers(t *testing.T) {
	for name, confirm := range map[string]buttons{"start": pressStart, "pass": pressPass} {
		g := openTestTitle()
		if g.title == nil || g.menu != nil || g.match != nil || g.help != nil {
			t.Fatal("the game did not open at the title")
		}
		tap(g, pressDown, confirm)
		if g.help == nil {
			t.Fatalf("%s: the second entry did not open the help", name)
		}
		tap(g, pressBack)
		if g.help != nil || g.title == nil || g.title.entry != 1 {
			t.Fatalf("%s: closing the help did not return to the title", name)
		}
		tap(g, pressDown, confirm)
		if g.title != nil || g.menu == nil || g.menu.side != 0 {
			t.Fatalf("%s: the first entry did not open the menu", name)
		}
		if g.menu.teams != [2]int{1, 3} || g.seed != 7 {
			t.Errorf("%s: menu with teams %v and seed %d, want 1 and 3, and 7", name, g.menu.teams, g.seed)
		}
	}
}

func TestTitleMoves(t *testing.T) {
	g := openTestTitle()
	for range 5 {
		g.update(pressDown) // held since before the title opened
	}
	if g.title.entry != 0 {
		t.Error("a direction held from before moved")
	}
	for i, press := range []buttons{pressUp, pressUp, pressDown, pressDown} {
		tap(g, press)
		if want := (i + 1) % 2; g.title.entry != want {
			t.Errorf("press %d: entry %d, want %d", i, g.title.entry, want)
		}
	}
	g.update(buttons{})
	for range 6 {
		g.update(pressDown)
	}
	if g.title.entry != 1 {
		t.Error("holding down did not move exactly once")
	}
	tap(g, pressBack, pressLeft, pressRight)
	if g.title == nil {
		t.Error("another button left the title")
	}
}

func TestBackFromTheMenuToTheTitle(t *testing.T) {
	g := openTestMenu()
	tap(g, joinWith(firstGamepad, 1), pressDown, pressRight, pressBack)
	if g.menu == nil {
		t.Fatal("back left the menu from the second team")
	}
	tap(g, pressBack)
	if g.menu != nil || g.title == nil {
		t.Fatal("back did not open the title")
	}
	tap(g, joinWith(firstGamepad, 1), pressStart)
	if g.menu == nil || g.menu.teams != [2]int{1, 2} {
		t.Error("the title forgot the teams")
	}
	if g.second != (second{firstGamepad, 1}) {
		t.Errorf("second person is %+v, want them to stay as they were", g.second)
	}
}

func TestTitleFits(t *testing.T) {
	for word, scale := range map[string]int{"DEATHROW": nameScale, "DEMAKE": demakeScale} {
		if w := lettersWidth(word, scale); w > ScreenWidth-10 {
			t.Errorf("%s is %d pixels wide", word, w)
		}
		for _, letter := range word {
			for _, row := range letters[letter] {
				if len(row) != letterWidth {
					t.Errorf("%c has a row of %d pixels, want %d", letter, len(row), letterWidth)
				}
			}
		}
	}
	if bottom := entriesY + entryHeight*len(titleEntries); bottom > ScreenHeight-22 {
		t.Errorf("the entries end at %d, below the hint", bottom)
	}
}
