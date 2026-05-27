package game

import (
	"github.com/mike/go-alien-invasion/internal/entities"
	"github.com/mike/go-alien-invasion/pkg/settings"
)

// createFleet builds a 5-row alien fleet sized to fill the screen horizontally.
// Row types (top to bottom): 2, 1, 1, 0, 0  (Octopus, Squid, Squid, Crab, Crab).
func createFleet(s *settings.Settings) []*entities.Alien {
	sample := entities.NewAlien(0)
	aw, ah := sample.W, sample.H
	hGap, vGap := 14, 10

	colStep   := aw + hGap
	available := settings.ScreenWidth - 2*aw
	numCols   := available / colStep

	typeForRow := [5]int{2, 1, 1, 0, 0}
	const numRows = 5

	fleet := make([]*entities.Alien, 0, numRows*numCols)
	for row := 0; row < numRows; row++ {
		for col := 0; col < numCols; col++ {
			a := entities.NewAlien(typeForRow[row])
			a.X = float64(aw + col*colStep)
			a.Y = float64(80 + row*(ah+vGap))
			fleet = append(fleet, a)
		}
	}
	return fleet
}

// createShields builds four arch-shaped bunkers near the bottom of the screen.
func createShields() []*entities.ShieldBlock {
	const numBunkers = 4
	cols     := len(entities.ShieldTemplate[0])
	rows     := len(entities.ShieldTemplate)
	bunkerW  := cols * entities.BlockSize
	spacing  := settings.ScreenWidth / (numBunkers + 1)
	shieldY  := settings.ScreenHeight - 145

	blocks := make([]*entities.ShieldBlock, 0, numBunkers*cols*rows)
	for b := 0; b < numBunkers; b++ {
		cx     := spacing * (b + 1)
		startX := cx - bunkerW/2
		for r, row := range entities.ShieldTemplate {
			for c, filled := range row {
				if filled != 0 {
					blocks = append(blocks, entities.NewShieldBlock(
						startX+c*entities.BlockSize,
						shieldY+r*entities.BlockSize,
					))
				}
			}
		}
	}
	return blocks
}

// dropFleet shifts every alien down by FleetDropSpeed and reverses direction.
func dropFleet(aliens []*entities.Alien, s *settings.Settings) {
	for _, a := range aliens {
		a.Y += s.FleetDropSpeed
	}
	s.FleetDirection *= -1
}
