package game

import (
	"math"

	"deathrowdemake/internal/sim"
)

// cameraEase is the fraction of the remaining distance covered each tick.
const cameraEase = 0.15

// camera maps court coordinates to screen pixels. x and y are the court
// position of the screen's top-left corner.
type camera struct{ x, y float64 }

// lookAt centres the view on target at once, without showing anything outside
// the court.
func (c *camera) lookAt(target sim.Vec) {
	c.x = max(0, min(target.X-ScreenWidth/2, sim.CourtWidth-ScreenWidth))
	c.y = max(0, min(target.Y-ScreenHeight/2, sim.CourtHeight-ScreenHeight))
}

// follow eases the view toward target.
func (c *camera) follow(target sim.Vec) {
	var want camera
	want.lookAt(target)
	c.x += (want.x - c.x) * cameraEase
	c.y += (want.y - c.y) * cameraEase
}

// toScreen returns whole pixels. The camera offset is rounded separately so
// that everything standing still scrolls together.
func (c *camera) toScreen(p sim.Vec) (x, y float32) {
	return float32(math.Round(p.X) - math.Round(c.x)), float32(math.Round(p.Y) - math.Round(c.y))
}
