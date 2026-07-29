package generator

import (
	"errors"
	"github.com/whiterage/MazeGo/internal/domain/model"
	"math/rand"
	"time"
)

func Generate(rows, cols int) (*model.Maze, error) {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	return generateWithRand(rows, cols, rnd)
}

func setReplace(rowSets []int, oldSet int, newSet int) {
	for i := range rowSets {
		if rowSets[i] == oldSet {
			rowSets[i] = newSet
		}
	}
}

func assignEmptySets(nextRowSets []int, nextSetId int) int {
	for i := range nextRowSets {
		if nextRowSets[i] == 0 {
			nextRowSets[i] = nextSetId
			nextSetId++
		}
	}
	return nextSetId
}

func buildSetGroups(rowSets []int) map[int][]int {
	setGroups := make(map[int][]int)
	for col, setID := range rowSets {
		setGroups[setID] = append(setGroups[setID], col)
	}
	return setGroups
}

func applyRightWalls(rowSets []int, rightWalls []int, rnd *rand.Rand) {
	lastCol := len(rowSets) - 1
	for col := 0; col < lastCol; col++ {
		if rowSets[col] == rowSets[col+1] {
			rightWalls[col] = 1
			continue
		}

		if rnd.Intn(2) == 0 {
			rightWalls[col] = 1
			continue
		}

		rightWalls[col] = 0
		setReplace(rowSets, rowSets[col+1], rowSets[col])
	}
	rightWalls[lastCol] = 1
}

func applyBottomWalls(rowSets []int, bottomWalls []int, rnd *rand.Rand) {
	for _, group := range buildSetGroups(rowSets) {
		hasPassageDown := false

		for idx, col := range group {
			lastInGroup := idx == len(group)-1
			if lastInGroup && !hasPassageDown {
				bottomWalls[col] = 0
				hasPassageDown = true
				continue
			}

			if rnd.Intn(2) == 0 {
				bottomWalls[col] = 0
				hasPassageDown = true
				continue
			}

			bottomWalls[col] = 1
		}
	}
}

func buildNextRowSets(rowSets []int, bottomWalls []int, nextSetID int) ([]int, int) {
	nextRowSets := make([]int, len(rowSets))
	for col := range rowSets {
		if bottomWalls[col] == 0 {
			nextRowSets[col] = rowSets[col]
		}
	}

	nextSetID = assignEmptySets(nextRowSets, nextSetID)
	return nextRowSets, nextSetID
}

func finalizeLastRow(rowSets []int, maze *model.Maze) {
	lastRow := maze.Rows - 1
	lastCol := maze.Cols - 1

	for col := 0; col < lastCol; col++ {
		if rowSets[col] != rowSets[col+1] {
			maze.Right[lastRow][col] = 0
			setReplace(rowSets, rowSets[col+1], rowSets[col])
			continue
		}

		maze.Right[lastRow][col] = 1
	}

	maze.Right[lastRow][lastCol] = 1
	for col := 0; col < maze.Cols; col++ {
		maze.Bottom[lastRow][col] = 1
	}
}

func generateWithRand(rows, cols int, rnd *rand.Rand) (*model.Maze, error) {
	if rows < 1 || rows > 50 || cols < 1 || cols > 50 {
		return nil, errors.New("maze size must be between 1x1 and 50x50")
	}

	maze := model.NewMaze(rows, cols)

	rowSets := make([]int, cols)
	nextSetId := 1

	for i := 0; i < cols; i++ {
		rowSets[i] = nextSetId
		nextSetId++
	}

	for row := 0; row < rows-1; row++ {
		applyRightWalls(rowSets, maze.Right[row], rnd)
		applyBottomWalls(rowSets, maze.Bottom[row], rnd)
		rowSets, nextSetId = buildNextRowSets(rowSets, maze.Bottom[row], nextSetId)
	}

	finalizeLastRow(rowSets, maze)
	return maze, nil
}
