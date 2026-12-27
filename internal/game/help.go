package game

import "fmt"

// help explains the game, page by page.
type help struct {
	page  int
	steps steps
}

// update applies one tick of input and reports whether to close the help.
func (h *help) update(in buttons) bool {
	x, _ := h.steps.next(in)
	h.page = max(0, min(h.page+x, len(helpPages)-1))
	switch {
	case in.back:
		return true
	case in.confirm():
		if h.page == len(helpPages)-1 {
			return true
		}
		h.page++
	}
	return false
}

type helpPage struct {
	title string
	lines []string
}

var helpPages = []helpPage{
	{"Controls", []string{
		"Move with WASD, arrows, left stick or D-pad.",
		"",
		controlsRow("Keys", "Pad", "With the disc", "Without the disc"),
		actionRow(passButton, "Pass", "Switch player"),
		actionRow(shootButton, "Charge and shoot", "Punch, punch, kick"),
		actionRow(lungeButton, "-", "Lunge"),
		actionRow(blockButton, "Hold to block. With a direction, roll.", ""),
		"",
		"Enter, Escape, Start or Back pauses.",
		"",
		"Two players: in the team selection, press",
		lungeButton.name() + " on the second device to join.",
	}},
	{"The match", []string{
		"Score the most goals in four one-minute rounds,",
		"or knock out the whole other team.",
		"",
		"- The red team attacks the hoop on the right.",
		"- Only shots score. Passes go under the hoop.",
		"- Passes find a teammate by themselves. Shots go",
		"  exactly where you face.",
		"- Your player has a ring. When a teammate gets",
		"  the disc, you take over that player.",
		"- To knock the disc loose, kick or lunge at the",
		"  player who has it. Punches don't do that.",
	}},
	{"Fighting", []string{
		"- Deathrow: hold a shot for a second, until the",
		"  disc pulses green. It hurts and knocks down the",
		"  first player it hits, teammates included.",
		"- Hold it too long and you hurt yourself.",
		"- A lunge knocks down any opponent it reaches,",
		"  but a miss leaves you open for a moment.",
		"- A block stops punches and lunges from the",
		"  front, but not kicks or Deathrows.",
		"- Nothing hits you while you roll, but then you",
		"  need a moment to get up.",
		"- Little health comes back between rounds, and a",
		"  player without any is out for the match.",
	}},
}

func actionRow(a action, with, without string) string {
	return controlsRow(a.keyNames(), a.buttonName, with, without)
}

func controlsRow(keys, button, with, without string) string {
	return fmt.Sprintf("%-8s%-5s%-20s%s", keys, button, with, without)
}
