// Command alien-invasion is the entry point for the Go Alien Invasion game.
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mike/go-alien-invasion/internal/game"
	"github.com/mike/go-alien-invasion/pkg/settings"
)

func main() {
	g, err := game.New()
	if err != nil {
		log.Fatalf("init: %v", err)
	}

	ebiten.SetWindowSize(settings.ScreenWidth, settings.ScreenHeight)
	ebiten.SetWindowTitle("Alien Invasion")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(g); err != nil && !game.IsQuit(err) {
		log.Fatalf("run: %v", err)
	}
}
