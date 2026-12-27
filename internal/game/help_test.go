package game

import (
	"reflect"
	"strings"
	"testing"

	"deathrowdemake/internal/sim"
)

var pressLunge = buttons{play: [maxPeople]sim.Input{{Lunge: true}}}

func openTestHelp() *Game {
	g := openTestTitle()
	tap(g, pressDown, pressStart)
	return g
}

func TestHelpPages(t *testing.T) {
	g := openTestHelp()
	last := len(helpPages) - 1
	for i, step := range []struct {
		in   buttons
		page int
	}{
		{pressLeft, 0}, {pressRight, 1}, {pressRight, last}, {pressRight, last},
		{pressLeft, 1}, {pressUp, 1}, {pressPass, last},
	} {
		tap(g, step.in)
		if g.help == nil || g.help.page != step.page {
			t.Fatalf("step %d: help is %+v, want page %d", i, g.help, step.page)
		}
	}

	g = openTestHelp()
	g.update(pressRight) // such as someone still running into the pause
	if g.help.page != 0 {
		t.Error("a direction held from before turned the page")
	}
	g.update(buttons{})
	for range 5 {
		g.update(pressRight)
	}
	if g.help.page != 1 {
		t.Errorf("holding right turned to page %d, want 1", g.help.page)
	}
}

func TestHelpCloses(t *testing.T) {
	for name, confirm := range map[string]buttons{"start": pressStart, "pass": pressPass} {
		g := openTestHelp()
		for range helpPages {
			if g.help == nil {
				t.Fatalf("%s closed the help early", name)
			}
			tap(g, confirm)
		}
		if g.help != nil || g.title == nil {
			t.Errorf("%s on the last page did not return to the title", name)
		}
	}
	g := openTestHelp()
	tap(g, pressBack)
	if g.help != nil || g.title == nil {
		t.Error("back did not return to the title")
	}
}

func TestHelpDuringAPause(t *testing.T) {
	secondLunge := buttons{play: [maxPeople]sim.Input{{}, {Lunge: true}}}
	for name, open := range map[string]buttons{"first": pressLunge, "second": secondLunge} {
		g := playing()
		before := g.snapshot()
		g.update(pressStart)
		tap(g, open)
		if g.help == nil {
			t.Fatalf("the %s person's lunge did not open the help", name)
		}
		tap(g, pressStart, pressPass, pressLunge)
		if g.help == nil || !g.paused {
			t.Fatal("paging through the help ended it or the pause")
		}
		g.update(pressStart) // closes the last page
		if g.help != nil || !g.paused {
			t.Fatal("closing the help did not return to the pause")
		}
		tap(g, open, pressBack)
		if g.help != nil || !g.paused || g.match == nil {
			t.Fatal("back did not return to the pause")
		}
		tap(g, pressStart)
		if after := g.snapshot(); !reflect.DeepEqual(before, after) {
			t.Error("the help changed the match")
		}
	}
}

func TestPauseGoesOnBehindTheHelp(t *testing.T) {
	g := newGame(0)
	held := buttons{play: [maxPeople]sim.Input{{Shoot: true, Block: true}}}
	tap(g, pressStart, pressLunge, buttons{lostGamepad: true}, held)
	closing, resume := held, held
	closing.back, resume.start = true, true
	g.update(closing)
	if g.help != nil || !g.paused || !g.lostGamepad {
		t.Error("the pause does not report a gamepad lost behind the help")
	}
	g.update(resume)
	g.update(held)
	if p := &g.match.Players[0]; g.paused || p.Attack != sim.NoMove || p.Blocking {
		t.Errorf("buttons pressed behind the help did something after resuming: %+v", p)
	}
}

func TestHelpOnlyOpensWhilePaused(t *testing.T) {
	g := playing()
	tap(g, pressLunge)
	g.match.Over = true
	tap(g, pressLunge)
	if g.help != nil {
		t.Error("lunge opened the help outside a pause")
	}
}

// The panel holds a fixed number of lines, and wider ones would be cut off.
func TestHelpFits(t *testing.T) {
	for i, page := range helpPages {
		if bottom := helpY + helpLineHeight*len(page.lines); bottom > helpHintY {
			t.Errorf("%s ends at %d, below the hint", page.title, bottom)
		}
		for _, line := range page.lines {
			if right := helpX + glyphWidth*len(line); right > ScreenWidth-helpX {
				t.Errorf("%q ends at %d", line, right)
			}
		}
		if w := glyphWidth * len((&help{page: i}).heading()); w > ScreenWidth {
			t.Errorf("the heading of %s is %d pixels wide", page.title, w)
		}
	}
}

func TestHelpNamesEveryButton(t *testing.T) {
	text := strings.Join(helpPages[0].lines, "\n")
	for _, want := range []string{"J or Z  A ", "K or X  X ", "L or C  Y ", "I or V  B "} {
		if !strings.Contains(text, want) {
			t.Errorf("the controls lack %q", want)
		}
	}
	if !strings.Contains(pauseHelp, "L or Y: help") {
		t.Errorf("the pause does not say how to open the help: %q", pauseHelp)
	}
}
