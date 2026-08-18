package board

import "testing"

func TestCreateAndAddPoint(t *testing.T) {
	tests := map[string]struct {
		input  Cell
		output bool
	}{
		"givenSetWithExistingPoint_whenSearchFor_ThenReturnTrue": {
			input:  Cell{1, 2},
			output: true,
		},
		"givenSetWithNonExistingPoint_whenSearchFor_ThenReturnFalse": {
			input:  Cell{2, 2},
			output: false,
		},
	}

	board := NewSet()
	board.AddPoint(Cell{1, 2})
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := board.IsExist(tt.input)
			want := tt.output
			if got != want {
				t.Errorf("Error - want: %t, got: %t ", want, got)
			}

		})
	}
}

func TestNeighborCounts(t *testing.T) {
	tests := map[string]struct {
		input     Cell
		noOfTimes int
		want      int
	}{
		"givenPoint_whenAddToNeighborCounts_ThenUpdateCount": {
			input:     Cell{1, 2},
			noOfTimes: 1,
			want:      1,
		},
		"givenSamePoint_whenAddToNeighborCounts_ThenUpdateCount": {
			input:     Cell{1, 2},
			noOfTimes: 2,
			want:      2,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			neighbors := NewNeighborCount()
			for cnt := 0; cnt < tt.noOfTimes; cnt++ {
				neighbors.IncrementCount(tt.input)
			}

			got := neighbors.GetCount(tt.input)

			if got != tt.want {
				t.Errorf("Error in updating neighbors count")
			}
		})
	}
}

func TestGetNeighbors(t *testing.T) {
	input := Cell{Row: 1, Col: 2}

	want := []Cell{
		{Row: 0, Col: 1},
		{Row: 0, Col: 2},
		{Row: 0, Col: 3},
		{Row: 1, Col: 1},
		{Row: 1, Col: 3},
		{Row: 2, Col: 1},
		{Row: 2, Col: 2},
		{Row: 2, Col: 3},
	}

	got := GetNeighbors(input)

	if len(got) != len(want) {
		t.Fatalf("want %d neighbors, got %d", len(want), len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("want neighbor %v, got %v", want[i], got[i])
		}
	}
}

func TestGetBoardOutput(t *testing.T) {
	tests := map[string]struct {
		input []Cell
		want  []string
	}{
		"givenEmptyBoard_whenGetBoardOutput_thenReturnPadding": {
			input: []Cell{},
			want: []string{
				"....",
				"....",
				"....",
				"....",
			},
		},
		"givenAliveCells_whenGetBoardOutput_thenReturnBoard": {
			input: []Cell{
				{Row: 0, Col: 1},
				{Row: 1, Col: 2},
				{Row: 2, Col: 0},
				{Row: 2, Col: 1},
				{Row: 2, Col: 2},
			},
			want: []string{
				".......",
				".......",
				"...O...",
				"....O..",
				"..OOO..",
				".......",
				".......",
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			set := NewSet()

			for _, cell := range tt.input {
				set.AddPoint(cell)
			}

			got := GetBoardOutput(set)

			if len(got) != len(tt.want) {
				t.Fatalf(
					"want %d lines, got %d",
					len(tt.want),
					len(got),
				)
			}

			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf(
						"line %d: want %q, got %q",
						i,
						tt.want[i],
						got[i],
					)
				}
			}
		})
	}
}
