// Package game implements the Alien Invasion game loop and all state management.
package game

import (
	"encoding/json"
	"os"
)

const highScoreFile = "high_score.json"

// loadHighScore reads the persisted high score from disk (returns 0 on any error).
func loadHighScore() int {
	data, err := os.ReadFile(highScoreFile)
	if err != nil {
		return 0
	}
	var hs int
	if err := json.Unmarshal(data, &hs); err != nil {
		return 0
	}
	return hs
}

// saveHighScore writes the high score to disk (silently ignores errors).
func saveHighScore(hs int) {
	data, _ := json.Marshal(hs)
	_ = os.WriteFile(highScoreFile, data, 0o644)
}
