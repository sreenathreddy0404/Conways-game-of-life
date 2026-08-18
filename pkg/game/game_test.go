package game

import (
	"fmt"
	"gameoflife/pkg/board"
	"testing"
)

func TestNewGame(t *testing.T) {
	testCells := []board.Cell{
		{Row: 0, Col: 1},
		{Row: 1, Col: 2},
		{Row: 2, Col: 0},
	}

	game := NewGame(testCells, 10)

	if game.iterations != 10 {
		t.Errorf("expected iterations to be 10, got %d", game.iterations)
	}

	if len(game.AliveCells.Cells) != len(testCells) {
		t.Errorf(
			"expected %d alive cells, got %d",
			len(testCells),
			len(game.AliveCells.Cells),
		)
	}

	for _, cell := range testCells {
		if !game.AliveCells.IsExist(cell) {
			t.Errorf("expected cell %+v to exist", cell)
		}
	}
}

func TestSimulateGame(t *testing.T) {
	tests := map[string]struct {
		initialCells  []board.Cell
		expectedCells []board.Cell
		iterations    int
	}{
		"givenEmptyAliveCells_whenSimulateGame_thenRemainEmpty": {
			initialCells:  []board.Cell{},
			expectedCells: []board.Cell{},
			iterations:    1,
		},
		"givenOneAliveCell_whenSimulateGame_thenReturnEmpty": {
			initialCells: []board.Cell{
				{Row: 1, Col: 1},
			},
			expectedCells: []board.Cell{},
			iterations:    1,
		},
		"givenGliderPattern_whenSimulateGame_thenReturnExpected": {
			initialCells: []board.Cell{
				{Row: 0, Col: 1},
				{Row: 1, Col: 2},
				{Row: 2, Col: 0},
				{Row: 2, Col: 1},
				{Row: 2, Col: 2},
			},
			expectedCells: []board.Cell{
				{Row: 2, Col: 2},
				{Row: 3, Col: 3},
				{Row: 3, Col: 4},
				{Row: 4, Col: 2},
				{Row: 4, Col: 3},
			},
			iterations: 7,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			game := NewGame(tt.initialCells, tt.iterations)
			game.RunGame()

			if len(game.AliveCells.Cells) != len(tt.expectedCells) {
				t.Errorf(
					"Expected no of alive cells: %d, got: %d",
					len(tt.expectedCells),
					len(game.AliveCells.Cells),
				)
			}

			for _, cell := range tt.expectedCells {
				fmt.Println(cell)
				if !game.AliveCells.IsExist(cell) {
					t.Errorf("%v is expected to be alive but in result not exist", cell)
				}
			}
		})
	}
}
