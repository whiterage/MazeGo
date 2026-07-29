package main

import (
	"github.com/whiterage/MazeGo/internal/ui"

	"fyne.io/fyne/v2/app"
)

func main() {
	a := app.NewWithID("dev.whiterage.maze")
	ui.Run(a)
}
