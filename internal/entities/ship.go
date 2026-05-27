// Package entities contains all game-object types: ship, aliens, bullets, shields.
package entities

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mike/go-alien-invasion/internal/draw"
	"github.com/mike/go-alien-invasion/pkg/settings"
)

// Ship is the player-controlled vessel.
type Ship struct {
	X, Y float64
	W, H int

	MovingLeft  bool
	MovingRight bool

	thrusterTick  int
	thrusterFrame int
}

// NewShip creates a Ship sized from settings and centred at the screen bottom.
func NewShip(s *settings.Settings) *Ship {
	sh := &Ship{W: s.ShipWidth, H: s.ShipHeight}
	sh.Center()
	return sh
}

// Rect returns the ship's axis-aligned bounding rectangle.
func (sh *Ship) Rect() image.Rectangle {
	x := int(sh.X)
	y := int(sh.Y)
	return image.Rect(x, y, x+sh.W, y+sh.H)
}

// Center repositions the ship at the horizontal centre of the screen bottom.
func (sh *Ship) Center() {
	sh.X = float64(settings.ScreenWidth/2 - sh.W/2)
	sh.Y = float64(settings.ScreenHeight - sh.H - 18)
	sh.MovingLeft = false
	sh.MovingRight = false
}

// Update moves the ship horizontally and advances the thruster animation.
func (sh *Ship) Update(s *settings.Settings) {
	if sh.MovingRight && int(sh.X)+sh.W < settings.ScreenWidth {
		sh.X += s.ShipSpeed
	}
	if sh.MovingLeft && sh.X > 0 {
		sh.X -= s.ShipSpeed
	}

	sh.thrusterTick++
	if sh.thrusterTick >= 4 {
		sh.thrusterTick = 0
		sh.thrusterFrame = (sh.thrusterFrame + 1) % 3
	}
}

// Draw renders the ship with a procedural pixel-art sprite.
func (sh *Ship) Draw(screen *ebiten.Image) {
	x := float32(sh.X)
	y := float32(sh.Y)
	w := float32(sh.W)
	h := float32(sh.H)

	hull  := color.RGBA{40, 160, 240, 255}
	light := color.RGBA{160, 230, 255, 255}

	// ── Thruster flame ───────────────────────────────────────────────────────
	type flameFrame struct {
		clr color.RGBA
		fh  float32
	}
	flames := [3]flameFrame{
		{color.RGBA{255, 120, 0, 255}, 14},
		{color.RGBA{255, 220, 50, 255}, 18},
		{color.RGBA{255, 160, 30, 255}, 11},
	}
	ff := flames[sh.thrusterFrame]
	draw.Polygon(screen, [][2]float32{
		{x + w/2 - 9, y + h},
		{x + w/2, y + h + ff.fh},
		{x + w/2 + 9, y + h},
	}, ff.clr)

	// ── Main hull ────────────────────────────────────────────────────────────
	draw.Polygon(screen, [][2]float32{
		{x + w/2, y + 2},
		{x + w - 4, y + h - 10},
		{x + w, y + h},
		{x + w/2 + 10, y + h - 6},
		{x + w/2, y + h - 1},
		{x + w/2 - 10, y + h - 6},
		{x, y + h},
		{x + 4, y + h - 10},
	}, hull)

	// ── Hull highlight stripe ─────────────────────────────────────────────────
	draw.Polygon(screen, [][2]float32{
		{x + w/2, y + 4},
		{x + w/2 + 6, y + h - 14},
		{x + w/2 - 6, y + h - 14},
	}, light)

	// ── Cockpit dome ─────────────────────────────────────────────────────────
	draw.Ellipse(screen, x+w/2, y+11, 8, 7, color.RGBA{180, 230, 255, 255})
	draw.Ellipse(screen, x+w/2, y+14, 5, 4, color.RGBA{80, 170, 255, 255})

	// ── Wing edge accents ─────────────────────────────────────────────────────
	draw.Line(screen, x+w/2+1, y+10, x+w-6, y+h-12, 2, light)
	draw.Line(screen, x+w/2-1, y+10, x+6, y+h-12, 2, light)

	// ── Engine glow nozzle ───────────────────────────────────────────────────
	draw.Ellipse(screen, x+w/2, y+h-2, 6, 2.5, color.RGBA{100, 200, 255, 255})
}

// DrawIcon renders a small life-indicator version of the ship at (iconX, iconY).
func (sh *Ship) DrawIcon(screen *ebiten.Image, iconX, iconY int) {
	x := float32(iconX)
	y := float32(iconY)
	w := float32(sh.W)
	h := float32(sh.H)

	hull  := color.RGBA{40, 160, 240, 255}
	light := color.RGBA{160, 230, 255, 255}

	draw.Polygon(screen, [][2]float32{
		{x + w/2, y + 2},
		{x + w - 4, y + h - 10},
		{x + w, y + h},
		{x + w/2 + 10, y + h - 6},
		{x + w/2, y + h - 1},
		{x + w/2 - 10, y + h - 6},
		{x, y + h},
		{x + 4, y + h - 10},
	}, hull)

	draw.Polygon(screen, [][2]float32{
		{x + w/2, y + 4},
		{x + w/2 + 6, y + h - 14},
		{x + w/2 - 6, y + h - 14},
	}, light)

	draw.Ellipse(screen, x+w/2, y+11, 8, 7, color.RGBA{180, 230, 255, 255})
}
