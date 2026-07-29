package model

type Maze struct {
	Rows, Cols int
	Right      [][]int
	Bottom     [][]int
}

func NewMaze(rows, cols int) *Maze {
	right := make([][]int, rows)
	bottom := make([][]int, rows)

	for i := range rows {
		right[i] = make([]int, cols)
		bottom[i] = make([]int, cols)
	}
	return &Maze{Rows: rows, Cols: cols, Right: right, Bottom: bottom}
}

func (m *Maze) HasRightWall(row, col int) bool {
	if col == m.Cols-1 {
		return true
	}
	return m.Right[row][col] == 1
}

func (m *Maze) HasBottomWall(row, col int) bool {
	if row == m.Rows-1 {
		return true
	}
	return m.Bottom[row][col] == 1
}
