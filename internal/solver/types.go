package solver

type Point struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

type Node struct {
	Point  // anonymus
	Parent *Node
}

const (
	Up int = iota
	Down
	Left
	Right
)

var Dirs = [][2]int{ //row, col
	{-1, 0},
	{1, 0},
	{0, -1},
	{0, 1},
}

func (p Point) Move(act int) Point {
	return Point{
		Row: p.Row + Dirs[act][0],
		Col: p.Col + Dirs[act][1],
	}
}

func (p Point) Ok(rows, cols int) bool {
	return ((p.Row >= 0) && (p.Row < rows)) && ((p.Col >= 0) && (p.Col < cols))
}
