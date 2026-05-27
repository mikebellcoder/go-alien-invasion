package game

import (
	"bytes"
	"errors"
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/mike/go-alien-invasion/internal/entities"
	"github.com/mike/go-alien-invasion/pkg/settings"
)

// errQuit is returned from Update to signal a clean exit.
var errQuit = errors.New("quit")

type star struct{ x, y, r int }

// Game implements ebiten.Game and owns all game state.
type Game struct {
	settings *settings.Settings

	ship         *entities.Ship
	bullets      []*entities.PlayerBullet
	alienBullets []*entities.AlienBullet
	aliens       []*entities.Alien
	shields      []*entities.ShieldBlock

	score     int
	highScore int
	level     int
	shipsLeft int

	gameActive  bool
	gameOver    bool
	hitDelay    int  // countdown ticks (post-hit pause)
	shouldQuit  bool

	stars [180]star
	rng   *rand.Rand

	fontSrc *text.GoTextFaceSource // shared font source for all text
}

// New constructs and returns a ready-to-run Game.
func New() (*Game, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, err
	}

	s := settings.New()
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))

	g := &Game{
		settings:  s,
		highScore: loadHighScore(),
		fontSrc:   src,
		rng:       rng,
	}

	// Build a static star field
	for i := range g.stars {
		g.stars[i] = star{
			x: rng.IntN(settings.ScreenWidth),
			y: rng.IntN(settings.ScreenHeight),
			r: rng.IntN(3) + 1,
		}
	}

	g.ship = entities.NewShip(s)
	return g, nil
}

// Layout returns the logical screen dimensions (Ebitengine interface).
func (g *Game) Layout(_, _ int) (int, int) {
	return settings.ScreenWidth, settings.ScreenHeight
}

// ── Update (game logic, 60 TPS) ───────────────────────────────────────────────

// Update runs one tick of game logic and is called 60 times per second.
func (g *Game) Update() error {
	if g.shouldQuit {
		saveHighScore(g.highScore)
		return errQuit
	}

	// Global quit keys
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		saveHighScore(g.highScore)
		return errQuit
	}

	// Post-hit pause (lets the player see the hit before continuing)
	if g.hitDelay > 0 {
		g.hitDelay--
		return nil
	}

	if !g.gameActive {
		g.handleMenuInput()
		return nil
	}

	// ── Active gameplay ────────────────────────────────────────────────────────
	g.ship.MovingRight = ebiten.IsKeyPressed(ebiten.KeyArrowRight)
	g.ship.MovingLeft  = ebiten.IsKeyPressed(ebiten.KeyArrowLeft)
	g.ship.Update(g.settings)

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.fireBullet()
	}

	g.updateBullets()
	g.updateAlienBullets()
	g.updateAliens()

	return nil
}

func (g *Game) handleMenuInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyP) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		g.startGame()
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		x0, y0, x1, y1 := playButtonRect()
		if mx >= x0 && mx <= x1 && my >= y0 && my <= y1 {
			g.startGame()
			return
		}
		x0, y0, x1, y1 = quitButtonRect()
		if mx >= x0 && mx <= x1 && my >= y0 && my <= y1 {
			g.shouldQuit = true
		}
	}
}

// ── Draw (rendering) ──────────────────────────────────────────────────────────

// Draw renders one frame to the Ebitengine screen.
func (g *Game) Draw(screen *ebiten.Image) {
	g.drawStarfield(screen)

	for _, b := range g.shields {
		b.Draw(screen)
	}
	g.ship.Draw(screen)
	for _, b := range g.bullets {
		b.Draw(screen)
	}
	for _, b := range g.alienBullets {
		b.Draw(screen)
	}
	for _, a := range g.aliens {
		a.Draw(screen)
	}

	g.drawHUD(screen)

	if !g.gameActive {
		g.drawOverlay(screen)
	}
}

func (g *Game) drawStarfield(screen *ebiten.Image) {
	screen.Fill(settings.BGColor)
	brightnesses := [4]uint8{180, 200, 220, 255}
	for _, s := range g.stars {
		br := brightnesses[g.rng.IntN(4)]
		vector.DrawFilledCircle(screen,
			float32(s.x), float32(s.y), float32(s.r/2+1),
			brightRGBA(br), false)
	}
}

// ── Game-state transitions ────────────────────────────────────────────────────

func (g *Game) startGame() {
	g.settings.InitDynamic()
	g.score     = 0
	g.level     = 1
	g.shipsLeft = g.settings.ShipLimit
	g.hitDelay  = 0

	g.bullets      = g.bullets[:0]
	g.alienBullets = g.alienBullets[:0]
	g.aliens       = createFleet(g.settings)
	g.shields      = createShields()
	g.ship.Center()

	g.gameActive = true
	g.gameOver   = false
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
}

func (g *Game) endGame() {
	g.gameActive = false
	g.gameOver   = true
	if g.score > g.highScore {
		g.highScore = g.score
	}
	saveHighScore(g.highScore)
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
}

// ── Bullet logic ──────────────────────────────────────────────────────────────

func (g *Game) fireBullet() {
	if len(g.bullets) < g.settings.BulletsAllowed {
		g.bullets = append(g.bullets, entities.NewPlayerBullet(g.ship, g.settings))
	}
}

func (g *Game) updateBullets() {
	for _, b := range g.bullets {
		b.Update(g.settings)
	}
	// Cull off-screen
	alive := g.bullets[:0]
	for _, b := range g.bullets {
		if !b.IsOffScreen() {
			alive = append(alive, b)
		}
	}
	g.bullets = alive

	g.resolvePlayerBulletCollisions()
}

func (g *Game) resolvePlayerBulletCollisions() {
	var survivingBullets []*entities.PlayerBullet
	for _, b := range g.bullets {
		br := b.Rect()

		// vs aliens
		alienHit := false
		var survivingAliens []*entities.Alien
		for _, a := range g.aliens {
			if br.Overlaps(a.Rect()) {
				alienHit = true
				g.score += g.settings.AlienPoints
				if g.score > g.highScore {
					g.highScore = g.score
				}
				// alien is destroyed – don't keep it
			} else {
				survivingAliens = append(survivingAliens, a)
			}
		}
		g.aliens = survivingAliens

		if alienHit {
			// bullet consumed
			if len(g.aliens) == 0 {
				g.nextLevel()
			}
			continue
		}

		// vs shields
		shieldHit := false
		var survivingShields []*entities.ShieldBlock
		for _, s := range g.shields {
			if br.Overlaps(s.Rect()) {
				shieldHit = true
				if !s.Hit() {
					survivingShields = append(survivingShields, s)
				}
			} else {
				survivingShields = append(survivingShields, s)
			}
		}
		g.shields = survivingShields

		if !shieldHit {
			survivingBullets = append(survivingBullets, b)
		}
	}
	g.bullets = survivingBullets
}

func (g *Game) updateAlienBullets() {
	for _, b := range g.alienBullets {
		b.Update(g.settings)
	}
	// Cull off-screen
	alive := g.alienBullets[:0]
	for _, b := range g.alienBullets {
		if !b.IsOffScreen() {
			alive = append(alive, b)
		}
	}
	g.alienBullets = alive

	// vs shields
	var survivingBullets []*entities.AlienBullet
	for _, b := range g.alienBullets {
		br := b.Rect()
		shieldHit := false
		var survivingShields []*entities.ShieldBlock
		for _, s := range g.shields {
			if br.Overlaps(s.Rect()) {
				shieldHit = true
				if !s.Hit() {
					survivingShields = append(survivingShields, s)
				}
			} else {
				survivingShields = append(survivingShields, s)
			}
		}
		g.shields = survivingShields
		if !shieldHit {
			survivingBullets = append(survivingBullets, b)
		}
	}
	g.alienBullets = survivingBullets

	// vs ship
	shipR := g.ship.Rect()
	for i, b := range g.alienBullets {
		if b.Rect().Overlaps(shipR) {
			// remove the offending bullet
			g.alienBullets = append(g.alienBullets[:i], g.alienBullets[i+1:]...)
			g.shipHit()
			return
		}
	}

	// Random alien fires
	if len(g.aliens) > 0 && len(g.alienBullets) < g.settings.AlienBulletsAllowed {
		if g.rng.Float64() < g.settings.AlienBulletChance {
			idx := g.rng.IntN(len(g.aliens))
			g.alienBullets = append(g.alienBullets,
				entities.NewAlienBullet(g.aliens[idx], g.settings))
		}
	}
}

// ── Alien logic ───────────────────────────────────────────────────────────────

func (g *Game) updateAliens() {
	// Check edges before moving (direction reversal + drop)
	for _, a := range g.aliens {
		if a.CheckEdges() {
			dropFleet(g.aliens, g.settings)
			break
		}
	}
	for _, a := range g.aliens {
		a.Update(g.settings)
	}

	// vs ship
	shipR := g.ship.Rect()
	for _, a := range g.aliens {
		if a.Rect().Overlaps(shipR) {
			g.shipHit()
			return
		}
	}
	// alien reaches the bottom
	for _, a := range g.aliens {
		if int(a.Y)+a.H >= settings.ScreenHeight {
			g.shipHit()
			return
		}
	}
}

// ── Life / level transitions ──────────────────────────────────────────────────

func (g *Game) shipHit() {
	g.shipsLeft--
	if g.shipsLeft <= 0 {
		g.endGame()
		return
	}
	g.bullets      = g.bullets[:0]
	g.alienBullets = g.alienBullets[:0]
	g.ship.Center()
	g.hitDelay = 36 // ≈ 600 ms at 60 TPS
}

func (g *Game) nextLevel() {
	g.bullets      = g.bullets[:0]
	g.alienBullets = g.alienBullets[:0]
	g.shields      = g.shields[:0]
	g.settings.IncreaseSpeed()
	g.level++
	g.aliens  = createFleet(g.settings)
	g.shields = createShields()
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// face returns a GoTextFace at the requested point size using the shared source.
func (g *Game) face(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: g.fontSrc, Size: size}
}

// brightRGBA converts a grey brightness byte to a white-tinted RGBA colour.
func brightRGBA(b uint8) color.RGBA { return color.RGBA{b, b, b, 255} }

// IsQuit reports whether the game ended via errQuit (used by main).
func IsQuit(err error) bool { return errors.Is(err, errQuit) }
