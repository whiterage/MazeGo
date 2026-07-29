package rl

import (
	"github.com/whiterage/MazeGo/internal/domain/model"
	"github.com/whiterage/MazeGo/internal/solver"
)

type Agent struct {
	qt   QTable
	maze *model.Maze
	end  solver.Point
	hp   Hyperparams
}

type Hyperparams struct {
	alpha           float64 // learning tempo
	gamma           float64 // learning value
	epsilon         float64 // learning urge of try new
	epsilonDecrease float64 // learning urge suppression
}

func NewAgent(maze *model.Maze, end solver.Point) *Agent {
	hp := Hyperparams{
		alpha:           0.15,
		gamma:           0.8,
		epsilon:         0.5,
		epsilonDecrease: 0.995,
	}
	return &Agent{
		qt:   make(QTable),
		maze: maze,
		end:  end,
		hp:   hp,
	}
}

func (a *Agent) next(p solver.Point, act int) solver.Point {
	pNext := p
	pNext.Row = p.Row + solver.Dirs[act][0]
	pNext.Col = p.Col + solver.Dirs[act][1]
	return pNext
}

func (a *Agent) moving(p solver.Point, act int) bool {
	pNext := a.next(p, act)

	if (pNext.Row < 0 || pNext.Col < 0) ||
		(pNext.Row >= a.maze.Rows || pNext.Col >= a.maze.Cols) {
		return false
	}

	switch act {
	case solver.Up:
		return !a.maze.HasBottomWall(pNext.Row, p.Col)
	case solver.Down:
		return !a.maze.HasBottomWall(p.Row, p.Col)
	case solver.Left:
		return !a.maze.HasRightWall(p.Row, pNext.Col)
	case solver.Right:
		return !a.maze.HasRightWall(p.Row, p.Col)
	}

	return false
}

func (a *Agent) maxSteps() int {
	allPoints := a.maze.Rows * a.maze.Cols
	return allPoints * 3
}
