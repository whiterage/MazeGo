package solver

import "github.com/whiterage/MazeGo/internal/domain/model"

func FindByBFS(maze *model.Maze, start Point, end Point) ([]Point, bool) {
	if maze == nil {
		return nil, false
	}
	if start == end {
		return []Point{start}, true
	}

	rows, cols := maze.Rows, maze.Cols
	if !start.Ok(rows, cols) || !end.Ok(rows, cols) {
		return nil, false
	}

	been := make([][]bool, rows)
	for i := range been {
		been[i] = make([]bool, cols)
	}

	startNode := &Node{
		Point:  start,
		Parent: nil,
	}
	var endNode *Node

	queue := []*Node{startNode}
	been[start.Row][start.Col] = true

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur.Row == end.Row && cur.Col == end.Col {
			endNode = cur
			break
		}

		near := okNearGet(maze, cur, been)

		for _, nearPoint := range near {
			been[nearPoint.Row][nearPoint.Col] = true

			neighborNode := &Node{
				Point:  nearPoint,
				Parent: cur,
			}
			queue = append(queue, neighborNode)
		}

	}

	if endNode == nil {
		return nil, false
	}

	path := []Point{}
	for node := endNode; node != nil; node = node.Parent {
		path = append([]Point{node.Point}, path...) // cycle
	}

	return path, true
}

func okNear(maze *model.Maze, cur Point, r, c int, been [][]bool) bool {
	if (r < 0 || r >= maze.Rows) ||
		(c < 0 || c >= maze.Cols) ||
		(wallBetween(maze, cur, r, c)) || (been[r][c]) {
		return false
	}

	return true
}

func okNearGet(maze *model.Maze, cur *Node, been [][]bool) []Point {
	var near []Point

	for act := range 4 {
		next := cur.Point.Move(act)

		if okNear(maze, cur.Point, next.Row, next.Col, been) {
			near = append(near, Point{next.Row, next.Col})
		}
	}

	return near
}

func wallBetween(maze *model.Maze, from Point, toR, toC int) bool {
	dirR := toR - from.Row
	dirC := toC - from.Col

	switch {
	case dirR == -1 && dirC == 0:
		if from.Row == 0 {
			return true
		} else {
			return maze.HasBottomWall(from.Row-1, from.Col)
		}
	case dirR == 1 && dirC == 0:
		return maze.HasBottomWall(from.Row, from.Col)
	case dirR == 0 && dirC == -1:
		if from.Col == 0 {
			return true
		} else {
			return maze.HasRightWall(from.Row, from.Col-1)
		}
	case dirR == 0 && dirC == 1:
		return maze.HasRightWall(from.Row, from.Col)
	default:
		return true
	}
}
