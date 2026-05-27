package entities

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// BlockSize is the side-length (px) of a single shield block.
const BlockSize = 8

// ShieldTemplate is the arch-shaped bunker mask (1 = filled block, 0 = gap).
var ShieldTemplate = [5][11]uint8{
	{0, 0, 1, 1, 1, 1, 1, 1, 1, 0, 0},
	{0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0},
	{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	{1, 1, 1, 0, 0, 0, 0, 0, 1, 1, 1},
}

// healthColors maps health (3→2→1) to a progressively darker green.
var healthColors = [3]color.RGBA{
	{0, 210, 110, 255}, // health 3 – bright green
	{0, 150, 80, 255},  // health 2 – mid green
	{0, 90, 50, 255},   // health 1 – dark green
}

// ShieldBlock is a single 8×8-pixel destructible bunker block.
type ShieldBlock struct {
	X, Y   int
	Health int
}

// NewShieldBlock places a block at pixel coordinate (x, y) with full health.
func NewShieldBlock(x, y int) *ShieldBlock {
	return &ShieldBlock{X: x, Y: y, Health: 3}
}

// Rect returns the block's bounding rectangle.
func (s *ShieldBlock) Rect() image.Rectangle {
	return image.Rect(s.X, s.Y, s.X+BlockSize, s.Y+BlockSize)
}

// Hit deducts one health point. Returns true when the block is destroyed.
func (s *ShieldBlock) Hit() bool {
	s.Health--
	return s.Health <= 0
}

// Draw renders the block at its current health colour.
func (s *ShieldBlock) Draw(screen *ebiten.Image) {
	idx := s.Health - 1
	if idx < 0 {
		idx = 0
	}
	vector.DrawFilledRect(screen,
		float32(s.X), float32(s.Y),
		float32(BlockSize), float32(BlockSize),
		healthColors[idx], false)
}
