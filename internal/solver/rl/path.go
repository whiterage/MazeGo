package rl

import "github.com/whiterage/MazeGo/internal/solver"

func (a *Agent) GetPath(start solver.Point) []solver.Point {
	cur := start
	been := make(map[solver.Point]bool)
	been[cur] = true

	path := []solver.Point{start}

	for {
		if cur == a.end {
			break
		}
		act := a.qt.BestAct(cur)
		next := a.next(cur, act)

		if been[next] {
			return nil
		}

		been[next] = true
		cur = next
		path = append(path, cur)
	}

	return path
}
