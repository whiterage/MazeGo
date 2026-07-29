package ui

import (
	"errors"
	"github.com/whiterage/MazeGo/internal/domain/model"
	"github.com/whiterage/MazeGo/internal/generator"
	load "github.com/whiterage/MazeGo/internal/loader"
	"github.com/whiterage/MazeGo/internal/writer"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func Run(a fyne.App) {
	w := a.NewWindow("Maze")
	w.Resize(fyne.NewSize(600, 700)) //for solver

	label := widget.NewLabel("MAZE")
	canvasImg := canvas.NewImageFromImage(nil)
	canvasImg.SetMinSize(fyne.NewSize(500, 500))
	rowsEntry := widget.NewEntry()
	rowsEntry.SetPlaceHolder("Rows")
	colsEntry := widget.NewEntry()
	colsEntry.SetPlaceHolder("Cols")
	var currentMaze *model.Maze

	saveCurrentMaze := func() error {
		if currentMaze == nil {
			return errors.New("no maze to save")
		}

		dialog.ShowFileSave(func(writerCloser fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if writerCloser == nil {
				return
			}
			defer writerCloser.Close()

			if err := writer.Write(writerCloser, currentMaze); err != nil {
				dialog.ShowError(err, w)
			}
		}, w)

		return nil
	}

	loadMaze := func(maze *model.Maze) {
		currentMaze = maze
		canvasImg.Image = Render(maze)
		canvasImg.Refresh()
	}

	loadButton := widget.NewButton("Load", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if reader == nil {
				return
			}
			defer reader.Close()

			maze, err := load.Loader(reader.URI().Path())
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			loadMaze(maze)
		}, w)
	})

	generateButton := widget.NewButton("Generate", func() {
		rows, err := strconv.Atoi(rowsEntry.Text)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		cols, err := strconv.Atoi(colsEntry.Text)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		maze, err := generator.Generate(rows, cols)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		loadMaze(maze)
	})
	saveButton := widget.NewButton("Save", func() {
		if err := saveCurrentMaze(); err != nil {
			dialog.ShowError(err, w)
		}
	})

	bfsBlock := makeBFSBlock(w, canvasImg, &currentMaze) //for solver
	rlBlock := makeRLBlock(w, canvasImg, &currentMaze)   //for solver

	quit := widget.NewButton("Quit", func() { a.Quit() })

	w.SetContent(container.NewVBox(
		label,
		rowsEntry,
		colsEntry,
		canvasImg,
		container.NewGridWithColumns(3, loadButton, generateButton, saveButton),
		widget.NewLabel("BFS"),
		bfsBlock,
		widget.NewLabel("Q-LEARNING"),
		rlBlock,
		quit,
	))

	w.ShowAndRun()
}
