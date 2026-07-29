package writer

import (
	"github.com/whiterage/MazeGo/internal/domain/model"
	"github.com/whiterage/MazeGo/internal/generator"
	"github.com/whiterage/MazeGo/internal/loader"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	maze, err := generator.Generate(4, 5)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if maze == nil {
		t.Fatal("Generate returned nil maze")
	}

	path := filepath.Join(t.TempDir(), "maze.txt")
	if err := Save(path, maze); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	loadedMaze, err := loader.Loader(path)
	if err != nil {
		t.Fatalf("Loader returned error after Save: %v", err)
	}

	assertMazeEqual(t, maze, loadedMaze)
}

func TestSaveNilMaze(t *testing.T) {
	path := filepath.Join(t.TempDir(), "maze.txt")
	if err := Save(path, nil); err == nil {
		t.Fatal("Save must return an error for nil maze")
	}
}

func assertMazeEqual(t *testing.T, expected, actual *model.Maze) {
	t.Helper()

	if expected.Rows != actual.Rows || expected.Cols != actual.Cols {
		t.Fatalf("maze dimensions mismatch: expected %dx%d, got %dx%d",
			expected.Rows, expected.Cols, actual.Rows, actual.Cols)
	}

	for row := 0; row < expected.Rows; row++ {
		for col := 0; col < expected.Cols; col++ {
			if expected.Right[row][col] != actual.Right[row][col] {
				t.Fatalf("right wall mismatch at [%d][%d]: expected %d, got %d",
					row, col, expected.Right[row][col], actual.Right[row][col])
			}
			if expected.Bottom[row][col] != actual.Bottom[row][col] {
				t.Fatalf("bottom wall mismatch at [%d][%d]: expected %d, got %d",
					row, col, expected.Bottom[row][col], actual.Bottom[row][col])
			}
		}
	}
}
