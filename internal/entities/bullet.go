package entities

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/mike/go-alien-invasion/pkg/settings"
)

// ── Player bullet ─────────────────────────────────────────────────────────────

// PlayerBullet travels upward from the ship.
type PlayerBullet struct {
	X, Y float64
	W, H int
}

// NewPlayerBullet spawns a bullet at the ship's midtop.
func NewPlayerBullet(ship *Ship, s *settings.Settings) *PlayerBullet {
	b := &PlayerBullet{W: s.BulletWidth, H: s.BulletHeight}
	b.X = ship.X + float64(ship.W/2) - float64(b.W/2)
	b.Y = ship.Y - float64(b.H)
	return b
}

// Rect returns the bullet's bounding rectangle.
func (b *PlayerBullet) Rect() image.Rectangle {
	x := int(b.X)
	y := int(b.Y)
	return image.Rect(x, y, x+b.W, y+b.H)
}

// IsOffScreen reports whether the bullet has passed the top of the screen.
func (b *PlayerBullet) IsOffScreen() bool { return b.Y+float64(b.H) <= 0 }

// Update moves the bullet upward by one tick.
func (b *PlayerBullet) Update(s *settings.Settings) { b.Y -= s.BulletSpeed }

// Draw renders a glowing green energy bolt.
func (b *PlayerBullet) Draw(screen *ebiten.Image) {
	x := float32(b.X)
	y := float32(b.Y)
	w := float32(b.W)
	h := float32(b.H)

	// Soft outer glow
	vector.DrawFilledRect(screen, x-3, y-2, w+6, h+4, color.RGBA{0, 255, 120, 55}, false)
	// Core bolt
	vector.DrawFilledRect(screen, x, y, w, h, color.RGBA{0, 255, 120, 255}, false)
	// Bright centre line
	if h > 6 {
		vector.DrawFilledRect(screen, x+1, y+3, w-2, h-6, color.RGBA{200, 255, 220, 255}, false)
	}
}

// ── Alien bullet ──────────────────────────────────────────────────────────────

// AlienBullet travels downward from a random alien.
type AlienBullet struct {
	X, Y float64
	W, H int
}

// NewAlienBullet spawns a bullet at the alien's midbottom.
func NewAlienBullet(alien *Alien, s *settings.Settings) *AlienBullet {
	b := &AlienBullet{W: s.AlienBulletWidth, H: s.AlienBulletHeight}
	b.X = alien.X + float64(alien.W/2) - float64(b.W/2)
	b.Y = alien.Y + float64(alien.H)
	return b
}

// Rect returns the bullet's bounding rectangle.
func (b *AlienBullet) Rect() image.Rectangle {
	x := int(b.X)
	y := int(b.Y)
	return image.Rect(x, y, x+b.W, y+b.H)
}

// IsOffScreen reports whether the bullet has passed the bottom of the screen.
func (b *AlienBullet) IsOffScreen() bool { return b.Y >= float64(settings.ScreenHeight) }

// Update moves the bullet downward by one tick.
func (b *AlienBullet) Update(s *settings.Settings) { b.Y += s.AlienBulletSpeed }

// Draw renders a glowing red energy bolt.
func (b *AlienBullet) Draw(screen *ebiten.Image) {
	x := float32(b.X)
	y := float32(b.Y)
	w := float32(b.W)
	h := float32(b.H)

	// Soft outer glow
	vector.DrawFilledRect(screen, x-3, y-2, w+6, h+4, color.RGBA{255, 50, 50, 55}, false)
	// Core bolt
	vector.DrawFilledRect(screen, x, y, w, h, color.RGBA{255, 60, 60, 255}, false)
}
