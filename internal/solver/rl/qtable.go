package rl

import (
	"github.com/whiterage/MazeGo/internal/solver"
	"math"
)

type QTable map[solver.Point]map[int]float64

func (qt QTable) Get(p solver.Point, act int) float64 {
	if _, exist := qt[p]; !exist {
		return 0.0
	}
	return qt[p][act]
}

func (qt QTable) Set(p solver.Point, act int, rate float64) {
	if _, exist := qt[p]; !exist {
		qt[p] = make(map[int]float64)
	}
	qt[p][act] = rate
}

func (qt QTable) BestAct(p solver.Point) int {
	bestAct := 0
	bestRate := math.Inf(-1)

	for act := range 4 {
		rate := qt.Get(p, act)
		if rate > bestRate {
			bestRate = rate
			bestAct = act
		}
	}
	return bestAct
}
