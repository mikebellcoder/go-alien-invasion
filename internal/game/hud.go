package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/mike/go-alien-invasion/pkg/settings"
)

// ── HUD (always visible during play) ─────────────────────────────────────────

func (g *Game) drawHUD(screen *ebiten.Image) {
	textClr := color.RGBA{210, 210, 210, 255}
	faceHUD := g.face(36)

	// Score – top right
	scoreStr := fmt.Sprintf("Score: %s", commaInt(g.score))
	sw, _ := text.Measure(scoreStr, faceHUD, 0)
	drawText(screen, scoreStr, faceHUD, float64(settings.ScreenWidth)-sw-20, 18, textClr)

	// High score – top centre
	hsStr := fmt.Sprintf("Best: %s", commaInt(g.highScore))
	hw, _ := text.Measure(hsStr, faceHUD, 0)
	drawText(screen, hsStr, faceHUD, float64(settings.ScreenWidth)/2-hw/2, 18, textClr)

	// Level – below score
	lvlStr := fmt.Sprintf("Level: %d", g.level)
	lw, _ := text.Measure(lvlStr, faceHUD, 0)
	drawText(screen, lvlStr, faceHUD, float64(settings.ScreenWidth)-lw-20, 60, textClr)

	// Life icons – top left
	for i := 0; i < g.shipsLeft; i++ {
		g.ship.DrawIcon(screen, 12+i*(g.ship.W+6), 10)
	}
}

// ── Overlay (shown on title screen and game-over screen) ──────────────────────

func (g *Game) drawOverlay(screen *ebiten.Image) {
	W := float64(settings.ScreenWidth)
	H := float64(settings.ScreenHeight)
	cx := W / 2

	// Dim background
	vector.DrawFilledRect(screen,
		0, 0, float32(settings.ScreenWidth), float32(settings.ScreenHeight),
		color.RGBA{0, 0, 20, 175}, false)

	// Title
	fTitle := g.face(72)
	var titleStr string
	var titleClr color.RGBA
	if g.gameOver {
		titleStr = "GAME  OVER"
		titleClr = color.RGBA{255, 60, 60, 255}
	} else {
		titleStr = "ALIEN INVASION"
		titleClr = color.RGBA{0, 210, 255, 255}
	}
	tw, _ := text.Measure(titleStr, fTitle, 0)
	drawText(screen, titleStr, fTitle, cx-tw/2, 130, titleClr)

	y := 240.0
	fMsg   := g.face(46)
	fSmall := g.face(28)

	if g.gameOver {
		finalStr := fmt.Sprintf("Score: %s", commaInt(g.score))
		fw, _ := text.Measure(finalStr, fMsg, 0)
		drawText(screen, finalStr, fMsg, cx-fw/2, y, color.RGBA{255, 220, 100, 255})
		y += 60
	}

	hsStr := fmt.Sprintf("High Score: %s", commaInt(g.highScore))
	hw, _ := text.Measure(hsStr, fSmall, 0)
	drawText(screen, hsStr, fSmall, cx-hw/2, y, color.RGBA{180, 180, 200, 255})
	y += 50

	if !g.gameOver {
		controls := [][2]string{
			{"← / →", "Move ship"},
			{"SPACE", "Fire"},
			{"P / ENTER", "Start game"},
			{"Q / ESC", "Quit"},
		}
		for _, kv := range controls {
			kw, _ := text.Measure(kv[0], fSmall, 0)
			drawText(screen, kv[0], fSmall, cx-14-kw, y, color.RGBA{100, 200, 255, 255})
			drawText(screen, kv[1], fSmall, cx+14, y, color.RGBA{200, 200, 210, 255})
			y += 36
		}
	}

	// Buttons
	g.drawButton(screen, "PLAY",
		settings.ScreenWidth/2, settings.ScreenHeight/2-35,
		230, 60, color.RGBA{20, 140, 60, 255})
	g.drawButton(screen, "QUIT",
		settings.ScreenWidth/2, settings.ScreenHeight/2+45,
		230, 60, color.RGBA{160, 30, 30, 255})

	_ = H
}

func (g *Game) drawButton(screen *ebiten.Image, label string, cx, cy, w, h int, clr color.RGBA) {
	x := float32(cx - w/2)
	y := float32(cy - h/2)
	fw := float32(w)
	fh := float32(h)

	vector.DrawFilledRect(screen, x, y, fw, fh, clr, false)
	vector.StrokeRect(screen, x, y, fw, fh, 2, color.RGBA{255, 255, 255, 200}, false)

	fBtn := g.face(38)
	tw, th := text.Measure(label, fBtn, 0)
	drawText(screen, label, fBtn,
		float64(cx)-tw/2,
		float64(cy)-th/2,
		color.RGBA{255, 255, 255, 255})
}

// playButtonRect and quitButtonRect return click-detection rectangles.
func playButtonRect() (x0, y0, x1, y1 int) {
	return buttonRect(settings.ScreenWidth/2, settings.ScreenHeight/2-35, 230, 60)
}
func quitButtonRect() (x0, y0, x1, y1 int) {
	return buttonRect(settings.ScreenWidth/2, settings.ScreenHeight/2+45, 230, 60)
}
func buttonRect(cx, cy, w, h int) (x0, y0, x1, y1 int) {
	return cx - w/2, cy - h/2, cx + w/2, cy + h/2
}

// ── Text helper ───────────────────────────────────────────────────────────────

func drawText(dst *ebiten.Image, str string, face *text.GoTextFace, x, y float64, clr color.RGBA) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.Scale(
		float32(clr.R)/255,
		float32(clr.G)/255,
		float32(clr.B)/255,
		float32(clr.A)/255,
	)
	text.Draw(dst, str, face, op)
}

// ── Number formatting ─────────────────────────────────────────────────────────

// commaInt formats n with comma thousands separators (e.g. 1,234,567).
func commaInt(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	result := make([]byte, 0, len(s)+len(s)/3)
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(ch))
	}
	return string(result)
}
