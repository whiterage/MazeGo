package generator

import (
	"fmt"
	"github.com/whiterage/MazeGo/internal/domain/model"
	"math/rand"
	"testing"
)

func TestGenerateMaze_IsConnected(t *testing.T) {
	rnd := rand.New(rand.NewSource(42))

	maze, err := generateWithRand(10, 10, rnd)
	if err != nil {
		t.Fatalf("generateWithRand returned error: %v", err)
	}

	if maze == nil {
		t.Fatal("generateWithRand returned nil maze")
	}

	if !isConnected(maze) {
		t.Fatal("generated maze is not connected")
	}
}

func TestGenerateMaze_IsPerfect(t *testing.T) {
	rnd := rand.New(rand.NewSource(42))

	maze, err := generateWithRand(10, 10, rnd)
	if err != nil {
		t.Fatalf("generateWithRand returned error: %v", err)
	}

	if !isPerfect(maze) {
		t.Fatal("generated maze contains cycles or isolated areas")
	}
}

func TestGenerateMaze_InvalidSize(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
	}{
		{name: "rows zero", rows: 0, cols: 10},
		{name: "cols zero", rows: 10, cols: 0},
		{name: "rows too large", rows: 51, cols: 10},
		{name: "cols too large", rows: 10, cols: 51},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rnd := rand.New(rand.NewSource(42))

			maze, err := generateWithRand(tt.rows, tt.cols, rnd)
			if err == nil {
				t.Fatalf("expected error for size %dx%d, got nil", tt.rows, tt.cols)
			}

			if maze != nil {
				t.Fatalf("expected nil maze for size %dx%d", tt.rows, tt.cols)
			}
		})
	}
}

func TestGenerateMaze_BordersClosed(t *testing.T) {
	rnd := rand.New(rand.NewSource(42))

	maze, err := generateWithRand(10, 10, rnd)
	if err != nil {
		t.Fatalf("generateWithRand returned error: %v", err)
	}

	lastRow := maze.Rows - 1
	lastCol := maze.Cols - 1

	for row := 0; row < maze.Rows; row++ {
		if maze.Right[row][lastCol] != 1 {
			t.Fatalf("right border is open at row %d", row)
		}
	}

	for col := 0; col < maze.Cols; col++ {
		if maze.Bottom[lastRow][col] != 1 {
			t.Fatalf("bottom border is open at col %d", col)
		}
	}
}

func TestGenerateMaze_OneByOne(t *testing.T) {
	rnd := rand.New(rand.NewSource(42))

	maze, err := generateWithRand(1, 1, rnd)
	if err != nil {
		t.Fatalf("generateWithRand returned error: %v", err)
	}

	if maze == nil {
		t.Fatal("generateWithRand returned nil maze")
	}

	if maze.Right[0][0] != 1 {
		t.Fatal("1x1 maze must have closed right border")
	}

	if maze.Bottom[0][0] != 1 {
		t.Fatal("1x1 maze must have closed bottom border")
	}

	if !isConnected(maze) {
		t.Fatal("1x1 maze must be connected")
	}
}

func TestGenerateMaze_MultipleSeeds(t *testing.T) {
	for seed := 1; seed <= 100; seed++ {
		t.Run(fmt.Sprintf("seed_%d", seed), func(t *testing.T) {
			rnd := rand.New(rand.NewSource(int64(seed)))

			maze, err := generateWithRand(10, 10, rnd)
			if err != nil {
				t.Fatalf("generateWithRand returned error for seed %d: %v", seed, err)
			}

			if maze == nil {
				t.Fatalf("generateWithRand returned nil maze for seed %d", seed)
			}

			if !isConnected(maze) {
				t.Fatalf("generated maze is not connected for seed %d", seed)
			}

			lastRow := maze.Rows - 1
			lastCol := maze.Cols - 1

			for row := 0; row < maze.Rows; row++ {
				if maze.Right[row][lastCol] != 1 {
					t.Fatalf("right border is open at row %d for seed %d", row, seed)
				}
			}

			for col := 0; col < maze.Cols; col++ {
				if maze.Bottom[lastRow][col] != 1 {
					t.Fatalf("bottom border is open at col %d for seed %d", col, seed)
				}
			}
		})
	}
}

func TestGenerateMaze_SmallSizes(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
	}{
		{name: "2x2", rows: 2, cols: 2},
		{name: "3x3", rows: 3, cols: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rnd := rand.New(rand.NewSource(42))

			maze, err := generateWithRand(tt.rows, tt.cols, rnd)
			if err != nil {
				t.Fatalf("generateWithRand returned error: %v", err)
			}

			if maze == nil {
				t.Fatal("generateWithRand returned nil maze")
			}

			if !isConnected(maze) {
				t.Fatalf("%s maze is not connected", tt.name)
			}

			lastRow := maze.Rows - 1
			lastCol := maze.Cols - 1

			for row := 0; row < maze.Rows; row++ {
				if maze.Right[row][lastCol] != 1 {
					t.Fatalf("%s: right border is open at row %d", tt.name, row)
				}
			}

			for col := 0; col < maze.Cols; col++ {
				if maze.Bottom[lastRow][col] != 1 {
					t.Fatalf("%s: bottom border is open at col %d", tt.name, col)
				}
			}
		})
	}
}

func isConnected(m *model.Maze) bool {
	visited := make([]bool, m.Rows*m.Cols)
	var dfs func(row, col int)
	dfs = func(row, col int) {

		idx := row*m.Cols + col
		if visited[idx] {
			return
		}
		visited[idx] = true
		if col+1 < m.Cols && !m.HasRightWall(row, col) {
			dfs(row, col+1)
		}
		if col-1 >= 0 && !m.HasRightWall(row, col-1) {
			dfs(row, col-1)
		}
		if row+1 < m.Rows && !m.HasBottomWall(row, col) {
			dfs(row+1, col)
		}
		if row-1 >= 0 && !m.HasBottomWall(row-1, col) {
			dfs(row-1, col)
		}

	}
	dfs(0, 0)
	for i := range visited {
		if !visited[i] {
			return false
		}
	}
	return true
}

func isPerfect(m *model.Maze) bool {
	if !isConnected(m) {
		return false
	}

	edges := 0
	for row := 0; row < m.Rows; row++ {
		for col := 0; col < m.Cols; col++ {
			if col+1 < m.Cols && !m.HasRightWall(row, col) {
				edges++
			}
			if row+1 < m.Rows && !m.HasBottomWall(row, col) {
				edges++
			}
		}
	}

	return edges == m.Rows*m.Cols-1
}
