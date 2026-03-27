package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	gameWidth  = 1920
	gameHeight = 1080
)

func main() {
	ebiten.SetWindowSize(gameWidth, gameHeight)
	ebiten.SetWindowTitle("Duck Hunter")
	ebiten.SetCursorMode(ebiten.CursorModeHidden)

	game := NewGame()

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
