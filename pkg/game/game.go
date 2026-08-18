package game

import (
	"fmt"
	"gameoflife/pkg/board"
	"math"
)

type Game struct {
	AliveCells board.Set
	iterations int
}

const (
	underpopulationLimit = 2
	survivalLimit        = 3
	reproductionCount    = 3
)

func NewGame(aliveCells []board.Cell, noOfIterations int) Game {
	g := Game{
		AliveCells: board.NewSet(),
		iterations: noOfIterations,
	}

	for _, cell := range aliveCells {
		g.AliveCells.AddPoint(cell)
	}

	return g
}

func (g *Game) simulateGame() {
	neighbors := board.NewNeighborCount()

	for aliveCell := range g.AliveCells.Cells {
		for _, neighbor := range board.GetNeighbors(aliveCell) {
			neighbors.IncrementCount(neighbor)
		}
	}

	nextGeneration := board.NewSet()
	for cell := range neighbors.Counts {
		count := neighbors.GetCount(cell)
		isAlive := g.AliveCells.IsExist(cell)
		if isAlive && (count == underpopulationLimit || count == survivalLimit) {
			nextGeneration.AddPoint(cell)
		}
		if !isAlive && count == reproductionCount {
			nextGeneration.AddPoint(cell)
		}
	}

	g.AliveCells = nextGeneration
}

func (g *Game) RunGame() {
	if g.iterations == math.MaxInt {
		iteration := 1
		for {
			g.simulateGame()

			for _, line := range board.GetBoardOutput(g.AliveCells) {
				fmt.Println(line)
			}
			fmt.Printf("Iteration Number: %d\n", iteration)
			iteration++
		}
	}

	for iter := 0; iter < g.iterations; iter++ {
		g.simulateGame()
	}
}
