package ui

import (
	"github.com/whiterage/MazeGo/internal/domain/model"
	"github.com/whiterage/MazeGo/internal/solver"
	"image"
	"image/color"
)

func DrawPath(img *image.RGBA, maze *model.Maze, path []solver.Point, col color.Color) {
	if len(path) < 2 {
		return
	}

	cellW := CanvasSize / maze.Cols
	cellH := CanvasSize / maze.Rows

	for i := range len(path) - 1 {
		x1 := path[i].Col*cellW + cellW/2
		y1 := path[i].Row*cellH + cellH/2

		x2 := path[i+1].Col*cellW + cellW/2
		y2 := path[i+1].Row*cellH + cellH/2

		drawPathLine(img, x1, y1, x2, y2, 2, col)
	}
}

func drawPathLine(img *image.RGBA, x1, y1, x2, y2, thick int, col color.Color) {
	dx := x2 - x1
	dy := y2 - y1

	length := max(abs(dx), abs(dy))
	if length == 0 {
		return
	}
	for t := 0; t <= length; t++ {
		x := x1 + dx*t/length
		y := y1 + dy*t/length

		for ox := -thick / 2; ox <= thick/2; ox++ {
			for oy := -thick / 2; oy <= thick/2; oy++ {
				px := x + ox
				py := y + oy
				if px >= 0 && px < CanvasSize && py >= 0 && py < CanvasSize {
					img.Set(px, py, col)
				}
			}
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
