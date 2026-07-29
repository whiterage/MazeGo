package api

import "github.com/whiterage/MazeGo/internal/solver"

type SolveResponse struct {
	Path []solver.Point `json:"path"`
}

type MazeResponse struct {
	Rows   int     `json:"rows"`
	Cols   int     `json:"cols"`
	Right  [][]int `json:"right"`
	Bottom [][]int `json:"bottom"`
}
