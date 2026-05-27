// Package settings holds all game configuration values.
package settings

import "image/color"

// Fixed screen dimensions.
const (
	ScreenWidth  = 1200
	ScreenHeight = 800
)

// BGColor is the deep-space background colour.
var BGColor = color.RGBA{10, 10, 30, 255}

// Settings stores every tuneable parameter, both static and dynamic (per-level).
type Settings struct {
	// ── Ship ────────────────────────────────────────────────────────────────
	ShipLimit  int
	ShipSpeed  float64
	ShipWidth  int
	ShipHeight int

	// ── Player bullets ──────────────────────────────────────────────────────
	BulletWidth    int
	BulletHeight   int
	BulletColor    color.RGBA
	BulletsAllowed int
	BulletSpeed    float64

	// ── Alien bullets ───────────────────────────────────────────────────────
	AlienBulletWidth      int
	AlienBulletHeight     int
	AlienBulletColor      color.RGBA
	AlienBulletsAllowed   int
	AlienBulletSpeed      float64
	AlienBulletChance     float64
	AlienBulletBaseChance float64

	// ── Scaling ─────────────────────────────────────────────────────────────
	SpeedupScale float64
	ScoreScale   float64

	// ── Fleet ───────────────────────────────────────────────────────────────
	FleetDropSpeed float64
	FleetDirection int
	AlienSpeed     float64
	AlienPoints    int
}

// New returns a Settings instance with defaults; InitDynamic is called immediately.
func New() *Settings {
	s := &Settings{
		ShipLimit:  3,
		ShipWidth:  52,
		ShipHeight: 42,

		BulletWidth:    4,
		BulletHeight:   16,
		BulletColor:    color.RGBA{0, 255, 120, 255},
		BulletsAllowed: 5,

		AlienBulletWidth:      3,
		AlienBulletHeight:     14,
		AlienBulletColor:      color.RGBA{255, 60, 60, 255},
		AlienBulletsAllowed:   3,
		AlienBulletBaseChance: 0.008,

		SpeedupScale:   1.12,
		ScoreScale:     1.5,
		FleetDropSpeed: 12.0,
	}
	s.InitDynamic()
	return s
}

// InitDynamic resets all per-level settings to their initial values.
func (s *Settings) InitDynamic() {
	s.ShipSpeed         = 5.0
	s.BulletSpeed       = 14.0
	s.AlienSpeed        = 1.4
	s.AlienBulletSpeed  = 5.5
	s.AlienBulletChance = s.AlienBulletBaseChance
	s.FleetDirection    = 1
	s.AlienPoints       = 50
}

// IncreaseSpeed scales dynamic settings for the next level.
func (s *Settings) IncreaseSpeed() {
	s.ShipSpeed         *= s.SpeedupScale
	s.BulletSpeed       *= s.SpeedupScale
	s.AlienSpeed        *= s.SpeedupScale
	s.AlienBulletSpeed  *= s.SpeedupScale
	s.AlienBulletChance *= 1.25
	s.AlienPoints        = int(float64(s.AlienPoints) * s.ScoreScale)
}
