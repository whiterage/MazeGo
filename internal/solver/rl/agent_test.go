package rl

import (
	"fmt"
	"github.com/whiterage/MazeGo/internal/loader"
	"github.com/whiterage/MazeGo/internal/solver"
	"testing"
)

func TestAgent_TrainsOnPerfectMaze(t *testing.T) {
	// Загружаем ваш лабиринт 15x15
	maze, err := loader.Loader("../../../internal/assets/perfect_maze15x15.txt")
	if err != nil {
		t.Fatalf("Не удалось загрузить лабиринт: %v", err)
	}

	end := solver.Point{Row: 14, Col: 14}
	agent := NewAgent(maze, end)

	agent.Train(4000, true)

	// Проверяем, что может найти путь из (0,0)
	path := agent.GetPath(solver.Point{Row: 0, Col: 0})
	if len(path) == 0 {
		t.Error("Агент не нашёл путь после обучения")
	}

	for i := range len(path) {
		fmt.Printf("%d\n", path[i])
	}

}
