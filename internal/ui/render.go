package ui

import (
	"github.com/whiterage/MazeGo/internal/domain/model"
	"image"
	"image/color"
)

const (
	CanvasSize    = 500
	WallThickness = 2
)

var (
	wallColor  = color.Black
	entryColor = color.RGBA{R: 34, G: 197, B: 94, A: 255}
	exitColor  = color.RGBA{R: 239, G: 68, B: 68, A: 255}
)

func fillBackground(img *image.RGBA, c color.Color) {
	bounds := img.Bounds()
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			img.Set(x, y, c)
		}
	}
}

func Render(m *model.Maze) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, CanvasSize, CanvasSize))

	fillBackground(img, color.White)

	cellW := CanvasSize / m.Cols
	cellH := CanvasSize / m.Rows

	fillRect := func(xStart, yStart, width, height int, c color.Color) {
		for x := xStart; x < xStart+width; x++ {
			for y := yStart; y < yStart+height; y++ {
				if x >= 0 && x < CanvasSize && y >= 0 && y < CanvasSize {
					img.Set(x, y, c)
				}
			}
		}
	}

	drawHorizontalWall := func(xStart, xEnd, atY int) {
		for px := xStart; px <= xEnd; px++ {
			for thick := range WallThickness {
				img.Set(px, atY+thick, wallColor)
			}
		}
	}

	drawVerticalWall := func(yStart, yEnd, atX int) {
		for py := yStart; py <= yEnd; py++ {
			for thick := range WallThickness {
				img.Set(atX+thick, py, wallColor)
			}
		}
	}

	// внешняя рамка с более заметным входом сверху слева и выходом снизу справа
	entryWidth := cellW
	exitWidth := cellW

	drawHorizontalWall(entryWidth, CanvasSize-1, 0)
	drawHorizontalWall(0, CanvasSize-exitWidth-1, CanvasSize-WallThickness)
	drawVerticalWall(0, CanvasSize-1, 0)
	drawVerticalWall(0, CanvasSize-1, CanvasSize-WallThickness)

	for row := 0; row < m.Rows; row++ {
		for col := 0; col < m.Cols; col++ {
			x := col * cellW
			y := row * cellH

			if m.HasRightWall(row, col) {
				drawVerticalWall(y, y+cellH, x+cellW-WallThickness)
			}
			if m.HasBottomWall(row, col) {
				drawHorizontalWall(x, x+cellW, y+cellH-WallThickness)
			}
		}
	}

	markerWidth := max(cellW/2, 8)
	markerHeight := max(cellH/2, 8)

	entryX := (entryWidth - markerWidth) / 2
	entryY := WallThickness + 4
	fillRect(entryX, entryY, markerWidth, markerHeight, entryColor)

	exitX := CanvasSize - exitWidth + (exitWidth-markerWidth)/2
	exitY := CanvasSize - markerHeight - WallThickness - 4
	fillRect(exitX, exitY, markerWidth, markerHeight, exitColor)

	return img
}
