package entities

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/mike/go-alien-invasion/pkg/settings"
)

// alienPatterns holds the pixel-art grids for each alien type.
// Each string row uses '.' for empty and 'X' for filled pixels.
var alienPatterns = [3][]string{
	// Type 0 – Crab (bottom rows, lowest value)
	{
		"..X...X..",
		"...X.X...",
		"..XXXXX..",
		".XX.X.XX.",
		".XXXXXXX.",
		".X.X.X.X.",
		"..X...X..",
		".X.....X.",
	},
	// Type 1 – Squid (middle rows)
	{
		"....X....",
		"...XXX...",
		"..XXXXX..",
		".XX.X.XX.",
		".XXXXXXX.",
		"..X.X.X..",
		".X.....X.",
		"X.......X",
	},
	// Type 2 – Octopus (top row, highest value)
	{
		"...XXX...",
		".XXXXXXX.",
		"XXXXXXXXX",
		"XX.X.X.XX",
		"XXXXXXXXX",
		"..XX.XX..",
		".X.....X.",
		".XX...XX.",
	},
}

// alienColors defines [normal, highlight] colours per alien type.
var alienColors = [3][2]color.RGBA{
	{{100, 255, 100, 255}, {160, 255, 160, 255}}, // green  – Crab
	{{80, 200, 255, 255}, {140, 230, 255, 255}},  // cyan   – Squid
	{{255, 170, 50, 255}, {255, 210, 120, 255}},  // orange – Octopus
}

const (
	alienPixel   = 4 // screen pixels per art pixel
	alienPadding = 6 // blank space surrounding the art
)

// Alien is a single enemy sprite in the fleet.
type Alien struct {
	X, Y float64
	W, H int

	AlienType int

	frame         int // 0 or 1 (animation frame)
	frameTick     int
	frameInterval int
}

// NewAlien creates an alien of the given type placed at the origin.
func NewAlien(alienType int) *Alien {
	pat := alienPatterns[alienType]
	cols := len(pat[0])
	rows := len(pat)
	return &Alien{
		AlienType:     alienType,
		W:             cols*alienPixel + alienPadding*2,
		H:             rows*alienPixel + alienPadding*2,
		frameInterval: 20,
	}
}

// Rect returns the alien's axis-aligned bounding rectangle.
func (a *Alien) Rect() image.Rectangle {
	x := int(a.X)
	y := int(a.Y)
	return image.Rect(x, y, x+a.W, y+a.H)
}

// CheckEdges reports whether the alien has touched a screen edge.
func (a *Alien) CheckEdges() bool {
	return int(a.X)+a.W >= settings.ScreenWidth || a.X <= 0
}

// Update moves the alien and advances its two-frame walk animation.
func (a *Alien) Update(s *settings.Settings) {
	a.X += s.AlienSpeed * float64(s.FleetDirection)

	a.frameTick++
	if a.frameTick >= a.frameInterval {
		a.frameTick = 0
		a.frame ^= 1
	}
}

// Draw renders the alien using coloured pixel-art blocks.
func (a *Alien) Draw(screen *ebiten.Image) {
	ox := float32(a.X) + alienPadding
	oy := float32(a.Y) + alienPadding
	p := float32(alienPixel)

	pat := alienPatterns[a.AlienType]
	rows := len(pat)
	clr := alienColors[a.AlienType][0]
	hiClr := alienColors[a.AlienType][1]

	for r, row := range pat {
		for c, ch := range row {
			if ch != 'X' {
				continue
			}
			// On frame 1 the bottom row is skipped here; shifted copies drawn below.
			if a.frame == 1 && r == rows-1 {
				continue
			}
			px := clr
			if r == 0 {
				px = hiClr
			}
			vector.DrawFilledRect(screen,
				ox+float32(c)*p, oy+float32(r)*p,
				p-1, p-1,
				px, false)
		}
	}

	// Animated legs: on frame 1 shift bottom row outward by one pixel width.
	if a.frame == 1 {
		lastRow := pat[rows-1]
		cols := len(lastRow)
		for c, ch := range lastRow {
			if ch != 'X' {
				continue
			}
			var shift float32
			if c < cols/2 {
				shift = p
			} else {
				shift = -p
			}
			vector.DrawFilledRect(screen,
				ox+float32(c)*p+shift, oy+float32(rows-1)*p,
				p-1, p-1,
				clr, false)
		}
	}
}
