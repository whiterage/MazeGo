package solver

import (
	"github.com/whiterage/MazeGo/internal/loader"
	"testing"
)

func TestBFS_EmptyMaze3x3(t *testing.T) {
	maze, err := loader.Loader("../../internal/assets/emp3x3.txt")
	if err != nil {
		t.Fatalf("Не удалось загрузить лабиринт: %v", err)
	}

	start := Point{0, 0}
	end := Point{2, 2}

	path, ok := FindByBFS(maze, start, end)

	if !ok {
		t.Error("Путь должен существовать")
	}
	if len(path) < 3 {
		t.Errorf("Путь слишком короткий: %d шагов", len(path))
	}
	if path[0] != start {
		t.Errorf("Путь должен начинаться с %v", start)
	}
	if path[len(path)-1] != end {
		t.Errorf("Путь должен заканчиваться на %v", end)
	}
}

func TestBFS_NormalMaze4x4(t *testing.T) {
	maze, err := loader.Loader("../../internal/assets/normal4x4.txt")
	if err != nil {
		t.Fatalf("Не удалось загрузить лабиринт: %v", err)
	}

	start := Point{0, 0}
	end := Point{3, 3}

	path, ok := FindByBFS(maze, start, end)

	if !ok {
		t.Error("Путь должен существовать")
	}
	if len(path) == 0 {
		t.Error("Путь не должен быть пустым")
	}
}

func TestBFS_PerfectMaze15x15(t *testing.T) {
	maze, err := loader.Loader("../../internal/assets/perfect_maze15x15.txt")
	if err != nil {
		t.Fatalf("Не удалось загрузить лабиринт: %v", err)
	}

	start := Point{0, 0}
	end := Point{14, 14}

	path, ok := FindByBFS(maze, start, end)

	if !ok {
		t.Error("Путь должен существовать")
	}
	if len(path) == 0 {
		t.Error("Путь не должен быть пустым")
	}
}

func TestBFS_SameStartEnd(t *testing.T) {
	maze, err := loader.Loader("../../internal/assets/emp3x3.txt")
	if err != nil {
		t.Fatalf("Не удалось загрузить лабиринт: %v", err)
	}

	start := Point{1, 1}
	end := Point{1, 1}

	path, ok := FindByBFS(maze, start, end)

	if !ok {
		t.Error("Путь из точки в ту же точку должен существовать")
	}
	if len(path) != 1 {
		t.Errorf("Ожидается 1 точка, получено %d", len(path))
	}
}

func TestBFS_NilMaze(t *testing.T) {
	path, ok := FindByBFS(nil, Point{0, 0}, Point{1, 1})

	if ok {
		t.Error("Для nil лабиринта путь не должен существовать")
	}
	if path != nil {
		t.Error("Для nil лабиринта должен возвращаться nil")
	}
}

func TestBFS_InvalidStartEnd(t *testing.T) {
	maze, err := loader.Loader("../../internal/assets/emp3x3.txt")
	if err != nil {
		t.Fatalf("Не удалось загрузить лабиринт: %v", err)
	}

	invalidStart := Point{-1, 0}
	invalidEnd := Point{3, 3}

	path, ok := FindByBFS(maze, invalidStart, invalidEnd)

	if ok {
		t.Error("Для невалидных координат путь не должен существовать")
	}
	if path != nil {
		t.Error("Для невалидных координат должен возвращаться nil")
	}
}
