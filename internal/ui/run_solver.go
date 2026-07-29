package ui

import (
	"errors"
	"github.com/whiterage/MazeGo/internal/domain/model"
	"github.com/whiterage/MazeGo/internal/solver"
	"github.com/whiterage/MazeGo/internal/solver/rl"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

type PathFinder func(maze *model.Maze, start, end solver.Point) ([]solver.Point, bool)

func SolverHandler(w fyne.Window,
	canvasImg *canvas.Image, currentMaze **model.Maze,
	finder PathFinder, col color.Color,
	title string, showEnd bool) *fyne.Container {

	startRow, startCol := startFields()
	var endRow, endCol *widget.Entry
	if showEnd {
		endRow, endCol = endFields()
	}

	solveBtn := widget.NewButton(title, func() {
		if currentMaze == nil {
			dialog.ShowError(errors.New("Maze requred, load it first!"), w)
			return
		}

		sr, _ := strconv.Atoi(startRow.Text)
		sc, _ := strconv.Atoi(startCol.Text)
		start := solver.Point{Row: sr, Col: sc}

		var end solver.Point
		if showEnd {
			er, _ := strconv.Atoi(endRow.Text)
			ec, _ := strconv.Atoi(endCol.Text)
			end = solver.Point{Row: er, Col: ec}
		} else {
			end = solver.Point{Row: 14, Col: 14}
		}

		if !start.Ok((*currentMaze).Rows, (*currentMaze).Cols) ||
			!end.Ok((*currentMaze).Rows, (*currentMaze).Cols) {
			dialog.ShowError(errors.New("Coordinats above maze"), w)
			return
		}

		path, ok := finder((*currentMaze), start, end)
		if !ok {
			dialog.ShowError(errors.New("Can't solve maze"), w)
			return
		}

		img := Render(*currentMaze)
		DrawPath(img, *currentMaze, path, col)
		canvasImg.Image = img
		canvasImg.Refresh()
	})

	children := []fyne.CanvasObject{
		widget.NewLabel("STARTТ:"),
		container.NewGridWithColumns(2, startRow, startCol),
	}

	if showEnd {
		children = append(children,
			widget.NewLabel("FINISH:"),
			container.NewGridWithColumns(2, endRow, endCol),
		)
	}

	children = append(children, solveBtn)

	return container.NewVBox(children...)

}

func startFields() (*widget.Entry, *widget.Entry) {
	startRow := widget.NewEntry()
	startRow.SetPlaceHolder("Start row (0..N-1)")
	startCol := widget.NewEntry()
	startCol.SetPlaceHolder("Start column (0..M-1)")

	return startRow, startCol
}

func endFields() (*widget.Entry, *widget.Entry) {
	endRow := widget.NewEntry()
	endRow.SetPlaceHolder("End row (0..N-1)")
	endCol := widget.NewEntry()
	endCol.SetPlaceHolder("End column (0..M-1)")

	return endRow, endCol
}

func makeBFSBlock(w fyne.Window, canvasImg *canvas.Image, currentMaze **model.Maze) *fyne.Container {
	return SolverHandler(w, canvasImg, currentMaze,
		func(maze *model.Maze, start, end solver.Point) ([]solver.Point, bool) {
			return solver.FindByBFS(maze, start, end)
		},
		color.RGBA{255, 0, 0, 255},
		"Find path (BFS)",
		true,
	)
}

func makeRLBlock(w fyne.Window, canvasImg *canvas.Image, currentMaze **model.Maze) *fyne.Container {
	var currentAgent *rl.Agent

	trainBtn := widget.NewButton("Train agent (4000 episodes)", func() {
		if *currentMaze == nil {
			dialog.ShowError(errors.New("Maze requred, load it first!"), w)
			return
		}
		currentAgent = rl.NewAgent(*currentMaze, solver.Point{Row: 14, Col: 14})
		currentAgent.Train(4000, true)
	})

	pathUI := SolverHandler(w, canvasImg, currentMaze,
		func(maze *model.Maze, start, end solver.Point) ([]solver.Point, bool) {
			if currentAgent == nil {
				return nil, false
			}
			path := currentAgent.GetPath(start)
			if len(path) == 0 {
				return nil, false
			}
			return path, true
		},
		color.RGBA{0, 0, 255, 255},
		"Show path (RL)",
		false,
	)

	return container.NewVBox(
		trainBtn,
		pathUI,
	)
}
