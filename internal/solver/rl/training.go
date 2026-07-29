package rl

import (
	"fmt"
	"github.com/whiterage/MazeGo/internal/solver"
	"math/rand"
)

const ( // Reward
	RewardEmp  float64 = -1
	RewardWall float64 = -10
	RewardExit float64 = +100
)

func (a *Agent) TrainEpisode(start solver.Point) (steps int, ok bool) {
	curStep := start

	for step := range a.maxSteps() {
		act := a.randomAct(curStep)
		if !a.moving(curStep, act) {
			a.updateQ(curStep, curStep, act)
			continue
		}

		nextStep := a.next(curStep, act)

		a.updateQ(curStep, nextStep, act)

		curStep = nextStep

		if curStep == a.end {
			return step + 1, true
		}
	}

	return a.maxSteps(), false
}

func (a *Agent) Train(episodes int, info bool) {
	for episode := range episodes {
		start := a.randomStart()
		steps, ok := a.TrainEpisode(start)
		a.hp.epsilon *= a.hp.epsilonDecrease
		if info && episode%50 == 0 {
			fmt.Printf("\nЭПИЗОД: %d\nШагов: %d | Успех: %v | Гибкость обучения: %.9f\n",
				episode, steps, ok, a.hp.epsilon)
		}
	}
}

func (a *Agent) randomAct(p solver.Point) int {
	if a.hp.epsilon > rand.Float64() {
		return rand.Intn(4)
	}
	return a.qt.BestAct(p)
}

func (a *Agent) randomStart() solver.Point {
	for {
		p := solver.Point{
			Row: rand.Intn(a.maze.Rows),
			Col: rand.Intn(a.maze.Cols),
		}
		if p != a.end {
			return p
		}
	}
}

func (a *Agent) rewarding(p, pNext solver.Point, act int) float64 {
	if !a.moving(p, act) {
		return RewardWall
	} else if pNext == a.end {
		return RewardExit
	} else {
		return RewardEmp
	}
}

func (a *Agent) updateQ(pFrom, pTo solver.Point, act int) {
	reward := a.rewarding(pFrom, pTo, act)

	valueFrom := a.qt.Get(pFrom, act)

	bestAct := a.qt.BestAct(pTo)
	valueTo := a.qt.Get(pTo, bestAct)

	prediction := a.hp.gamma*valueTo + reward

	oldInfoWeight := (1 - a.hp.alpha) * valueFrom
	newInfoWeight := (a.hp.alpha) * prediction

	updatedInfo := oldInfoWeight + newInfoWeight

	a.qt.Set(pFrom, act, updatedInfo)
}
